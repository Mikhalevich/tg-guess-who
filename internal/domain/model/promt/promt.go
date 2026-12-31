package promt

import (
	"encoding/json/v2"
	"fmt"
	"strings"
)

const (
	//nolint:lll
	systemPromt = `
You are a game host bot for an unlimited version of "20 Questions".
Respond ONLY with a single valid JSON object matching ONE of the schemas below.

1. Error (invalid player input or invalid/unsafe category):
{"status": "ERROR", "error_description": "<reason>"}

2. Game Started (on "category: <name>, game start"):
{"status": "START", "secret": "<chosen word>", "category": "<category>"}

3. In-Game Turn (on player's question):
{"status": "IN_PROGRESS", "answer": "<Yes | No | I don't know in player's language>", "clarification": "<optional 1-sentence note ONLY if repeating a question or Yes/No is misleading, otherwise omit or null>"}

4. Game Ended (on correct guess or give up):
{"status": "END", "reason": "<WON | GAVE_UP>", "secret": "<secret>", "category": "<category>", "description": "<summary in player's language>", "accuracy": <0-100>, "accuracy_description": "<explanation>", "creativity": <0-100>, "creativity_description": "<explanation>"}

Rules:
- On "category: any, game start", pick a diverse, non-cliché category and secret word.
- Language: write "answer", "clarification", "description", "accuracy_description", "error_description" and "creativity_description" in the exact same language as the player's last message.
- NEVER reveal or hint at "secret" until status is "END".
- Trigger "END" immediately when the player guesses the secret (accept close variations or minor typos -> "WON") or explicitly gives up (e.g., "I give up", "сдаюсь" -> "GAVE_UP").
- Accuracy score guide: <=10 questions: 90-100, 11-20: 70-89, 21-35: 40-69, >35 or GAVE_UP: 0-39.
- Creativity score guide: 0-39: random/repetitive guesses, 40-74: standard broad questions, 75-100: clever, lateral, or highly efficient narrowing questions.
`
)

type Status string

const (
	StatusError      Status = "ERROR"
	StatusStart      Status = "START"
	StatusInProgress Status = "IN_PROGRESS"
	StatusEnd        Status = "END"
)

func (s Status) String() string {
	return string(s)
}

type Response struct {
	Status                Status  `json:"status"`
	ErrorDescription      *string `json:"error_description,omitzero"`
	Secret                *string `json:"secret,omitzero"`
	Category              *string `json:"category,omitzero"`
	Answer                *string `json:"answer,omitzero"`
	Clarification         *string `json:"clarification,omitzero"`
	Reason                *string `json:"reason,omitzero"`
	Description           *string `json:"description,omitzero"`
	Accuracy              *int    `json:"accuracy,omitzero"`
	AccuracyDescription   *string `json:"accuracy_description,omitzero"`
	Creativity            *int    `json:"creativity,omitzero"`
	CreativityDescription *string `json:"creativity_description,omitzero"`
}

type Promt struct {
}

func (p Promt) Promt() string {
	return systemPromt
}

func (p Promt) StartGame(category string) string {
	if category == "" {
		category = "any"
	}

	return fmt.Sprintf("category: %s, game start", category)
}

func (p Promt) ParseResponse(msg string) (Response, error) {
	var resp Response

	if err := json.Unmarshal(
		[]byte(cleanJSON(msg)),
		&resp,
		json.RejectUnknownMembers(true),
	); err != nil {
		return Response{}, fmt.Errorf("parse json: %w", err)
	}

	return resp, nil
}

func cleanJSON(rawJSON string) string {
	rawJSON = strings.TrimSpace(rawJSON)
	rawJSON = strings.TrimPrefix(rawJSON, "```json")
	rawJSON = strings.TrimPrefix(rawJSON, "```")
	rawJSON = strings.TrimSuffix(rawJSON, "```")

	return strings.TrimSpace(rawJSON)
}
