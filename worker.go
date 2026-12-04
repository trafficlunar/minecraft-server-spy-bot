package main

import (
	"log/slog"
	"minecraft-server-spy-bot/servers"
	"net"
	"strconv"
	"time"
)

func StartWorkers() {
	for _, s := range servers.TrackedServers {
		// Create TCP connection
		if s.Conn == nil {
			port := strconv.FormatUint(uint64(s.Port), 10)
			conn, err := net.Dial("tcp", s.IP+":"+port)
			if err != nil && !s.WasDown {
				// TODO: send error message on discord
				slog.Warn("server went down", slog.Any("ip", s.IP))
				s.WasDown = true
			}
			defer conn.Close()
		}

		// TODO: protocol
		time.Sleep(10 * time.Second)
	}
}
