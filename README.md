# minecraft-server-spy-bot

A very simple Discord bot to spy on Minecraft servers; written in Go

## Features

- Set channel for notifications to go to
- Player joined/left message
- Server up/down message
- Version changed message
- MOTD changed message

## Commands

- `/add <address> <channel>`
- `/remove <address>`
- `/list`

## Installation

1. Clone repository and `cd` into the directory
2. Copy .env.example as .env and change values
3. Install go and run `go run .` or build in Docker `docker build -t minecraft-server-spy-bot .`
4. If using Docker, add a volume for `/app/data` to persist list of servers

## Screenshot

![Discord screenshot](screenshot.png)
