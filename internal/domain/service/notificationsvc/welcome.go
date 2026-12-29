package notificationsvc

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
)

const (
	//nolint:lll
	welcomeMsg = `Welcome to the unlimited 20 Questions game.
In this game, you ask as many yes-or-no questions as you need to figure out my secret person, place, or thing, with no 20-question cap.
`
)

func (s *Service) Welcome(
	ctx context.Context,
	chatID msginfo.ChatID,
) error {
	if err := s.sender.SendMessage(
		ctx,
		msginfo.Message{
			ChatID: chatID,
			Type:   msginfo.MessageTypePlain,
			Text:   welcomeMsg,
		},
	); err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	return nil
}
