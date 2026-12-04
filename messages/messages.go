package messages

import (
	"fmt"
	"log/slog"
	"minecraft-server-spy-bot/servers"
	"time"

	"github.com/bwmarrin/discordgo"
)

const (
	ColorGreen = 0xa6d189
	ColorRed   = 0xe78284
	ColorGray  = 0x838ba7
)

var Session *discordgo.Session

func SendJoinLeave(s servers.Server, isLeave bool, username string) {
	action, color := "joined the game", ColorGreen
	if isLeave {
		action, color = "left the game", ColorRed
	}

	embed := &discordgo.MessageEmbed{
		Author: &discordgo.MessageEmbedAuthor{
			Name:    fmt.Sprintf("%s %s", username, action),
			IconURL: fmt.Sprintf("https://minotar.net/helm/%s/32.png", username),
		},
		Color:     color,
		Footer:    &discordgo.MessageEmbedFooter{Text: s.Address},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	if _, err := Session.ChannelMessageSendEmbed(s.Channel.ID, embed); err != nil {
		slog.Error("failed to send embed", slog.Any("address", s.Address), slog.Any("err", err))
	}
}

func SendServerUpDown(s servers.Server, isDown bool, err string) {
	embed := &discordgo.MessageEmbed{
		Footer:    &discordgo.MessageEmbedFooter{Text: s.Address},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	if isDown {
		embed.Title = "🔴 Server is down"
		embed.Description = "Error: " + err
		embed.Color = ColorRed
	} else {
		embed.Title = "🟢 Server is back online"
		embed.Color = ColorGreen
	}

	if _, err := Session.ChannelMessageSendEmbed(s.Channel.ID, embed); err != nil {
		slog.Error("failed to send embed", slog.Any("address", s.Address), slog.Any("err", err))
	}
}

func SendVersionChanged(s servers.Server, newVersion string) {
	embed := &discordgo.MessageEmbed{
		Title: "🔄 Server version changed",
		Color: ColorGray,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Before", Value: fmt.Sprintf("`%s`", s.Cached.Version.Name), Inline: true},
			{Name: "➜", Value: "\u200b", Inline: true},
			{Name: "After", Value: fmt.Sprintf("`%s`", newVersion), Inline: true},
		},
		Footer:    &discordgo.MessageEmbedFooter{Text: s.Address},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	if _, err := Session.ChannelMessageSendEmbed(s.Channel.ID, embed); err != nil {
		slog.Error("failed to send embed", slog.Any("address", s.Address), slog.Any("err", err))
	}
}

func SendMOTDChanged(s servers.Server, newMOTD string) {
	// TODO: generate image to show colors
	embed := &discordgo.MessageEmbed{
		Title: "📝 MOTD changed",
		Color: ColorGray,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Before", Value: fmt.Sprintf("```\n%s\n```", s.Cached.Description.Text)},
			{Name: "After", Value: fmt.Sprintf("```\n%s\n```", newMOTD)},
		},
		Footer:    &discordgo.MessageEmbedFooter{Text: s.Address},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	if _, err := Session.ChannelMessageSendEmbed(s.Channel.ID, embed); err != nil {
		slog.Error("failed to send embed", slog.Any("address", s.Address), slog.Any("err", err))
	}
}
