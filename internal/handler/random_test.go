package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Silvelle/queue-core-bot/internal/callbacks"
	"github.com/Silvelle/queue-core-bot/internal/model"
	"github.com/Silvelle/queue-core-bot/internal/service"
	"github.com/Silvelle/queue-core-bot/internal/storage/memory"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func TestDrawButtonShowsAlertToNonCreator(t *testing.T) {
	ctx := context.Background()
	svc := service.New(memory.New())
	q, err := svc.CreateRandom(ctx, 10, 0, "Lab", 1)
	if err != nil {
		t.Fatal(err)
	}

	type callbackAnswer struct {
		id    string
		text  string
		alert string
	}
	answers := make(chan callbackAnswer, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bottoken/answerCallbackQuery" {
			t.Errorf("unexpected Telegram request: %s", r.URL.Path)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
		}
		answers <- callbackAnswer{r.FormValue("callback_query_id"), r.FormValue("text"), r.FormValue("show_alert")}
		_, _ = fmt.Fprint(w, `{"ok":true,"result":true}`)
	}))
	defer server.Close()
	b, err := bot.New("token", bot.WithServerURL(server.URL), bot.WithSkipGetMe())
	if err != nil {
		t.Fatal(err)
	}

	h := &Handler{b: b, svc: svc}
	h.boardPress(ctx, b, &models.Update{CallbackQuery: &models.CallbackQuery{
		ID:   "press",
		Data: callbacks.Encode(q.ID, callbacks.PublishDraw),
		From: models.User{ID: 2},
		Message: models.MaybeInaccessibleMessage{
			Message: &models.Message{Chat: models.Chat{ID: q.ChatID}},
		},
	}})
	select {
	case got := <-answers:
		if got.id != "press" || got.alert != "true" || got.text != "Перемешать очередь может только тот, кто её создал." {
			t.Errorf("callback answer: %+v", got)
		}
	default:
		t.Fatal("bot did not answer the button press")
	}
	current, err := svc.Queue(ctx, q.ID)
	if err != nil || current.Phase != model.QueueSignup {
		t.Fatalf("unauthorized draw changed queue: %+v, %v", current, err)
	}
}
