package pkg

const (
	MessagesChannel     = "gallery.messages.Message"
	TranslationsChannel = "gallery.messages.Translation"
	CommentsChannel     = "gallery.messages.Comment"

	MessageCreatedEvent       = "messagesapi.MessageCreated"
	MessageDeletedEvent       = "messagesapi.MessageDeleted"
	MessageParentChangedEvent = "messagesapi.MessageParentChanged"
	MessageUpdatedEvent       = "messagesapi.MessageUpdated"
	MessagesPublishEvent      = "messagesapi.MessagesPublished"
	MessagesPrivateEvent      = "messagesapi.MessagesPrivated"

	TranslationCreatedEvent  = "messagesapi.TranslationCreated"
	TranslationDeletedEvent  = "messagesapi.TranslationDeleted"
	TranslationRestoredEvent = "messagesapi.TranslationRestored"
	TranslationUpdatedEvent  = "messagesapi.TranslationUpdated"

	CommentCreatedEvent         = "messagesapi.CommentCreated"
	CommentUpdatedEvent         = "messagesapi.CommentUpdated"
	CommentDeletedEvent         = "messagesapi.CommentDeleted"
	MessageCommentsDeletedEvent = "messagesapi.MessageCommentsDeleted"
)
