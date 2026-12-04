package servers

import (
	"bufio"
	"fmt"
	"log/slog"
	"minecraft-server-spy-bot/mc"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/bwmarrin/discordgo"
)

type Server struct {
	IP      string
	Port    uint16
	Address string // Basically, IP + port
	Channel *discordgo.Channel
	WasDown bool
	Cached  mc.ServerResponse
}

var TrackedServers []*Server

func parseAddress(address string) (string, uint16) {
	ip, portStr, err := net.SplitHostPort(address)
	if err != nil {
		ip = address
	}

	port := 25565
	if portStr != "" { // Port was specified, use it
		p, err := strconv.Atoi(portStr)
		if err != nil || p < 1 || p > 65535 {
			return "", 0
		}
		port = p
	}

	return ip, uint16(port)
}

func Add(address string, channel *discordgo.Channel) string {
	ip, port := parseAddress(address)
	if ip == "" {
		return "❌ Specify a valid address!"
	}
	// Shorten address
	if port == 25565 {
		address = ip
	}

	// Check if IP + port is already tracked
	for _, s := range TrackedServers {
		if s.IP == ip && s.Port == port {
			return "❌ Server is already tracked!"
		}
	}

	TrackedServers = append(TrackedServers, &Server{
		IP:      ip,
		Port:    uint16(port),
		Address: address,
		Channel: channel,
		WasDown: true,
	})
	Save()

	return "✅ Server successfully added!"
}

func Remove(address string) string {
	ip, port := parseAddress(address)
	if ip == "" {
		return "❌ Specify a valid address!"
	}

	// Check if IP + port is tracked and remove it
	for i, s := range TrackedServers {
		if s.IP == ip && s.Port == port {
			TrackedServers = append(TrackedServers[:i], TrackedServers[i+1:]...)
			Save()
			return fmt.Sprintf("✅ Successfully removed `%s:%d`", s.IP, s.Port)
		}
	}

	return "❌ Server was never tracked in the first place!"
}

func Save() {
	var data strings.Builder
	for _, s := range TrackedServers {
		data.WriteString(s.Address)
		data.WriteString(",")
		data.WriteString(s.Channel.ID)
		data.WriteString("\n")
	}

	os.MkdirAll("data", os.ModePerm)
	err := os.WriteFile("data/servers.txt", []byte(data.String()), 0644)
	if err != nil {
		slog.Error("failed to save servers.txt", slog.Any("err", err))
		return
	}
}

func Load(session *discordgo.Session) {
	file, err := os.Open("data/servers.txt")
	if err != nil {
		// File not created yet, ignore
		return
	}
	defer file.Close()

	TrackedServers = TrackedServers[:0] // Clear

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		split := strings.Split(line, ",")

		address := split[0]
		ip, port := parseAddress(address)

		channel, err := session.Channel(split[1])
		if err != nil {
			slog.Error("failed to get channel", slog.Any("err", err))
			return
		}

		TrackedServers = append(TrackedServers, &Server{
			IP:      ip,
			Port:    port,
			Address: address,
			Channel: channel,
			WasDown: true,
		})
	}

	if err := scanner.Err(); err != nil {
		slog.Error("failed to read servers.txt", slog.Any("err", err))
		return
	}
}
