package main

import (
	"encoding/json"
	"errors"
	"math/rand"
	"os"
)

type Bot_Lines struct {
	DownTime    []string `json:"down time"`
	BotKilled   []string `json:"bot killed"`
	BotGetsKill []string `json:"bot gets kill"`
}

func bot_output(u_in string) (string, error) {
	u_out := ""

	var bot_lines Bot_Lines

	data, err := os.ReadFile("bot_lines.json")
	if err != nil {
		return "", err
	}

	if err := json.Unmarshal(data, &bot_lines); err != nil {
		return "", err
	}

	var lines_list []string
	switch u_in {
	case "down time":
		lines_list = bot_lines.DownTime
	case "bot killed":
		lines_list = bot_lines.BotKilled
	case "bot gets kill":
		lines_list = bot_lines.BotGetsKill
	default:
		return "", errors.New("unknown command")
	}

	u_out = lines_list[rand.Intn(len(lines_list))]
	return u_out, nil
}
