package service

import (
	"context"
	"slices"
	"testing"

	"github.com/Silvelle/queue-core-bot/internal/storage/memory"
)

func TestAddObservedMembers(t *testing.T) {
	ctx := context.Background()
	s := New(memory.New())
	known(t, s, 2, 3, 4, 5)
	for id, chat := range map[int64]int64{2: chatID, 3: chatID, 4: chatID, 5: chatID + 1} {
		if err := s.SetChatMember(ctx, chat, id, true); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SetChatMember(ctx, chatID, 4, false); err != nil {
		t.Fatal(err)
	}
	q, err := s.CreateRandom(ctx, chatID, 0, "Lab", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetSignup(ctx, q.ID, 3, true); err != nil {
		t.Fatal(err)
	}
	if n, err := s.AddObservedMembers(ctx, q.ID); err != nil || n != 1 {
		t.Fatalf("add observed members: %d, %v", n, err)
	}
	if n, err := s.AddObservedMembers(ctx, q.ID); err != nil || n != 0 {
		t.Fatalf("repeat add: %d, %v", n, err)
	}
	if got := ids(t, s, q.ID); !slices.Equal(got, []int64{3, 2}) {
		t.Fatalf("roster = %v, want [3 2]", got)
	}
}
