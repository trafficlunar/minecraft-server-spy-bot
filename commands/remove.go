package commands

import (
	"minecraft-server-spy-bot/servers"

	"github.com/bwmarrin/discordgo"
)

func init() {
	register(&Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "remove",
			Description: "Stop tracking a Minecraft server",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Name:        "address",
					Type:        discordgo.ApplicationCommandOptionString,
					Description: "Minecraft server address",
					Required:    true,
				},
			},
		},
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			address := i.ApplicationCommandData().Options[0].StringValue()

			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{Content: servers.Remove(address)},
			})
		},
	})
}
