package service

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/Silvelle/queue-core-bot/internal/model"
	"github.com/Silvelle/queue-core-bot/internal/storage/memory"
)

func TestRandomQueueWorkflow(t *testing.T) {
	ctx := context.Background()
	s := New(memory.New())
	const creator = 9
	q, err := s.CreateRandom(ctx, chatID, 0, "Lab", creator)
	if err != nil || q.Phase != model.QueueSignup {
		t.Fatalf("create random queue: %+v, %v", q, err)
	}
	check := func(err, want error) {
		t.Helper()
		if !errors.Is(err, want) {
			t.Fatalf("got %v, want %v", err, want)
		}
	}
	check(s.SetSignup(ctx, q.ID, 2, true), nil)
	check(s.SetSignup(ctx, q.ID, 3, true), nil)
	check(s.SetSignup(ctx, q.ID, 3, true), nil) // Duplicate button press.
	check(s.SetSignup(ctx, q.ID, 4, true), nil)
	check(s.SetSignup(ctx, q.ID, 4, false), nil)
	if got := ids(t, s, q.ID); !slices.Equal(got, []int64{2, 3}) {
		t.Fatalf("sign-ups: %v", got)
	}
	_, err = s.Join(ctx, q.ID, 1)
	check(err, model.ErrDrawPending)
	check(s.PublishDraw(ctx, q.ID, 2), model.ErrNotQueueCreator)
	check(s.PublishDraw(ctx, q.ID, creator), nil)
	draw := ids(t, s, q.ID)
	if got := slices.Sorted(slices.Values(draw)); !slices.Equal(got, []int64{2, 3}) {
		t.Fatalf("draw pool: %v, want only users 2 and 3", got)
	}
	check(s.PublishDraw(ctx, q.ID, creator), model.ErrDrawPublished)
	check(s.SetSignup(ctx, q.ID, 2, false), model.ErrDrawPublished)
	check(s.SetSignup(ctx, q.ID, 1, true), model.ErrDrawPublished)
	_, err = s.Swap(ctx, q.ID, 1, 2)
	check(err, model.ErrRandomOrder)
	_, err = s.SwapWithPosition(ctx, q.ID, 2, 1)
	check(err, model.ErrRandomOrder)
	_, err = s.Place(ctx, q.ID, 2, 1)
	check(err, model.ErrRandomOrder)
	_, err = s.Add(ctx, q.ID, 1, AtEnd)
	check(err, model.ErrUnknownUser)
	_, err = s.ToEnd(ctx, q.ID, 2)
	check(err, model.ErrRandomOrder)
	for i, user := range []int64{1, 4} {
		pos, err := s.Join(ctx, q.ID, user)
		if err != nil || pos != i+3 {
			t.Fatalf("late join: position %d, error %v", pos, err)
		}
	}
	if got, want := ids(t, s, q.ID), append(slices.Clone(draw), 1, 4); !slices.Equal(got, want) {
		t.Fatalf("after late joins: %v, want %v", got, want)
	}
	check(s.Leave(ctx, q.ID, draw[0]), nil)
	pos, err := s.Join(ctx, q.ID, draw[0])
	if err != nil || pos != 4 {
		t.Fatalf("rejoin: position %d, error %v", pos, err)
	}
	if got, want := ids(t, s, q.ID), []int64{draw[1], 1, 4, draw[0]}; !slices.Equal(got, want) {
		t.Fatalf("after rejoin: %v, want %v", got, want)
	}
}

func TestAddToRandomQueue(t *testing.T) {
	ctx := context.Background()
	s := New(memory.New())
	known(t, s, 2, 3, 4)
	q, err := s.CreateRandom(ctx, chatID, 0, "Lab", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetSignup(ctx, q.ID, 2, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Add(ctx, q.ID, 3, 1); !errors.Is(err, model.ErrRandomAddPosition) {
		t.Fatalf("add to a specified position during signup: %v", err)
	}
	if p, err := s.Add(ctx, q.ID, 3, AtEnd); err != nil || p.To != 2 {
		t.Fatalf("add to signup list: %+v, %v", p, err)
	}
	if _, err := s.Add(ctx, q.ID, 3, AtEnd); !errors.Is(err, model.ErrTargetInQueue) {
		t.Fatalf("duplicate add: %v", err)
	}
	roster, err := s.Queue(ctx, q.ID)
	if err != nil {
		t.Fatal(err)
	}
	if names, err := s.Names(ctx, roster); err != nil || names[2] == "" || names[3] == "" {
		t.Fatalf("signup roster names: %v, %v", names, err)
	}
	if err := s.PublishDraw(ctx, q.ID, 1); err != nil {
		t.Fatal(err)
	}
	draw := ids(t, s, q.ID)
	if !slices.Equal(slices.Sorted(slices.Values(draw)), []int64{2, 3}) {
		t.Fatalf("draw should include the person added manually: %v", draw)
	}
	if _, err := s.Add(ctx, q.ID, 4, 1); !errors.Is(err, model.ErrRandomAddPosition) {
		t.Fatalf("add to a specified position after draw: %v", err)
	}
	if p, err := s.Add(ctx, q.ID, 4, AtEnd); err != nil || p.To != 3 {
		t.Fatalf("add after draw: %+v, %v", p, err)
	}
	if got, want := ids(t, s, q.ID), append(draw, 4); !slices.Equal(got, want) {
		t.Fatalf("after manual add: %v, want %v", got, want)
	}
}

func TestConcurrentPublishAndSignup(t *testing.T) {
	ctx := context.Background()
	s := New(memory.New())
	q, err := s.CreateRandom(ctx, chatID, 0, "Lab", 1)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	published := make([]error, 2)
	for i := range published {
		wg.Go(func() { published[i] = s.PublishDraw(ctx, q.ID, 1) })
	}
	var signup error
	wg.Go(func() { signup = s.SetSignup(ctx, q.ID, 2, true) })
	wg.Wait()

	if published[0] != nil {
		published[0], published[1] = published[1], published[0]
	}
	if published[0] != nil || !errors.Is(published[1], model.ErrDrawPublished) {
		t.Fatalf("publish results: %v, want one success and one refusal", published)
	}
	roster := ids(t, s, q.ID)
	if signup == nil {
		if !slices.Equal(roster, []int64{2}) {
			t.Fatalf("accepted signup missing from draw: %v", roster)
		}
	} else if !errors.Is(signup, model.ErrDrawPublished) || len(roster) != 0 {
		t.Fatalf("rejected signup: %v, draw: %v", signup, roster)
	}
}
