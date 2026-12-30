package notificationsvc

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
)

func (s *Service) CompleteGame(
	ctx context.Context,
	chatID msginfo.ChatID,
	description string,
	accuracy int,
	accuracyDescription string,
	creativity int,
	creatitivityDescription string,
) error {
	if err := s.sender.SendMessage(
		ctx,
		msginfo.Message{
			ChatID: chatID,
			Type:   msginfo.MessageTypeMarkdown,
			Text: fmt.Sprintf(
				"%s\nAccuracy: *%d* \\(%s\\)\nCreativity: *%d* \\(%s\\)",
				s.escaper.EscapeMarkdown(description),
				accuracy,
				s.escaper.EscapeMarkdown(accuracyDescription),
				creativity,
				s.escaper.EscapeMarkdown(creatitivityDescription),
			),
		},
	); err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	return nil
}
