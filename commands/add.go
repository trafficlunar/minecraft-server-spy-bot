package commands

import (
	"minecraft-server-spy-bot/servers"

	"github.com/bwmarrin/discordgo"
)

func init() {
	register(&Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "add",
			Description: "Add a Minecraft server to track (join, leave messages) and send to a channel",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Name:        "address",
					Type:        discordgo.ApplicationCommandOptionString,
					Description: "Minecraft server address",
					Required:    true,
				},
				{
					Name:        "channel",
					Type:        discordgo.ApplicationCommandOptionChannel,
					Description: "Output channel",
					Required:    true,
				},
			},
		},
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			address := i.ApplicationCommandData().Options[0].StringValue()
			channel := i.ApplicationCommandData().Options[1].ChannelValue(s)

			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{Content: servers.Add(address, channel)},
			})
		},
	})
}
