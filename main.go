package main

import (
	"log/slog"
	"minecraft-server-spy-bot/commands"
	"minecraft-server-spy-bot/messages"
	"minecraft-server-spy-bot/servers"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
	"github.com/lmittmann/tint"
)

func main() {
	logger := slog.New(tint.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	err := godotenv.Load()
	if err != nil {
		slog.Warn("no .env file was found", slog.Any("err", err))
	}

	dg, err := discordgo.New("Bot " + os.Getenv("TOKEN"))
	if err != nil {
		slog.Error("error creating Discord bot", slog.Any("err", err))
		return
	}

	dg.AddHandler(commands.Handle)
	servers.Load(dg)
	messages.Session = dg

	if err := dg.Open(); err != nil {
		slog.Error("error opening Discord connection", slog.Any("err", err))
		return
	}
	defer dg.Close()

	// Register slash commands
	_, err = dg.ApplicationCommandBulkOverwrite(dg.State.User.ID, os.Getenv("GUILD_ID"), commands.Definitions())
	if err != nil {
		slog.Error("error registering commands", slog.Any("err", err))
		return
	}

	go StartWorkers()

	dg.UpdateCustomStatus("Watching Minecraft packets")
	slog.Info("logged in as " + dg.State.User.Username)
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc
}
