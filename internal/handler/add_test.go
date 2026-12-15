package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/Silvelle/queue-core-bot/internal/service"
	"github.com/Silvelle/queue-core-bot/internal/storage/memory"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func TestAddToNamedQueueByReply(t *testing.T) {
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
	other, err := svc.Create(ctx, 10, 0, "Практика", 1)
	if err != nil {
		t.Fatal(err)
	}
	draw, err := svc.CreateRandom(ctx, 10, 0, "Лабораторная №3", 1)
	if err != nil {
		t.Fatal(err)
	}

	msg := &models.Message{
		ID:   51,
		Chat: models.Chat{ID: 10, Type: models.ChatTypeGroup},
		From: &models.User{ID: 1},
		Text: "/add | Лабораторная №3",
		ReplyToMessage: &models.Message{
			ID:   40,
			From: &models.User{ID: 2, FirstName: "Аня"},
		},
	}
	h.add(ctx, msg, "")
	msg.ID++
	msg.Text = fmt.Sprintf("/add #%d", draw.ID)
	msg.ReplyToMessage.From = &models.User{ID: 3, FirstName: "Маша"}
	h.add(ctx, msg, "")

	got, err := svc.Queue(ctx, draw.ID)
	if err != nil || len(got.Entries) != 2 || got.Entries[0].UserID != 2 || got.Entries[1].UserID != 3 {
		t.Fatalf("named roster: %+v, %v", got, err)
	}
	untouched, err := svc.Queue(ctx, other.ID)
	if err != nil || len(untouched.Entries) != 0 {
		t.Fatalf("other roster: %+v, %v", untouched, err)
	}
}

func TestAddListUsesRenumberedQueue(t *testing.T) {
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
	for _, name := range []string{"Первая", "Вторая", "Третья"} {
		if _, err := svc.CreateRandom(ctx, 10, 0, name, 1); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.Close(ctx, 2); err != nil {
		t.Fatal(err)
	}
	h.saveUser(ctx, models.User{ID: 25, FirstName: "Катя"})
	h.addList(ctx, &models.Message{
		ID:   51,
		Chat: models.Chat{ID: 10, Type: models.ChatTypeGroup},
		From: &models.User{ID: 1},
		Text: "/addlist #2\nАнна Петрова\n25; Иван Сидоров",
	}, "")
	q, err := svc.Queue(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, e := range q.Entries {
		ids = append(ids, e.UserID)
	}
	if !slices.Equal(ids, []int64{-1, 25, -2}) {
		t.Fatalf("batch in renumbered queue: %v", ids)
	}
	if text, err := h.boardText(ctx, q); err != nil || !strings.Contains(text, "#2 Третья") {
		t.Fatalf("renumbered board: %q, %v", text, err)
	}
}

func TestAddByUsernameAfterGroupMessage(t *testing.T) {
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bottoken/setMyCommands":
			_, _ = fmt.Fprint(w, `{"ok":true,"result":true}`)
		case "/bottoken/sendMessage":
			_, _ = fmt.Fprint(w, `{"ok":true,"result":{"message_id":50}}`)
		default:
			t.Errorf("unexpected Telegram request: %s", r.URL.Path)
		}
	}))
	defer server.Close()
	b, err := bot.New("token", bot.WithServerURL(server.URL), bot.WithSkipGetMe(), bot.WithNotAsyncHandlers())
	if err != nil {
		t.Fatal(err)
	}
	svc := service.New(memory.New())
	h := &Handler{b: b, svc: svc, redraw: newRedrawer(ctx, func(context.Context, int64) error { return nil })}
	h.Register(ctx)

	chat := models.Chat{ID: 10, Type: models.ChatTypeSupergroup}
	q, err := svc.CreateRandom(ctx, chat.ID, 0, "Лабораторная №3", 1)
	if err != nil {
		t.Fatal(err)
	}
	b.ProcessUpdate(ctx, &models.Update{Message: &models.Message{
		ID:   41,
		Chat: chat,
		From: &models.User{ID: 2, FirstName: "Аня", Username: "student"},
		Text: "Обычное сообщение",
	}})
	b.ProcessUpdate(ctx, &models.Update{Message: &models.Message{
		ID:   42,
		Chat: chat,
		From: &models.User{ID: 1},
		Text: fmt.Sprintf("/add @student #%d", q.ID),
		Entities: []models.MessageEntity{{
			Type: models.MessageEntityTypeMention, Offset: 5, Length: len("@student"),
		}},
	}})

	got, err := svc.Queue(ctx, q.ID)
	if err != nil || len(got.Entries) != 1 || got.Entries[0].UserID != 2 {
		t.Fatalf("signup roster: %+v, %v", got, err)
	}
}
