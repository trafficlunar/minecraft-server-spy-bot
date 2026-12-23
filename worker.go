package main

import (
	"bufio"
	"encoding/json"
	"log/slog"
	"minecraft-server-spy-bot/mc"
	"minecraft-server-spy-bot/messages"
	"minecraft-server-spy-bot/servers"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/wI2L/jsondiff"
)

func StartWorkers() {
	pollingRate := 30
	if value, ok := os.LookupEnv("POLLING_RATE"); ok {
		rate, err := strconv.Atoi(value)
		if err != nil {
			slog.Error("invalid POLLING_RATE", slog.String("value", value), slog.Any("err", err))
			return
		}

		pollingRate = rate
	}

	for {
		for _, s := range servers.TrackedServers {
			res, err := pollServer(s)
			if err != nil {
				if !s.WasDown {
					s.WasDown = true
					messages.SendServerUpDown(*s, true, err.Error())
				}

				slog.Error("failed to poll server", slog.Any("address", s.Address), slog.Any("err", err))
				continue
			}
			if s.WasDown {
				s.WasDown = false
				messages.SendServerUpDown(*s, false, "")
				slog.Info("server back up", slog.Any("address", s.Address))
				continue
			}

			// Compare with cached response and send messages (if different)
			resJSON, err := json.Marshal(res)
			if err != nil {
				slog.Error("failed to marshal response JSON", slog.Any("err", err))
				continue
			}
			cachedJSON, err := json.Marshal(s.Cached)
			if err != nil {
				slog.Error("failed to marshal cached JSON", slog.Any("err", err))
				continue
			}

			diff, err := jsondiff.CompareJSON(cachedJSON, resJSON)
			if err != nil {
				slog.Error("failed to compare JSON", slog.Any("err", err))
				continue
			}

			// Version and MOTD
			for _, op := range diff {
				switch op.Path {
				case "/version/name":
					messages.SendVersionChanged(*s, res.Version.Name)
				case "/description/text":
					messages.SendMOTDChanged(*s, res.Description.Text)
				}
			}

			// Players
			joined, left := diffPlayers(s.Cached.Players.Sample, res.Players.Sample)
			for _, p := range joined {
				messages.SendJoinLeave(*s, false, p.Name)
			}
			for _, p := range left {
				messages.SendJoinLeave(*s, true, p.Name)
			}

			s.Cached = *res
		}

		time.Sleep(time.Duration(pollingRate) * time.Second)
	}
}

func pollServer(s *servers.Server) (*mc.ServerResponse, error) {
	host, resolvedPort := mc.ResolveSRV(s.IP, s.Port)
	port := strconv.FormatUint(uint64(resolvedPort), 10)
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 15*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))

	if _, err := conn.Write(mc.HandshakePacket(s.IP, resolvedPort)); err != nil {
		return nil, err
	}
	if _, err := conn.Write(mc.StatusRequestPacket()); err != nil {
		return nil, err
	}

	return mc.ReadServerResponse(bufio.NewReader(conn))
}

func diffPlayers(old, cur []mc.PlayerServerResponse) (joined, left []mc.PlayerServerResponse) {
	oldSet := make(map[string]struct{}, len(old))
	curSet := make(map[string]struct{}, len(cur))

	for _, p := range old {
		oldSet[p.ID] = struct{}{}
	}
	for _, p := range cur {
		curSet[p.ID] = struct{}{}
		if _, ok := oldSet[p.ID]; !ok {
			joined = append(joined, p)
		}
	}
	for _, p := range old {
		if _, ok := curSet[p.ID]; !ok {
			left = append(left, p)
		}
	}
	return
}
