package service

import (
	"context"
	"math/rand/v2"
	"slices"

	"github.com/Silvelle/queue-core-bot/internal/model"
)

func (s *Service) CreateRandom(ctx context.Context, chatID int64, threadID int, name string, createdBy int64) (model.Queue, error) {
	return s.create(ctx, chatID, threadID, name, createdBy, model.QueueSignup)
}

func (s *Service) SetSignup(ctx context.Context, queueID, userID int64, attending bool) error {
	_, err := s.update(ctx, queueID, func(q *model.Queue) error {
		if q.Phase != model.QueueSignup {
			if q.Phase == model.QueuePublished {
				return model.ErrDrawPublished
			}
			return model.ErrSignupInactive
		}
		i := index(q, userID)
		switch {
		case attending && i < 0:
			q.Entries = append(q.Entries, model.Entry{UserID: userID, JoinedAt: s.now()})
		case !attending && i >= 0:
			q.Entries = slices.Delete(q.Entries, i, i+1)
		}
		return nil
	})
	return err
}

func (s *Service) PublishDraw(ctx context.Context, queueID, userID int64) error {
	_, err := s.update(ctx, queueID, func(q *model.Queue) error {
		if q.CreatedBy != userID {
			return model.ErrNotQueueCreator
		}
		switch q.Phase {
		case model.QueuePublished:
			return model.ErrDrawPublished
		case model.QueueSignup:
			rand.Shuffle(len(q.Entries), func(i, j int) {
				q.Entries[i], q.Entries[j] = q.Entries[j], q.Entries[i]
			})
			q.Phase = model.QueuePublished
			return nil
		default:
			return model.ErrSignupInactive
		}
	})
	return err
}
