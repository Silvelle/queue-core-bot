package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func TestRegisterIncludesRandomQueueInGroupMenus(t *testing.T) {
	scopes := make(chan string, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bottoken/setMyCommands" {
			t.Errorf("unexpected Telegram request: %s", r.URL.Path)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
		}
		var commands []models.BotCommand
		if err := json.Unmarshal([]byte(r.FormValue("commands")), &commands); err != nil {
			t.Error(err)
		}
		if !slices.ContainsFunc(commands, func(c models.BotCommand) bool { return c.Command == "randomqueue" }) {
			t.Error("menu missing /randomqueue")
		}
		var scope struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal([]byte(r.FormValue("scope")), &scope); err != nil {
			t.Error(err)
		}
		select {
		case scopes <- scope.Type:
		default:
			t.Error("too many menu registrations")
		}
		_, _ = fmt.Fprint(w, `{"ok":true,"result":true}`)
	}))
	defer server.Close()

	b, err := bot.New("token", bot.WithServerURL(server.URL), bot.WithSkipGetMe())
	if err != nil {
		t.Fatal(err)
	}
	h := &Handler{b: b}
	h.Register(context.Background())
	close(scopes)
	var got []string
	for scope := range scopes {
		got = append(got, scope)
	}
	slices.Sort(got)
	if want := []string{"all_chat_administrators", "all_group_chats", "default"}; !slices.Equal(got, want) {
		t.Fatalf("registered menu scopes %v, want %v", got, want)
	}
}
