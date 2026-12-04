# build
FROM golang:1.27.4 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o minecraft-server-spy-bot .

# copy
FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/minecraft-server-spy-bot .

CMD [ "/app/minecraft-server-spy-bot" ]
