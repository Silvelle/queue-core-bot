package handler

import (
	"context"
	"fmt"
	"log"

	"github.com/go-telegram/bot/models"
)

func isGroup(chat models.Chat) bool {
	return chat.Type == models.ChatTypeGroup || chat.Type == models.ChatTypeSupergroup
}

func (h *Handler) rememberMember(ctx context.Context, chatID int64, user models.User) {
	if !user.IsBot && user.ID > 0 && h.saveUser(ctx, user) {
		h.setObservedMember(ctx, chatID, user.ID, true)
	}
}

func (h *Handler) setObservedMember(ctx context.Context, chatID, userID int64, present bool) {
	if err := h.svc.SetChatMember(ctx, chatID, userID, present); err != nil {
		log.Printf("record member %d in chat %d: %v", userID, chatID, err)
	}
}

func (h *Handler) observeGroupMessage(ctx context.Context, msg *models.Message) {
	if msg.From != nil && msg.SenderChat == nil {
		h.rememberMember(ctx, msg.Chat.ID, *msg.From)
	}
	for _, user := range msg.NewChatMembers {
		h.rememberMember(ctx, msg.Chat.ID, user)
	}
	if user := msg.LeftChatMember; user != nil && !user.IsBot {
		h.setObservedMember(ctx, msg.Chat.ID, user.ID, false)
	}
}

func (h *Handler) addAll(ctx context.Context, msg *models.Message, target string) {
	q, ok := h.commandQueue(ctx, msg, target, true, addAllUsageText)
	if !ok {
		return
	}
	n, err := h.svc.AddObservedMembers(ctx, q.ID)
	if err != nil {
		h.replyError(ctx, msg, "add known chat members", err)
		return
	}
	if n == 0 {
		h.reply(ctx, msg, "Нет новых участников, которых бот знает в этом чате.")
		return
	}
	h.redraw.Schedule(q.ID)
	h.reply(ctx, msg, fmt.Sprintf("%s: добавлено известных участников чата — %d.", q.Name, n))
}
