package model

import "time"

// QueuePhase distinguishes ordinary queues from each stage of a random draw.
type QueuePhase int

const (
	QueueOrdinary QueuePhase = 0
	QueueSignup   QueuePhase = 1
	// Value 2 was the confirmation phase; SQLite migrates it to QueueSignup.
	QueuePublished QueuePhase = 3
)

// Queue is a defense queue that belongs to one group chat, and to one topic
// of it if the group has topics.
//
// Entries are the sign-up roster in QueueSignup and the ordered line otherwise.
type Queue struct {
	ID     int64
	ChatID int64
	// ThreadID is the forum topic the queue lives in, or 0 for a group
	// without topics. Each topic has its own queues.
	ThreadID   int
	Name       string
	BoardMsgID int
	CreatedBy  int64
	CreatedAt  time.Time
	Closed     bool
	Phase      QueuePhase
	Entries    []Entry
}

// Entry is one registration or place in a queue. Manual entries have a
// queue-local negative UserID, not a Telegram account.
type Entry struct {
	UserID     int64
	JoinedAt   time.Time
	ManualName string
}

func (q Queue) AwaitingDraw() bool {
	return q.Phase == QueueSignup
}

// Position returns the 1-based position of a user, or 0 if they have no place.
func (q *Queue) Position(userID int64) int {
	if q.AwaitingDraw() {
		return 0
	}
	for i, e := range q.Entries {
		if e.UserID == userID {
			return i + 1
		}
	}
	return 0
}
