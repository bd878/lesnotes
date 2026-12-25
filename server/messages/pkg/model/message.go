package model

import (
	files "github.com/bd878/gallery/server/files/pkg/model"
)

type (
	Message struct {
		ID              int64                 `json:"id"`
		CreatedAt       string                `json:"created_at,omitempty"`
		UpdatedAt       string                `json:"updated_at,omitempty"`
		UserID          int64                 `json:"user_id"` // TODO: load user, == 0 for public user
		ParentID        int64                 `json:"-"`
		Position        int64                 `json:"-"`
		ChildrenPrivate bool                  `json:"-"`
		Name            string                `json:"name"`
		Count           int32                 `json:"count"` // count messages in this message thread
		FileIDs         []int64               `json:"-"`
		Files           []*files.File         `json:"files"`
		Translations    []*TranslationPreview `json:"translations"`
		Messages        *MessagesList         `json:"messages,omitempty"`
		Thread          *Identity             `json:"thread,omitempty"`
		ParentThread    *Identity             `json:"parent_thread,omitempty"`
		ParentMessage   *Identity             `json:"parent_message,omitempty"`
		Text            string                `json:"text"`
		Title           string                `json:"title"`
		Highlight       bool                  `json:"highlight"`
		Private         bool                  `json:"private"`
	}

	Identity struct {
		ID      int64  `json:"id"`
		Title   string `json:"title"`
		Name    string `json:"name"`
		Private bool   `json:"private"`
	}

	MessagesList struct {
		Messages    []*Message `json:"messages"`
		Name        string     `json:"name"` // thread name
		ID          int64      `json:"id"`   // thread id
		IsLastPage  bool       `json:"is_last_page"`
		IsFirstPage bool       `json:"is_first_page"`
		Total       int32      `json:"total"`
		Count       int32      `json:"count"`
		Offset      int32      `json:"offset"`
	}

	SendRequest struct {
		Text     string  `json:"text"`
		Title    string  `json:"title"`
		FileIDs  []int64 `json:"file_ids,omitempty"`
		Private  bool    `json:"private"`
		ThreadID int64   `json:"thread"`
	}

	SendResponse struct {
		Message *Message `json:"message"`
	}

	ReorderRequest struct {
		ID       int64 `json:"id"`
		ParentID int64 `json:"parent"`
		NextID   int64 `json:"next"`
		PrevID   int64 `json:"prev"`
	}

	ReorderResponse struct {
		ID          int64  `json:"id"`
		Description string `json:"description"`
	}

	PublishRequest struct {
		IDs []int64 `json:"ids"`
	}

	PublishResponse struct {
		IDs         []int64 `json:"ids"`
		Description string  `json:"description"`
	}

	PrivateRequest struct {
		IDs []int64 `json:"ids"`
	}

	PrivateResponse struct {
		IDs         []int64 `json:"ids"`
		Description string  `json:"description"`
	}

	ReadResponse struct {
		ThreadID    *int64     `json:"thread,omitempty"`
		Messages    []*Message `json:"messages"`
		IsLastPage  *bool      `json:"is_last_page"`
		IsFirstPage *bool      `json:"is_first_page,omitempty"`
		Count       *int32     `json:"count,omitempty"`
		Total       *int32     `json:"total,omitempty"`
		Offset      *int32     `json:"offset,omitempty"`
		Description string     `json:"description"`
	}

	ReadRequest struct {
		UserID    int64   `json:"user"`
		MessageID int64   `json:"id"`
		ThreadID  *int64  `json:"thread"`
		Limit     int     `json:"limit"`
		Offset    int     `json:"offset"`
		Asc       int     `json:"asc"`
		IDs       []int64 `json:"ids"`
		Name      string  `json:"name"`
	}

	IDLimitOffset struct {
		ID     int64 `json:"id"`
		Limit  int32 `json:"limit"`
		Offset int32 `json:"offset"`
	}

	ReadTreeRequest struct {
		HighlightID   int64            `json:"highlight"`
		HighlightName string           `json:"highlight_name"`
		MessageID     int64            `json:"root"`
		Name          string           `json:"name"`
		Limit         int32            `json:"limit"`
		Offset        int32            `json:"offset"`
		Leaves        []*IDLimitOffset `json:"leaves"`
	}

	ReadTreeResponse struct {
		List *MessagesList `json:"list"`
	}

	ReadPathRequest struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}

	ReadPathResponse struct {
		Messages []*Message `json:"path"`
		ThreadID int64      `json:"thread"`
	}

	DeleteRequest struct {
		IDs []int64 `json:"ids"`
	}

	DeleteResponse struct {
		Description string  `json:"description"`
		IDs         []int64 `json:"ids"`
	}

	UpdateRequest struct {
		MessageID int64   `json:"id"`
		Text      *string `json:"text,omitempty"`
		Title     *string `json:"title,omitempty"`
		Name      *string `json:"name,omitempty"`
		FileIDs   []int64 `json:"file_ids,omitempty"`
	}

	UpdateResponse struct {
		ID          int64  `json:"id"`
		UpdatedAt   int64  `json:"updated_at"`
		Description string `json:"description"`
	}
)
