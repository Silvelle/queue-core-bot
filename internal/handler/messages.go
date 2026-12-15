package handler

import (
	"errors"
	"fmt"

	"github.com/Silvelle/queue-core-bot/internal/model"
	"github.com/Silvelle/queue-core-bot/internal/service"
)

const (
	helpText = `Я веду очереди на защиту в этом чате.

Обозначения:
<…> — обязательно
<*…> — можно не указывать
«или» — подойдёт любой из вариантов

/new <название> — создать очередь: /new Практика 4
/randomqueue <название> — создать очередь с жеребьёвкой
/swap <номер> — поменяться с тем, кто на этом месте: /swap 5
/swap <кто> <с кем> — поменять местами двух человек: /swap 1 3
/add <ID или @имя> <*место> — добавить человека, без места — в конец: /add @username 3
/addname <имя> — добавить человека вручную, без Telegram ID: /addname Анна Петрова #7
/addlist — добавить список имён и ID: /addlist #7 Анна Петрова, 123456789
/addall #номер — добавить всех известных боту участников этого чата
/place <номер, ID или @имя> <*место> — переставить человека, без места — в конец: /place 7 3
/delete <номер, ID или @имя> — убрать человека из очереди: /delete 4
/close <название или #номер> — закрыть очередь; /close #1 #3 — закрыть несколько
/queues — список открытых очередей
/show <название> — показать доску очереди внизу чата

Встать в очередь и выйти — кнопками под доской.
В очереди с жеребьёвкой создатель один раз перемешивает тех, кто записался. После жеребьёвки можно встать в конец.
/add можно отправить ответом на сообщение человека, тогда имя не нужно.
Номер очереди виден на её доске и в /queues. Примеры: /show #7, /close #7, /add @имя #7, /delete 2 #7.
Для /add, /addname, /delete, /place и /swap добавьте #номер в конец команды или ответьте на доску. Название можно указать после |.`

	privateChatText      = "Очереди работают в групповых чатах. Добавьте меня в группу и отправьте там /new <название>."
	newUsageText         = "Укажите название, например /new Практика 4"
	randomQueueUsageText = "Укажите название, например /randomqueue Практика 4"
	badButtonText        = "Эта кнопка больше не работает."
	genericErrText       = "Что-то пошло не так. Попробуйте ещё раз."

	swapUsageText        = "Укажите, с кем поменяться: /swap 5. Или кого с кем: /swap 1 3 — по номерам или ID."
	deleteUsageText      = "Укажите, кого убрать из очереди: /delete 4 — по номеру или ID."
	placeUsageText       = "Укажите, кого и куда переставить: /place 7 3 — человека с №7 на №3, /place 7 — в конец. Вместо номера можно указать ID или @имя."
	addUsageText         = "Укажите, кого добавить: /add @имя, /add <ID> или ответьте командой /add на сообщение этого человека. Место можно указать после: /add @имя 3, иначе — в конец."
	addNameUsageText     = "Укажите имя человека, например /addname Анна Петрова. Если очередей несколько, добавьте номер: /addname Анна Петрова #7."
	addListUsageText     = "Укажите от 1 до 20 имён или числовых Telegram ID через запятую, точку с запятой или с новой строки. Например: /addlist #7 Анна Петрова, 123456789."
	addAllUsageText      = "Укажите номер очереди: /addall #7. Будут добавлены только участники этого чата, которых бот уже видел."
	queueTargetUsageText = "Добавьте #номер очереди в конец команды, например /delete 2 #7. Название можно указать после |. Номера видны в /queues."
	closeUsageText       = "Укажите номер или название очереди либо ответьте на её доску. Чтобы закрыть несколько: /close #1 #3."
	noQueuesText         = "Здесь нет открытых очередей. Создайте: /new <название>"
	whichQueueText       = "Открыто несколько очередей. Отправьте команду ответом на доску нужной."
	noSuchQueueText      = "Здесь нет открытой очереди с таким названием."
	noSuchNumberText     = "Здесь нет открытой очереди с таким номером."
	showUsageText        = "Укажите номер или название очереди, например /show #7, или отправьте /show ответом на её доску."

	leftText = "Вы вышли из очереди."
)

// errorTexts is what a person sees for each rule the service enforces.
var errorTexts = map[error]string{
	model.ErrNotFound:               "Этой очереди больше нет.",
	model.ErrQueueClosed:            "Очередь закрыта.",
	model.ErrAlreadyJoined:          "Вы уже в очереди.",
	model.ErrNotInQueue:             "Вас нет в этой очереди. Сначала нажмите «+ Записаться».",
	model.ErrQueueExists:            "Очередь с таким названием уже открыта.",
	model.ErrInvalidName:            "Название должно быть от 1 до 64 символов.",
	model.ErrInvalidPosition:        "На этом месте никого нет.",
	model.ErrSelfSwap:               "Нельзя поменяться местами с самим собой.",
	model.ErrTargetNotInQueue:       "Этого человека нет в очереди. Добавить его можно командой /add.",
	model.ErrTargetInQueue:          "Этот человек уже в очереди.",
	model.ErrAlreadyThere:           "Этот человек уже стоит на этом месте.",
	model.ErrUnknownUser:            "Человека с таким ID нет в этом чате.",
	model.ErrNotQueueCreator:        "Перемешать очередь может только тот, кто её создал.",
	model.ErrSignupInactive:         "В этой очереди нет записи на жеребьёвку.",
	model.ErrDrawPending:            "Места появятся после жеребьёвки. Чтобы участвовать, нажмите «Записаться».",
	model.ErrDrawPublished:          "Очередь уже сформирована. Если вас нет в очереди, нажмите «Записаться» на обновлённой доске.",
	model.ErrRandomOrder:            "В очереди с жеребьёвкой нельзя вручную менять порядок.",
	model.ErrRandomAddPosition:      "В очередь с жеребьёвкой можно добавить только в конец. Используйте /add без номера места.",
	model.ErrInvalidParticipantName: "Имя должно быть в одну строку и содержать от 1 до 64 символов.",
}

// errorText turns a service error into a short message. known is false for
// errors that aren't the person's fault, like a broken database: they get a
// generic message, and their details belong in the log, not the chat.
func errorText(err error) (text string, known bool) {
	for target, text := range errorTexts {
		if errors.Is(err, target) {
			return text, true
		}
	}
	return genericErrText, false
}

func joinedText(pos int) string {
	return fmt.Sprintf("Вы записались. Ваше место: №%d.", pos)
}
func toEndText(pos int) string {
	return fmt.Sprintf("Вы перешли в конец. Ваше место: №%d.", pos)
}

func whereText(pos, total int) string {
	if pos == 0 {
		return "Вас нет в этой очереди."
	}
	if pos == 1 {
		return fmt.Sprintf("Вы №1 из %d. Сейчас ваша очередь!", total)
	}
	return fmt.Sprintf("Вы №%d из %d. Перед вами: %d.", pos, total, pos-1)
}

// swappedText is the public line posted after a swap, so everyone can see
// who moved whom. Positions are the ones before the swap.
func swappedText(queue, user, target string, from, to int) string {
	return fmt.Sprintf("%s: %s №%d ⇄ %s №%d", queue, user, from, target, to)
}

// placedText is the public line posted after /place and /add: they move
// other people, so everyone should see it.
func placedText(queue, user string, p service.Placed) string {
	if p.Added() {
		return fmt.Sprintf("%s добавлен в очередь под номером %d", user, p.To)
	}
	return fmt.Sprintf("%s: %s №%d → №%d", queue, user, p.From, p.To)
}

func randomAddedText(queue, user string) string {
	return fmt.Sprintf("%s: %s добавлен(а) в конец списка.", queue, user)
}

// unknownMentionText explains a @username the bot can't match to anyone.
func unknownMentionText(name string) string {
	return fmt.Sprintf("Не могу найти %s по @username. Отправьте /add в ответ на сообщение человека или добавьте его вручную: /addname Имя Фамилия. Если очередей несколько, укажите номер в конце команды.", name)
}

// removedText is the public line posted after /delete.
func removedText(queue, user string, from int) string {
	return fmt.Sprintf("%s: %s убран(а) из очереди, место №%d освободилось", queue, user, from)
}

func closedText(queue string) string {
	return fmt.Sprintf("Очередь «%s» закрыта.", queue)
}

// pickErrorText explains why pickQueue couldn't find the queue a command
// is about. usage is shown when the command needs more information.
func pickErrorText(err error, usage string) string {
	switch {
	case errors.Is(err, errNoOpenQueues):
		return noQueuesText
	case errors.Is(err, errNoSuchName):
		return noSuchQueueText
	case errors.Is(err, errNoSuchNumber):
		return noSuchNumberText
	case errors.Is(err, errWhichQueue):
		if usage != "" {
			return usage
		}
		return whichQueueText
	}
	return genericErrText
}
