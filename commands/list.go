package commands

import (
	"fmt"
	"strings"
	"time"

	"minecraft-server-spy-bot/servers"

	"github.com/bwmarrin/discordgo"
)

const (
	colorOK    = 0xa6d189 // green
	colorDown  = 0xe78284 // red
	colorEmpty = 0x838ba7 // gray
)

func init() {
	register(&Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "list",
			Description: "Get the list of the currently tracked Minecraft servers",
		},
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Embeds: []*discordgo.MessageEmbed{buildServerListEmbed()},
				},
			})
		},
	})
}

func buildServerListEmbed() *discordgo.MessageEmbed {
	embed := &discordgo.MessageEmbed{
		Title:     "Tracked Minecraft Servers",
		Timestamp: time.Now().Format(time.RFC3339),
	}

	if len(servers.TrackedServers) == 0 {
		embed.Color = colorEmpty
		embed.Description = "*No servers are being tracked right now*"
		return embed
	}

	var sb strings.Builder
	downCount := 0

	for i, s := range servers.TrackedServers {
		status := "🟢"
		if s.WasDown {
			status = "🔴"
			downCount++
		}
		channel := fmt.Sprintf("<#%s>", s.Channel.ID)

		fmt.Fprintf(&sb,
			"%s **%d.** `%s:%d` → %s\n",
			status, i+1, s.IP, s.Port, channel,
		)
	}

	embed.Description = sb.String()
	if downCount > 0 {
		embed.Color = colorDown
	} else {
		embed.Color = colorOK
	}
	total := len(servers.TrackedServers)
	embed.Footer = &discordgo.MessageEmbedFooter{
		Text: fmt.Sprintf("%d tracked • %d online • %d down", total, total-downCount, downCount),
	}
	return embed
}
