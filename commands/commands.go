package commands

import "github.com/bwmarrin/discordgo"

type Command struct {
	Definition *discordgo.ApplicationCommand
	Handler    func(s *discordgo.Session, i *discordgo.InteractionCreate)
}

var registry = map[string]*Command{}

func register(c *Command) {
	registry[c.Definition.Name] = c
}

func Definitions() []*discordgo.ApplicationCommand {
	defs := make([]*discordgo.ApplicationCommand, 0, len(registry))
	for _, c := range registry {
		defs = append(defs, c.Definition)
	}
	return defs
}

func Handle(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if c, ok := registry[i.ApplicationCommandData().Name]; ok {
		c.Handler(s, i)
	}
}
