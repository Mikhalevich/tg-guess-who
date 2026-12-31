package notificationsvc

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
)

func (s *Service) StartGame(
	ctx context.Context,
	chatID msginfo.ChatID,
) error {
	if err := s.sender.SendMessage(
		ctx,
		msginfo.Message{
			ChatID: chatID,
			Type:   msginfo.MessageTypePlain,
			Text:   "Game begin, start asking your questions",
		},
	); err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	return nil
}
