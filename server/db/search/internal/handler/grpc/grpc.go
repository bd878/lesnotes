package grpc

import (
	"context"

	"github.com/bd878/gallery/server/api/search"
)

type MessagesRepository interface {
	SearchUserMessages(ctx context.Context, userID int64, substr string, public *int32) ([]*search.SearchMessage, error)
	SearchSubtree(ctx context.Context, userID int64, substr string, parentID int64, name string, public *int32) ([]*search.SearchMessage, error)
	SaveMessage(ctx context.Context, id, userID, parentID int64, name, title, text string, private, childrenPrivate bool, createdAt, updatedAt string) error
	ChangeMessageParent(ctx context.Context, id, userID, parentID int64, updatedAt string) error
	UpdateMessage(ctx context.Context, id, userID int64, name, title, text *string, updatedAt string) error
	PrivateMessages(ctx context.Context, ids []int64, userID int64, updatedAt string) error
	PublishMessages(ctx context.Context, ids []int64, userID int64, updatedAt string) error
	DeleteMessage(ctx context.Context, id, userID int64) error
}

type FilesRepository interface {
	SaveFile(ctx context.Context, id, userID int64, name, description, mime string, private bool, size int64, createdAt, updatedAt string) (err error)
	DeleteFiles(ctx context.Context, id []int64, userID int64) (err error)
	PublishFiles(ctx context.Context, id []int64, userID int64, updatedAt string) (err error)
	PrivateFiles(ctx context.Context, id []int64, userID int64, updatedAt string) (err error)
}

type TranslationsRepository interface {
	SaveTranslation(ctx context.Context, userID, messageID int64, lang, title, text string, createdAt, updatedAt string) error
	DeleteTranslation(ctx context.Context, messageID int64, lang string) error
	UpdateTranslation(ctx context.Context, messageID int64, lang string, title, text *string, updatedAt string) error
}

type Handler struct {
	search.UnimplementedSearchServer

	messagesRepo     MessagesRepository
	filesRepo        FilesRepository
	translationsRepo TranslationsRepository
}

func New(messagesRepo MessagesRepository, filesRepo FilesRepository, translationsRepo TranslationsRepository) *Handler {
	return &Handler{
		messagesRepo:     messagesRepo,
		filesRepo:        filesRepo,
		translationsRepo: translationsRepo,
	}
}

func (h *Handler) SaveMessage(ctx context.Context, req *search.SaveMessageRequest) (*search.WriteResponse, error) {
	if err := h.messagesRepo.SaveMessage(ctx, req.Id, req.UserId, req.ParentId, req.Name, req.Title, req.Text, req.Private, req.ChildrenPrivate, req.CreatedAt, req.UpdatedAt); err != nil {
		return nil, err
	}

	return &search.WriteResponse{}, nil
}

func (h *Handler) ChangeMessageParent(ctx context.Context, req *search.ChangeMessageParentRequest) (*search.WriteResponse, error) {
	if err := h.messagesRepo.ChangeMessageParent(ctx, req.Id, req.UserId, req.ParentId, req.UpdatedAt); err != nil {
		return nil, err
	}

	return &search.WriteResponse{}, nil
}

func (h *Handler) UpdateMessage(ctx context.Context, req *search.UpdateMessageRequest) (*search.WriteResponse, error) {
	if err := h.messagesRepo.UpdateMessage(ctx, req.Id, req.UserId, req.Name, req.Title, req.Text, req.UpdatedAt); err != nil {
		return nil, err
	}

	return &search.WriteResponse{}, nil
}

func (h *Handler) DeleteMessage(ctx context.Context, req *search.DeleteMessageRequest) (*search.WriteResponse, error) {
	if err := h.messagesRepo.DeleteMessage(ctx, req.Id, req.UserId); err != nil {
		return nil, err
	}

	return &search.WriteResponse{}, nil
}

func (h *Handler) PublishMessages(ctx context.Context, req *search.PublishMessagesRequest) (*search.WriteResponse, error) {
	if err := h.messagesRepo.PublishMessages(ctx, req.Ids, req.UserId, req.UpdatedAt); err != nil {
		return nil, err
	}

	return &search.WriteResponse{}, nil
}

func (h *Handler) PrivateMessages(ctx context.Context, req *search.PrivateMessagesRequest) (*search.WriteResponse, error) {
	if err := h.messagesRepo.PrivateMessages(ctx, req.Ids, req.UserId, req.UpdatedAt); err != nil {
		return nil, err
	}

	return &search.WriteResponse{}, nil
}

func (h *Handler) SaveFile(ctx context.Context, req *search.SaveFileRequest) (*search.WriteResponse, error) {
	if err := h.filesRepo.SaveFile(ctx, req.Id, req.UserId, req.Name, req.Description, req.Mime, req.Private, req.Size, req.CreatedAt, req.UpdatedAt); err != nil {
		return nil, err
	}

	return &search.WriteResponse{}, nil
}

func (h *Handler) DeleteFiles(ctx context.Context, req *search.DeleteFilesRequest) (*search.WriteResponse, error) {
	if err := h.filesRepo.DeleteFiles(ctx, req.Ids, req.UserId); err != nil {
		return nil, err
	}

	return &search.WriteResponse{}, nil
}

func (h *Handler) PublishFiles(ctx context.Context, req *search.PublishFilesRequest) (*search.WriteResponse, error) {
	if err := h.filesRepo.PublishFiles(ctx, req.Ids, req.UserId, req.UpdatedAt); err != nil {
		return nil, err
	}

	return &search.WriteResponse{}, nil
}

func (h *Handler) PrivateFiles(ctx context.Context, req *search.PrivateFilesRequest) (*search.WriteResponse, error) {
	if err := h.filesRepo.PrivateFiles(ctx, req.Ids, req.UserId, req.UpdatedAt); err != nil {
		return nil, err
	}

	return &search.WriteResponse{}, nil
}

func (h *Handler) SaveTranslation(ctx context.Context, req *search.SaveTranslationRequest) (*search.WriteResponse, error) {
	if err := h.translationsRepo.SaveTranslation(ctx, req.UserId, req.MessageId, req.Lang, req.Title, req.Text, req.CreatedAt, req.UpdatedAt); err != nil {
		return nil, err
	}

	return &search.WriteResponse{}, nil
}

func (h *Handler) DeleteTranslation(ctx context.Context, req *search.DeleteTranslationRequest) (*search.WriteResponse, error) {
	if err := h.translationsRepo.DeleteTranslation(ctx, req.MessageId, req.Lang); err != nil {
		return nil, err
	}

	return &search.WriteResponse{}, nil
}

func (h *Handler) UpdateTranslation(ctx context.Context, req *search.UpdateTranslationRequest) (*search.WriteResponse, error) {
	if err := h.translationsRepo.UpdateTranslation(ctx, req.MessageId, req.Lang, req.Title, req.Text, req.UpdatedAt); err != nil {
		return nil, err
	}

	return &search.WriteResponse{}, nil
}

func (h *Handler) SearchMessages(ctx context.Context, req *search.SearchMessagesRequest) (*search.SearchMessagesResponse, error) {
	parentID := req.GetParentId()
	name := req.GetName()

	var list []*search.SearchMessage
	var err error

	if parentID != 0 || name != "" {
		list, err = h.messagesRepo.SearchSubtree(ctx, req.UserId, req.Substr, parentID, name, req.Public)
	} else {
		list, err = h.messagesRepo.SearchUserMessages(ctx, req.UserId, req.Substr, req.Public)
	}

	if err != nil {
		return nil, err
	}

	return &search.SearchMessagesResponse{
		List:  list,
		Count: int32(len(list)),
	}, nil
}

func (h *Handler) SearchFiles(ctx context.Context, req *search.SearchFilesRequest) (resp *search.SearchFilesResponse, err error) {
	// not implemented
	return
}
