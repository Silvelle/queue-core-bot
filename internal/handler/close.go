package handler

import (
	"context"
	"fmt"
	"log"
	"slices"
	"strings"
	"unicode"

	"github.com/Silvelle/queue-core-bot/internal/model"
	"github.com/go-telegram/bot/models"
)

func (h *Handler) closeQueue(ctx context.Context, msg *models.Message, target string) {
	var queues []model.Queue
	if numbers, ok := closeNumbers(target); ok {
		open, err := h.svc.OpenQueues(ctx, msg.Chat.ID, topicOf(msg))
		if err != nil {
			h.replyError(ctx, msg, "list open queues", err)
			return
		}
		// Resolve every display number before closing anything: the numbers
		// will change as soon as the batch commits.
		for _, n := range numbers {
			if n > int64(len(open)) {
				h.reply(ctx, msg, fmt.Sprintf("Очередь #%d не найдена. Ни одна очередь не закрыта.", n))
				return
			}
			queues = append(queues, open[n-1])
		}
	} else {
		q, ok := h.commandQueue(ctx, msg, target, false, closeUsageText)
		if !ok {
			return
		}
		queues = []model.Queue{q}
	}

	ids := make([]int64, 0, len(queues))
	names := make([]string, 0, len(queues))
	for _, q := range queues {
		ids = append(ids, q.ID)
		names = append(names, "«"+q.Name+"»")
	}
	if err := h.svc.CloseQueues(ctx, ids); err != nil {
		h.replyError(ctx, msg, "close queues", err)
		return
	}
	for _, id := range ids {
		h.redraw.Schedule(id)
	}
	open, err := h.svc.OpenQueues(ctx, msg.Chat.ID, topicOf(msg))
	if err != nil {
		log.Printf("reload queue numbers after closing queues %v: %v", ids, err)
	} else {
		first := slices.Min(ids)
		for _, next := range open {
			if next.ID > first {
				h.redraw.Schedule(next.ID)
			}
		}
	}
	if len(queues) == 1 {
		h.reply(ctx, msg, closedText(queues[0].Name))
	} else {
		h.reply(ctx, msg, "Закрыты очереди: "+strings.Join(names, ", ")+".")
	}
}

// closeNumbers recognizes a list of #numbers. Anything else is an ordinary
// queue name; such names can themselves contain spaces and commas.
func closeNumbers(target string) ([]int64, bool) {
	fields := strings.FieldsFunc(target, func(r rune) bool {
		return r == ',' || r == ';' || unicode.IsSpace(r)
	})
	if len(fields) == 0 {
		return nil, false
	}
	numbers := make([]int64, 0, len(fields))
	seen := make(map[int64]bool)
	for _, field := range fields {
		n, ok := queueNumber(field)
		if !ok {
			return nil, false
		}
		if !seen[n] {
			numbers = append(numbers, n)
			seen[n] = true
		}
	}
	return numbers, true
}
