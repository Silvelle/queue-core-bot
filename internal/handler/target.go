package handler

import (
	"errors"
	"strconv"
	"strings"
	"unicode"

	"github.com/Silvelle/queue-core-bot/internal/model"
)

var (
	errNoOpenQueues = errors.New("no open queues in this chat")
	errWhichQueue   = errors.New("several queues are open")
	errNoSuchName   = errors.New("no open queue with this name")
	errNoSuchNumber = errors.New("no open queue with this number")
)

// pickQueue finds the queue a command is about, among the chat's open
// queues:
//
//  1. the queue with the explicit #number, if given;
//  2. otherwise the queue whose board the command replies to;
//  3. otherwise the queue called target, if a name was given;
//  4. otherwise the only open queue, if onlyOne is allowed and there is one.
//
// A reply to some other message is ignored, as if there were no reply.
func pickQueue(open []model.Queue, replyToMsgID int, target string, onlyOne bool) (model.Queue, error) {
	if number, ok := queueNumber(target); ok {
		if number <= int64(len(open)) {
			return open[number-1], nil
		}
		return model.Queue{}, errNoSuchNumber
	}

	if replyToMsgID != 0 {
		for _, q := range open {
			if q.BoardMsgID == replyToMsgID {
				return q, nil
			}
		}
	}

	if target != "" {
		for _, q := range open {
			if strings.EqualFold(q.Name, target) {
				return q, nil
			}
		}
		return model.Queue{}, errNoSuchName
	}

	switch {
	case len(open) == 0:
		return model.Queue{}, errNoOpenQueues
	case onlyOne && len(open) == 1:
		return open[0], nil
	default:
		return model.Queue{}, errWhichQueue
	}
}

func queueNumber(target string) (int64, bool) {
	digits, ok := strings.CutPrefix(target, "#")
	if !ok {
		return 0, false
	}
	id, err := strconv.ParseUint(digits, 10, 63)
	return int64(id), err == nil && id > 0
}

// splitQueueTarget separates a trailing #number or "| target" before mention
// resolution. Truncating the text keeps offsets for earlier mentions valid.
func splitQueueTarget(text string) (command, target string, ok bool) {
	if command, target, found := strings.Cut(text, " | "); found {
		target = strings.TrimSpace(target)
		return command, target, target != ""
	}
	trimmed := strings.TrimRightFunc(text, unicode.IsSpace)
	if strings.HasSuffix(trimmed, " |") {
		return text, "", false
	}
	if i := strings.LastIndexFunc(trimmed, unicode.IsSpace); i >= 0 {
		if _, ok := queueNumber(trimmed[i+1:]); ok {
			return trimmed[:i], trimmed[i+1:], true
		}
	}
	return text, "", true
}
