package service

import (
	"context"

	"github.com/Silvelle/queue-core-bot/internal/model"
)

func (s *Service) SetChatMember(ctx context.Context, chatID, userID int64, present bool) error {
	return s.store.SetChatMember(ctx, chatID, userID, present)
}

// AddObservedMembers appends the chat's known members who aren't in the
// queue already. The queue's chat, not a caller-supplied chat, is used.
func (s *Service) AddObservedMembers(ctx context.Context, queueID int64) (int, error) {
	added := 0
	_, err := s.update(ctx, queueID, func(q *model.Queue) error {
		members, err := s.store.ChatMembers(ctx, q.ChatID)
		if err != nil {
			return err
		}
		inQueue := make(map[int64]bool, len(q.Entries))
		for _, e := range q.Entries {
			inQueue[e.UserID] = true
		}
		now := s.now()
		for _, id := range members {
			if !inQueue[id] {
				q.Entries = append(q.Entries, model.Entry{UserID: id, JoinedAt: now})
				added++
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return added, nil
}
