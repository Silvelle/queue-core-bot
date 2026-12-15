package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/Silvelle/queue-core-bot/internal/service"
	"github.com/Silvelle/queue-core-bot/internal/storage/memory"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func TestCloseQueueListUsesOriginalNumbers(t *testing.T) {
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bottoken/sendMessage" {
			t.Errorf("unexpected Telegram request: %s", r.URL.Path)
		}
		_, _ = fmt.Fprint(w, `{"ok":true,"result":{"message_id":50}}`)
	}))
	defer server.Close()
	b, err := bot.New("token", bot.WithServerURL(server.URL), bot.WithSkipGetMe())
	if err != nil {
		t.Fatal(err)
	}
	svc := service.New(memory.New())
	h := &Handler{b: b, svc: svc, redraw: newRedrawer(ctx, func(context.Context, int64) error { return nil })}
	for _, name := range []string{"Первая", "Вторая", "Третья", "Четвёртая"} {
		if _, err := svc.Create(ctx, 10, 0, name, 1); err != nil {
			t.Fatal(err)
		}
	}
	checkOpen := func(want ...int64) {
		t.Helper()
		open, err := svc.OpenQueues(ctx, 10, 0)
		if err != nil {
			t.Fatal(err)
		}
		var got []int64
		for _, q := range open {
			got = append(got, q.ID)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("open queue IDs: %v, want %v", got, want)
		}
	}
	msg := &models.Message{ID: 10, Chat: models.Chat{ID: 10, Type: models.ChatTypeGroup}}
	h.closeQueue(ctx, msg, "#1 #5")
	checkOpen(1, 2, 3, 4)
	h.closeQueue(ctx, msg, "#1, #3 #3")
	checkOpen(2, 4)
}
