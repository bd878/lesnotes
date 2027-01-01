package grpc

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/bd878/gallery/server/api/files"
	"github.com/bd878/gallery/server/files/internal/controller/application"
	"github.com/bd878/gallery/server/files/internal/domain"
)

type FilesController interface {
	ReadBatchFiles(ctx context.Context, userID int64, ids []int64) (dict map[int64]*files.File, err error)
	ReadFileMeta(ctx context.Context, id, userID int64, name string) (file *files.File, err error)
	ReadFileStream(ctx context.Context, id, userID int64, name string, writer application.FileWriter) (err error)
	WriteFileStream(ctx context.Context, userID, id int64, private bool, name, description, mime string, reader io.Reader) (size int64, err error)
	ListFiles(ctx context.Context, userID int64, limit, offset int32, ascending, private bool) (list []*files.File, isLastPage bool, err error)
	PublishFiles(ctx context.Context, userID int64, ids []int64) (err error)
	PrivateFiles(ctx context.Context, userID int64, ids []int64) (err error)
	DeleteFiles(ctx context.Context, userID int64, ids []int64) (err error)
	ReadMessageFiles(ctx context.Context, id int64, userIDs []int64) (list []*files.File, err error)
}

type Handler struct {
	files.UnimplementedFilesServer
	controller FilesController
}

func NewFilesHandler(controller FilesController) *Handler {
	return &Handler{controller: controller}
}

func fileError(err error) error {
	if errors.Is(err, domain.ErrFileNotFound) {
		return status.Error(codes.NotFound, "file not found")
	}

	return err
}

func (h *Handler) ReadBatchFiles(ctx context.Context, req *files.ReadBatchFilesRequest) (*files.ReadBatchFilesResponse, error) {
	list, err := h.controller.ReadBatchFiles(ctx, req.UserId, req.Ids)
	if err != nil {
		return nil, err
	}

	return &files.ReadBatchFilesResponse{Files: list}, nil
}

func (h *Handler) ReadFile(ctx context.Context, req *files.ReadFileRequest) (*files.File, error) {
	userID := req.UserId
	if req.Public {
		userID = 0
	}

	file, err := h.controller.ReadFileMeta(ctx, req.Id, userID, req.Name)
	return file, fileError(err)
}

type streamWriter struct {
	files.Files_ReadFileStreamServer
}

func (w *streamWriter) WriteMetadata(file *files.File) error {
	return w.Send(&files.FileData{Data: &files.FileData_File{File: file}})
}

func (w *streamWriter) Write(p []byte) (n int, err error) {
	err = w.Send(&files.FileData{
		Data: &files.FileData_Chunk{
			Chunk: p,
		},
	})

	return len(p), err
}

func (h *Handler) ReadFileStream(req *files.ReadFileStreamRequest, stream files.Files_ReadFileStreamServer) error {
	ctx := stream.Context()
	userID := req.UserId
	if req.Public {
		userID = 0
	}

	err := h.controller.ReadFileStream(ctx, req.Id, userID, req.Name, &streamWriter{stream})
	return fileError(err)
}

type streamReader struct {
	files.Files_SaveFileStreamServer
	mu  sync.Mutex
	buf bytes.Buffer
}

var _ io.Reader = (*streamReader)(nil)

func (r *streamReader) Read(p []byte) (n int, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.buf.Len() > 0 {
		return r.buf.Read(p)
	}

	fileData, err := r.Recv()
	if err != nil {
		return 0, err
	}

	chunk, ok := fileData.Data.(*files.FileData_Chunk)
	if !ok {
		return 0, errors.New("file data chunk expected, wrong format")
	}

	if len(chunk.Chunk) == 0 {
		return 0, errors.New("empty file chunk")
	}

	_, err = r.buf.Write(chunk.Chunk)
	if err != nil {
		return 0, err
	}

	return r.buf.Read(p)
}

func (h *Handler) SaveFileStream(stream files.Files_SaveFileStreamServer) (err error) {
	meta, err := stream.Recv()
	if err != nil {
		return err
	}

	file, ok := meta.Data.(*files.FileData_File)
	if !ok || file.File == nil {
		return errors.New("wrong format: file meta expected")
	}

	ctx := stream.Context()
	_, err = h.controller.WriteFileStream(ctx, file.File.UserId, file.File.Id, file.File.Private,
		file.File.Name, file.File.Description, file.File.Mime, &streamReader{Files_SaveFileStreamServer: stream})
	if err != nil {
		return err
	}

	return stream.SendAndClose(&files.SaveFileStreamResponse{})
}

func (h *Handler) ListFiles(ctx context.Context, req *files.ListFilesRequest) (*files.ListFilesResponse, error) {
	list, isLastPage, err := h.controller.ListFiles(ctx, req.UserId, req.Limit, req.Offset, req.Asc, req.Private)
	if err != nil {
		return nil, err
	}

	return &files.ListFilesResponse{Files: list, IsLastPage: isLastPage}, nil
}

func (h *Handler) PublishFiles(ctx context.Context, req *files.PublishFilesRequest) (*files.PublishFilesResponse, error) {
	err := h.controller.PublishFiles(ctx, req.UserId, req.Ids)
	if err != nil {
		return nil, fileError(err)
	}

	return &files.PublishFilesResponse{}, nil
}

func (h *Handler) PrivateFiles(ctx context.Context, req *files.PrivateFilesRequest) (*files.PrivateFilesResponse, error) {
	err := h.controller.PrivateFiles(ctx, req.UserId, req.Ids)
	if err != nil {
		return nil, fileError(err)
	}

	return &files.PrivateFilesResponse{}, nil
}

func (h *Handler) DeleteFiles(ctx context.Context, req *files.DeleteFilesRequest) (*files.DeleteFilesResponse, error) {
	err := h.controller.DeleteFiles(ctx, req.UserId, req.Ids)
	if err != nil {
		return nil, fileError(err)
	}

	return &files.DeleteFilesResponse{}, nil
}

func (h *Handler) ReadMessageFiles(ctx context.Context, req *files.ReadMessageFilesRequest) (*files.ReadMessageFilesResponse, error) {
	list, err := h.controller.ReadMessageFiles(ctx, req.Id, req.UserIds)
	if err != nil {
		return nil, err
	}

	return &files.ReadMessageFilesResponse{Files: list}, nil
}
