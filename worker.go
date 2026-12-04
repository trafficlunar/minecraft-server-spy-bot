package main

import (
	"bufio"
	"log/slog"
	"minecraft-server-spy-bot/mc"
	"minecraft-server-spy-bot/servers"
	"net"
	"strconv"
	"time"
)

func StartWorkers() {
	for {
		for _, s := range servers.TrackedServers {
			res, err := pollServer(s)
			if err != nil {
				if !s.WasDown {
					// TODO: send error message on discord
					s.WasDown = true
				}

				slog.Error("failed to poll server", slog.Any("ip", s.IP), slog.Any("err", err))
				continue
			}
			if s.WasDown {
				slog.Info("server back up", slog.Any("ip", s.IP))
				s.WasDown = false
			}
			slog.Info("status",
				slog.String("ip", s.IP),
				slog.Int("online", res.Players.Online),
				slog.Int("max", res.Players.Max))

			// TODO: compare and send messages
			s.Cached = *res
		}
		time.Sleep(10 * time.Second)
	}
}

func pollServer(s *servers.Server) (*mc.ServerResponse, error) {
	port := strconv.FormatUint(uint64(s.Port), 10)
	conn, err := net.DialTimeout("tcp", s.IP+":"+port, 15*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))

	if _, err := conn.Write(mc.HandshakePacket(s.IP, s.Port)); err != nil {
		return nil, err
	}
	if _, err := conn.Write(mc.StatusRequestPacket()); err != nil {
		return nil, err
	}

	return mc.ReadServerResponse(bufio.NewReader(conn))
}
