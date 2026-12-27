package domain

import (
	"errors"
	"github.com/bd878/gallery/server/internal/ddd"
)

const (
	MessageCreatedEvent  = "messages.MessageCreated"
	MessageDeletedEvent  = "messages.MessageDeleted"
	MessageRestoredEvent = "messages.MessageRestored"
	// TODO: user deleted: delete all messages
	MessageParentChangedEvent = "messages.MessageParentChanged"
	MessageUpdatedEvent       = "messages.MessageUpdated"
	MessagesPublishEvent      = "messages.MessagesPublished"
	MessagesPrivateEvent      = "messages.MessagesPrivated"
)

var (
	ErrIDRequired = errors.New("id is 0")
)

type MessageCreated struct {
	ID              int64
	ParentID        int64
	ChildrenPrivate bool
	UserID          int64
	Text            string
	Title           string
	Name            string
	Private         bool
	CreatedAt       string
	UpdatedAt       string
	FileIDs         []int64
}

func (MessageCreated) Key() string { return MessageCreatedEvent }

func CreateMessage(id, parentID int64, text, title string, fileIDs []int64, userID int64, private, childrenPrivate bool, name string, createdAt, updatedAt string) (ddd.Event, error) {
	if id == 0 {
		return nil, ErrIDRequired
	}
	/*TODO: other errors*/

	return ddd.NewEvent(MessageCreatedEvent, &MessageCreated{
		ID:              id,
		ParentID:        parentID,
		ChildrenPrivate: childrenPrivate,
		UserID:          userID,
		Text:            text,
		Title:           title,
		Name:            name,
		Private:         private,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
		FileIDs:         fileIDs,
	}), nil
}

type MessageDeleted struct {
	ID     int64
	UserID int64
	Name   string
}

func (MessageDeleted) Key() string { return MessageDeletedEvent }

func DeleteMessage(id, userID int64) (ddd.Event, error) {
	return ddd.NewEvent(MessageDeletedEvent, &MessageDeleted{
		ID:     id,
		UserID: userID,
	}), nil
}

type MessageRestored struct {
	ID              int64
	UserID          int64
	ParentID        int64
	ChildrenPrivate bool
	Name            string
	Title           string
	Text            string
	Private         bool
	CreatedAt       string
	UpdatedAt       string
}

func (MessageRestored) Key() string { return MessageRestoredEvent }

func RestoreMessage(message *MessageRestored) ddd.Event {
	return ddd.NewEvent(MessageRestoredEvent, message)
}

type MessageParentChanged struct {
	ID        int64
	UserID    int64
	ParentID  int64
	UpdatedAt string
}

func (MessageParentChanged) Key() string { return MessageParentChangedEvent }

func ChangeMessageParent(id, userID, parentID int64, updatedAt string) ddd.Event {
	return ddd.NewEvent(MessageParentChangedEvent, &MessageParentChanged{
		ID:        id,
		UserID:    userID,
		ParentID:  parentID,
		UpdatedAt: updatedAt,
	})
}

type MessageUpdated struct {
	ID        int64
	UserID    int64
	Text      *string
	Title     *string
	Name      *string
	UpdatedAt string
	FileIDs   []int64
}

func (MessageUpdated) Key() string { return MessageUpdatedEvent }

func UpdateMessage(id int64, text, title *string, fileIDs []int64, userID int64, name *string, updatedAt string) (ddd.Event, error) {
	if id == 0 {
		return nil, ErrIDRequired
	}

	return ddd.NewEvent(MessageUpdatedEvent, &MessageUpdated{
		ID:        id,
		UserID:    userID,
		Text:      text,
		Title:     title,
		Name:      name,
		UpdatedAt: updatedAt,
		FileIDs:   fileIDs,
	}), nil
}

type MessagesPublished struct {
	IDs       []int64
	UserID    int64
	UpdatedAt string
}

func (MessagesPublished) Key() string { return MessagesPublishEvent }

func PublishMessages(userID int64, ids []int64, updatedAt string) (ddd.Event, error) {
	if ids == nil {
		return nil, ErrIDRequired
	}

	return ddd.NewEvent(MessagesPublishEvent, &MessagesPublished{IDs: ids, UserID: userID, UpdatedAt: updatedAt}), nil
}

type MessagesPrivated struct {
	IDs       []int64
	UserID    int64
	UpdatedAt string
}

func (MessagesPrivated) Key() string { return MessagesPrivateEvent }

func PrivateMessages(userID int64, ids []int64, updatedAt string) (ddd.Event, error) {
	if ids == nil {
		return nil, ErrIDRequired
	}

	return ddd.NewEvent(MessagesPrivateEvent, &MessagesPrivated{IDs: ids, UserID: userID, UpdatedAt: updatedAt}), nil
}
