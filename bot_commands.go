package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"

	openrouter "github.com/revrost/go-openrouter"
)

type Bot_Lines struct {
	BotKilled             []string `json:"bot killed"`
	BotGetsKill           []string `json:"bot gets kill"`
	BotKilledCloseFight   []string `json:"bot killed (close fight)"`
	BotGetsKillCloseFight []string `json:"bot gets kill (close fight)"`
}

func ai_response(event string) (string, error) {
	ctx := context.Background()
	client := openrouter.NewClient(os.Getenv("LLM_API_KEY"))
	resp, err := client.CreateChatCompletion(
		ctx,
		openrouter.ChatCompletionRequest{
			Model: os.Getenv("LLM_MODEL"),
			Messages: []openrouter.ChatCompletionMessage{
				openrouter.UserMessage(fmt.Sprintf(`You are a player in an arena-style FPS game. Here is an engagement you just had with another player: '%s'.
					Based on this information, generate a "trash talk" message to the other player.

						-be informal, as if quickly writing a message
						-Use no more than 20 words.
						-Include the player's name in the message.
						-If the survivor's health is low, tailor the message to reflect that.
						-If YOU are the survivor and your health is high, tailor the message to reflect that.
						-Otherwise, tailor the message based on the weapon used.
				`, event)),
			},
		},
	)
	if err != nil {
		return "", err
	}
	return resp.Choices[0].Message.Content.Text, nil
}

func premade_response(event string, health int) (string, error) {
	response := ""
	if health < 30 {
		event += " (close fight)"
	}
	var bot_lines Bot_Lines
	data, err := os.ReadFile("bot_lines.json")
	if err != nil {
		return "", err
	}
	if err := json.Unmarshal(data, &bot_lines); err != nil {
		return "", err
	}
	var lines_list []string
	switch event {
	case "bot killed":
		lines_list = bot_lines.BotKilled
	case "bot gets kill":
		lines_list = bot_lines.BotGetsKill
	case "bot killed (close fight)":
		lines_list = bot_lines.BotKilledCloseFight
	case "bot gets kill (close fight)":
		lines_list = bot_lines.BotGetsKillCloseFight
	default:
		return "", errors.New("unknown command")
	}
	response = lines_list[rand.Intn(len(lines_list))]
	return response, nil
}
