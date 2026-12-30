package notificationsvc

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
)

func (s *Service) QuestionReply(
	ctx context.Context,
	chatID msginfo.ChatID,
	description string,
	clarification string,
) error {
	if err := s.sender.SendMessage(
		ctx,
		msginfo.Message{
			ChatID: chatID,
			Type:   msginfo.MessageTypeMarkdown,
			Text:   s.makeQuestionReplyMsg(description, clarification),
		},
	); err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	return nil
}

func (s *Service) makeQuestionReplyMsg(description, clarification string) string {
	if clarification == "" {
		return fmt.Sprintf("*%s*", s.escaper.EscapeMarkdown(description))
	}

	return fmt.Sprintf("*%s* \\(%s\\)",
		s.escaper.EscapeMarkdown(description),
		s.escaper.EscapeMarkdown(clarification),
	)
}
