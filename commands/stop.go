package commands

import "github.com/bwmarrin/discordgo"

func init() {
	register(&Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "stop",
			Description: "Stop spying on a Minecraft server",
		},
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{Content: "Hello, world!"},
			})
		},
	})
}
