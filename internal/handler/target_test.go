package handler

import (
	"errors"
	"testing"

	"github.com/Silvelle/queue-core-bot/internal/model"
)

func TestPickQueue(t *testing.T) {
	practice := model.Queue{ID: 1, Name: "Practice 4", BoardMsgID: 100}
	lab := model.Queue{ID: 8, Name: "Lab 2", BoardMsgID: 200}
	both := []model.Queue{practice, lab}

	tests := []struct {
		name    string
		open    []model.Queue
		replyTo int
		qname   string
		onlyOne bool
		wantID  int64
		wantErr error
	}{
		{"reply to a board", both, 200, "", true, 8, nil},
		{"reply wins over name", both, 200, "Practice 4", false, 8, nil},
		{"reply to another message is ignored", both, 999, "", true, 0, errWhichQueue},
		{"by name", both, 0, "Lab 2", false, 8, nil},
		{"by name, other case", both, 0, "lab 2", false, 8, nil},
		{"by number", both, 0, "#2", false, 8, nil},
		{"after earlier queue closes", []model.Queue{lab}, 0, "#1", false, 8, nil},
		{"number wins over reply", both, 100, "#2", false, 8, nil},
		{"unavailable number doesn't fall back to reply", both, 100, "#3", true, 0, errNoSuchNumber},
		{"unknown name", both, 0, "Lab 9", false, 0, errNoSuchName},
		{"only queue", []model.Queue{practice}, 0, "", true, 1, nil},
		{"only queue not allowed", []model.Queue{practice}, 0, "", false, 0, errWhichQueue},
		{"several queues", both, 0, "", true, 0, errWhichQueue},
		{"no queues", nil, 0, "", true, 0, errNoOpenQueues},
		{"no queues, with name", nil, 0, "Lab 2", false, 0, errNoSuchName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q, err := pickQueue(tt.open, tt.replyTo, tt.qname, tt.onlyOne)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if q.ID != tt.wantID {
				t.Errorf("picked queue %d, want %d", q.ID, tt.wantID)
			}
		})
	}
}

func TestSplitQueueTarget(t *testing.T) {
	tests := []struct {
		text, command, target string
		ok                    bool
	}{
		{"/add | #7", "/add", "#7", true},
		{"/add #7", "/add", "#7", true},
		{"/swap 1 2 #7", "/swap 1 2", "#7", true},
		{"/delete 2 #7  ", "/delete 2", "#7", true},
		{"/place @имя 3 | Практика 4", "/place @имя 3", "Практика 4", true},
		{"/delete 2", "/delete 2", "", true},
		{"/delete 2 |", "/delete 2 |", "", false},
	}
	for _, tt := range tests {
		if command, target, ok := splitQueueTarget(tt.text); command != tt.command || target != tt.target || ok != tt.ok {
			t.Errorf("splitQueueTarget(%q) = %q, %q, %t", tt.text, command, target, ok)
		}
	}
}
