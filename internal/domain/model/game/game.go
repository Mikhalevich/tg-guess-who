package game

import (
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
)

type ID string

func (id ID) String() string {
	return string(id)
}

func IDFromString(id string) ID {
	return ID(id)
}

type Status string

const (
	StatusInProgress Status = "in_progress"
	StatusCompleted  Status = "completed"
)

func (s Status) String() string {
	return string(s)
}

type Game struct {
	ID       ID
	ChatID   msginfo.ChatID
	Status   Status
	Secret   string
	Category string
}
