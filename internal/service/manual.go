package service

import (
	"context"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Silvelle/queue-core-bot/internal/model"
)

// AddNamed appends a participant without looking up a Telegram account.
func (s *Service) AddNamed(ctx context.Context, queueID int64, name string) (Placed, error) {
	placed, err := s.AddParticipants(ctx, queueID, []Participant{{Name: name}})
	if err != nil {
		return Placed{}, err
	}
	return placed[0], nil
}

// Participant is either a Telegram user by ID or a manual entry by name.
type Participant struct {
	UserID int64
	Name   string
}

// ParticipantError identifies the item that prevented the whole batch.
type ParticipantError struct {
	Item Participant
	Err  error
}

func (e *ParticipantError) Error() string { return fmt.Sprintf("%+v: %v", e.Item, e.Err) }
func (e *ParticipantError) Unwrap() error { return e.Err }

// AddParticipants appends the batch in one update. No entries are saved if
// any item fails, or if the queue was closed before the update.
func (s *Service) AddParticipants(ctx context.Context, queueID int64, items []Participant) ([]Placed, error) {
	placed := make([]Placed, 0, len(items))
	_, err := s.update(ctx, queueID, func(q *model.Queue) error {
		for _, item := range items {
			var p Placed
			var err error
			if item.UserID != 0 {
				p, err = s.addAccount(ctx, q, item.UserID, AtEnd)
			} else {
				p, err = s.appendNamed(q, item.Name)
			}
			if err != nil {
				return &ParticipantError{Item: item, Err: err}
			}
			placed = append(placed, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return placed, nil
}

func (s *Service) appendNamed(q *model.Queue, name string) (Placed, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxNameLen || strings.ContainsFunc(name, func(r rune) bool {
		return unicode.IsControl(r) || unicode.In(r, unicode.Zl, unicode.Zp)
	}) {
		return Placed{}, model.ErrInvalidParticipantName
	}

	id := int64(-1)
	for _, e := range q.Entries {
		if strings.EqualFold(name, e.ManualName) {
			return Placed{}, model.ErrTargetInQueue
		}
		if e.UserID <= id {
			id = e.UserID - 1
		}
	}
	q.Entries = append(q.Entries, model.Entry{UserID: id, ManualName: name, JoinedAt: s.now()})
	return Placed{UserID: id, To: len(q.Entries)}, nil
}
