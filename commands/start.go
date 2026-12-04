package commands

import "github.com/bwmarrin/discordgo"

func init() {
	register(&Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "start",
			Description: "Start spying on a Minecraft server (join, leave messages) and send to a channel",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Name:        "ip",
					Type:        discordgo.ApplicationCommandOptionString,
					Description: "Minecraft server IP address (include port too)",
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
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{Content: "Hello, world!"},
			})
		},
	})
}
