package notificationsvc

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
)

func (s *Service) QuestionReply(
	ctx context.Context,
	chatID msginfo.ChatID,
	msg string,
) error {
	if err := s.sender.SendMessage(
		ctx,
		msginfo.Message{
			ChatID: chatID,
			Type:   msginfo.MessageTypePlain,
			Text:   msg,
		},
	); err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	return nil
}
