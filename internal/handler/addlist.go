package handler

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/Silvelle/queue-core-bot/internal/model"
	"github.com/Silvelle/queue-core-bot/internal/service"
	"github.com/go-telegram/bot/models"
)

const maxAddList = 20

func (h *Handler) addList(ctx context.Context, msg *models.Message, _ string) {
	command, target, ok := splitQueueTarget(msg.Text)
	if !ok {
		h.reply(ctx, msg, queueTargetUsageText)
		return
	}
	_, args, _ := parseCommand(command, h.botUsername)
	if i := strings.IndexFunc(args, unicode.IsSpace); i >= 0 && target == "" {
		if _, ok := queueNumber(args[:i]); ok {
			target, args = args[:i], strings.TrimSpace(args[i:])
		}
	}
	items, invalid := parseAddList(args)
	if invalid != "" {
		h.reply(ctx, msg, fmt.Sprintf("«%s»: укажите имя или положительный числовой Telegram ID. Никого не добавил.", invalid))
		return
	}
	if len(items) == 0 || len(items) > maxAddList {
		h.reply(ctx, msg, addListUsageText)
		return
	}
	q, ok := h.mutationQueue(ctx, msg, target)
	if !ok {
		return
	}
	tried := make(map[int64]bool)
	for {
		_, err := h.svc.AddParticipants(ctx, q.ID, items)
		if err == nil {
			h.redraw.Schedule(q.ID)
			h.reply(ctx, msg, fmt.Sprintf("%s: добавлено в конец списка — %d.", q.Name, len(items)))
			return
		}
		var failed *service.ParticipantError
		if !errors.As(err, &failed) {
			h.replyError(ctx, msg, "add list", err)
			return
		}
		label := failed.Item.Name
		if id := failed.Item.UserID; id != 0 {
			label = strconv.FormatInt(id, 10)
			if errors.Is(err, model.ErrUnknownUser) && !tried[id] {
				tried[id] = true
				if h.learnMember(ctx, q.ChatID, id) {
					continue
				}
			}
		}
		h.reply(ctx, msg, fmt.Sprintf("«%s»: %s Никого не добавил.", label, h.userError(err, "add list to queue %d", q.ID)))
		return
	}
}

func parseAddList(args string) (items []service.Participant, invalid string) {
	for _, field := range strings.FieldsFunc(args, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r'
	}) {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		digits := strings.TrimLeft(field, "+-")
		if digits != "" && strings.Trim(digits, "0123456789") == "" {
			id, err := strconv.ParseInt(field, 10, 64)
			if err != nil || id <= 0 {
				return nil, field
			}
			items = append(items, service.Participant{UserID: id})
		} else if strings.HasPrefix(field, "@") || strings.HasPrefix(field, "#") {
			return nil, field
		} else {
			items = append(items, service.Participant{Name: field})
		}
	}
	return items, ""
}
