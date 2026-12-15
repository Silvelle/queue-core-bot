// Package keyboard builds the inline keyboards the bot attaches to messages.
package keyboard

import (
	"github.com/go-telegram/bot/models"

	"github.com/Silvelle/queue-core-bot/internal/callbacks"
	"github.com/Silvelle/queue-core-bot/internal/model"
)

// Board returns the buttons under a queue board. They're the same for
// everyone: each button acts on whoever presses it.
//
//	[ + Записаться ]  [ Выйти ]
//	[ В конец ]       [ Где я? ]
//	[     📋 Все очереди      ]
func Board(q model.Queue) *models.InlineKeyboardMarkup {
	b := func(text string, a callbacks.Action) models.InlineKeyboardButton {
		return models.InlineKeyboardButton{Text: text, CallbackData: callbacks.Encode(q.ID, a)}
	}

	all := []models.InlineKeyboardButton{b("📋 Все очереди", callbacks.All)}
	var rows [][]models.InlineKeyboardButton
	switch q.Phase {
	case model.QueueSignup:
		rows = [][]models.InlineKeyboardButton{
			{b("Планирую защищаться", callbacks.Signup), b("Отменить запись", callbacks.CancelSignup)},
			{b("Перемешать и опубликовать", callbacks.PublishDraw)},
		}
	case model.QueuePublished:
		rows = [][]models.InlineKeyboardButton{
			{b("Встать в конец", callbacks.Join), b("Выйти", callbacks.Leave)},
			{b("Где я?", callbacks.Where)},
		}
	default:
		rows = [][]models.InlineKeyboardButton{
			{b("+ Записаться", callbacks.Join), b("Выйти", callbacks.Leave)},
			{b("В конец", callbacks.ToEnd), b("Где я?", callbacks.Where)},
		}
	}

	if q.Closed && q.Phase != model.QueueOrdinary {
		rows = nil
	}
	return &models.InlineKeyboardMarkup{InlineKeyboard: append(rows, all)}
}

// Index returns the buttons under the chat's list of queues: one per
// queue, which posts that queue's board again at the bottom of the chat.
func Index(open []model.Queue) *models.InlineKeyboardMarkup {
	rows := make([][]models.InlineKeyboardButton, 0, len(open))
	for _, q := range open {
		rows = append(rows, []models.InlineKeyboardButton{{
			Text:         q.Name,
			CallbackData: callbacks.Encode(q.ID, callbacks.Show),
		}})
	}
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}
