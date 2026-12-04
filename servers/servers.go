package servers

import (
	"fmt"
	"minecraft-server-spy-bot/mc"
	"net"
	"strconv"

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
		WasDown: false,
	})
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
			return fmt.Sprintf("✅ Successfully removed `%s:%d`", s.IP, s.Port)
		}
	}

	return "❌ Server was never tracked in the first place!"
}
