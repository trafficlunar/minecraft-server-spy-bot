package commands

import (
	"sync/atomic"

	"github.com/bwmarrin/discordgo"
)

var PollingRate atomic.Int64

func init() {
	PollingRate.Store(30)

	register(&Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "polling-rate",
			Description: "Set the polling rate of checking servers",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Name:        "rate",
					Type:        discordgo.ApplicationCommandOptionInteger,
					Description: "New polling rate",
					Required:    true,
				},
			},
		},
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			rate := i.ApplicationCommandData().Options[0].IntValue()
			if rate <= 0 {
				s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{Content: "❌ Polling rate must be greater than 0"},
				})
				return
			}

			PollingRate.Store(rate)

			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{Content: "✅ Polling rate has been set!"},
			})
		},
	})
}
