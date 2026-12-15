package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Silvelle/queue-core-bot/internal/model"
	"github.com/Silvelle/queue-core-bot/internal/storage/memory"
)

func TestNamedParticipantInRandomQueue(t *testing.T) {
	ctx := context.Background()
	s := New(memory.New())
	q, err := s.CreateRandom(ctx, chatID, 0, "Lab", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetSignup(ctx, q.ID, 2, true); err != nil {
		t.Fatal(err)
	}
	anna, err := s.AddNamed(ctx, q.ID, "Анна Петрова")
	if err != nil || anna.To != 2 || anna.UserID >= 0 {
		t.Fatalf("add named participant: %+v, %v", anna, err)
	}
	if _, err := s.AddNamed(ctx, q.ID, "анна петрова"); !errors.Is(err, model.ErrTargetInQueue) {
		t.Fatalf("duplicate named participant: %v", err)
	}
	if _, err := s.AddNamed(ctx, q.ID, "Иван\nПетров"); !errors.Is(err, model.ErrInvalidParticipantName) {
		t.Fatalf("multiline name: %v", err)
	}
	entry, err := s.AddNamed(ctx, q.ID, "Иван Петров")
	if err != nil || entry.To != 3 || entry.UserID == anna.UserID {
		t.Fatalf("another named participant: %+v, %v", entry, err)
	}
	if removed, err := s.Remove(ctx, q.ID, 3); err != nil || removed.ManualName != "Иван Петров" {
		t.Fatalf("remove before draw: %+v, %v", removed, err)
	}
	if err := s.PublishDraw(ctx, q.ID, 1); err != nil {
		t.Fatal(err)
	}
	draw := ids(t, s, q.ID)
	if !slices.Equal(slices.Sorted(slices.Values(draw)), []int64{anna.UserID, 2}) {
		t.Fatalf("draw roster: %v", draw)
	}
	if p, err := s.AddNamed(ctx, q.ID, "Мария"); err != nil || p.To != 3 {
		t.Fatalf("add after draw: %+v, %v", p, err)
	}
	if got := ids(t, s, q.ID); !slices.Equal(got[:2], draw) {
		t.Fatalf("adding a late participant changed the order: %v", got)
	}
}

func TestAddParticipantsIsAtomic(t *testing.T) {
	ctx := context.Background()
	s := New(memory.New())
	known(t, s, 12)
	q, err := s.CreateRandom(ctx, chatID, 0, "Lab", 1)
	if err != nil {
		t.Fatal(err)
	}
	items := []Participant{{Name: "Анна"}, {UserID: 12}, {UserID: 13}}
	_, err = s.AddParticipants(ctx, q.ID, items)
	var failed *ParticipantError
	if !errors.Is(err, model.ErrUnknownUser) || !errors.As(err, &failed) || failed.Item.UserID != 13 {
		t.Fatalf("batch error: %v", err)
	}
	if got := ids(t, s, q.ID); len(got) != 0 {
		t.Fatalf("failed batch changed queue: %v", got)
	}
	known(t, s, 13)
	if _, err := s.AddParticipants(ctx, q.ID, items); err != nil {
		t.Fatal(err)
	}
	if got := ids(t, s, q.ID); !slices.Equal(got, []int64{-1, 12, 13}) {
		t.Fatalf("batch roster: %v", got)
	}
}
