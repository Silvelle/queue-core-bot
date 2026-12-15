// Package storage defines how queues and users are persisted.
package storage

import (
	"context"

	"github.com/Silvelle/queue-core-bot/internal/model"
)

type Storage interface {
	// SaveUser inserts the user or replaces the stored one.
	SaveUser(ctx context.Context, u model.User) error
	// User returns model.ErrNotFound if the user is unknown.
	User(ctx context.Context, id int64) (model.User, error)
	// UserByUsername finds a user by their Telegram username, without the
	// "@" and ignoring case. It returns model.ErrNotFound if no known user
	// has it.
	UserByUsername(ctx context.Context, username string) (model.User, error)
	// SetChatMember records observed membership for a known user, or removes it.
	SetChatMember(ctx context.Context, chatID, userID int64, present bool) error
	// ChatMembers returns observed member IDs in ascending order.
	ChatMembers(ctx context.Context, chatID int64) ([]int64, error)

	// CreateQueue assigns a new ID and returns the stored queue.
	CreateQueue(ctx context.Context, q model.Queue) (model.Queue, error)
	// Queue returns model.ErrNotFound if there is no such queue.
	Queue(ctx context.Context, id int64) (model.Queue, error)
	// UpdateQueue replaces the stored queue, entries included.
	// It returns model.ErrNotFound if the queue does not exist.
	UpdateQueue(ctx context.Context, q model.Queue) error
	// CloseQueues closes distinct queue IDs atomically. If any target is
	// missing or already closed, it leaves all targets unchanged.
	CloseQueues(ctx context.Context, ids []int64) error
	// OpenQueues returns the queues of a chat's topic that are not closed,
	// oldest first. threadID is 0 for a group without topics.
	OpenQueues(ctx context.Context, chatID int64, threadID int) ([]model.Queue, error)
}
