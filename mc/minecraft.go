package mc

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
)

type ServerResponse struct {
	Version struct {
		Name     string `json:"name"`
		Protocol int    `json:"protocol"`
	} `json:"version"`

	Players struct {
		Max    int                    `json:"max"`
		Online int                    `json:"online"`
		Sample []PlayerServerResponse `json:"sample"`
	} `json:"players"`

	Description Description `json:"description"`
}

type Description struct {
	Text string `json:"text"`
}

func (d *Description) UnmarshalJSON(data []byte) error {
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	d.Text = flattenComponent(raw)
	return nil
}

func flattenComponent(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case []any:
		var sb strings.Builder
		for _, item := range v {
			sb.WriteString(flattenComponent(item))
		}
		return sb.String()
	case map[string]any:
		text, _ := v["text"].(string)
		return text + flattenComponent(v["extra"])
	default:
		return ""
	}
}

type PlayerServerResponse struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

func writeVarInt(buf []byte, v int32) []byte {
	u := uint32(v)
	for u&^0x7F != 0 {
		buf = append(buf, byte(u&0x7F|0x80))
		u >>= 7
	}
	return append(buf, byte(u))
}

func readVarInt(r io.ByteReader) (int, error) {
	var result uint32
	for i := 0; i < 5; i++ {
		b, err := r.ReadByte()
		if err != nil {
			return 0, err
		}

		result |= uint32(b&0x7F) << (7 * i)
		if b&0x80 == 0 {
			return int(int32(result)), nil
		}
	}
	return 0, errors.New("varint too long")
}

func writeString(buf []byte, s string) []byte {
	buf = writeVarInt(buf, int32(len(s)))
	buf = append(buf, s...)
	return buf
}

// ResolveSRV uses SRV lookup for servers that change the port dynamically (e.g. Aternos)
func ResolveSRV(host string, port uint16) (string, uint16) {
	if port != 25565 {
		return host, port
	}

	_, records, err := net.LookupSRV("minecraft", "tcp", host)
	if err != nil || len(records) == 0 {
		return host, port
	}

	record := records[0]
	target := strings.TrimSuffix(record.Target, ".")
	if target == "" {
		return host, port
	}

	return target, uint16(record.Port)
}

func HandshakePacket(ip string, port uint16) []byte {
	body := make([]byte, 0, 16)
	body = writeVarInt(body, 0x00)                 // Packet ID
	body = writeVarInt(body, -1)                   // Protocol Version
	body = writeString(body, ip)                   // Server IP
	body = append(body, byte(port>>8), byte(port)) // Server Port
	body = writeVarInt(body, 1)                    // Intent (1 = status, 2 = login, 3 = transfer)

	packet := make([]byte, 0, len(body)+5)
	packet = writeVarInt(packet, int32(len(body))) // Packet Length
	packet = append(packet, body...)
	return packet
}

func StatusRequestPacket() []byte {
	body := make([]byte, 0, 16)
	body = writeVarInt(body, 0x00) // Packet ID

	packet := make([]byte, 0, len(body)+5)
	packet = writeVarInt(packet, int32(len(body))) // Packet Length
	packet = append(packet, body...)
	return packet
}

func ReadServerResponse(r *bufio.Reader) (*ServerResponse, error) {
	packetLen, err := readVarInt(r)
	if err != nil {
		return nil, fmt.Errorf("read packet length: %w", err)
	}

	payload := make([]byte, packetLen)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, fmt.Errorf("read payload: %w", err)
	}

	pr := bytes.NewReader(payload)
	id, err := readVarInt(pr)
	if err != nil {
		return nil, err
	}
	if id != 0x00 {
		return nil, fmt.Errorf("unexpected packet id 0x%02x", id)
	}

	strLen, err := readVarInt(pr)
	if err != nil {
		return nil, err
	}
	if strLen < 0 || strLen > pr.Len() {
		return nil, fmt.Errorf("invalid string length %d", strLen)
	}

	jsonBytes := payload[len(payload)-pr.Len():][:strLen]

	var res ServerResponse
	if err := json.Unmarshal(jsonBytes, &res); err != nil {
		return nil, fmt.Errorf("unmarshal status: %w", err)
	}
	return &res, nil
}
