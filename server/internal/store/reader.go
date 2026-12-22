package store

import (
	"io"
	"sync"
)

type Reader struct {
	io.ReadCloser
	mu sync.Mutex
}

func NewReader(reader io.ReadCloser) *Reader {
	return &Reader{
		ReadCloser: reader,
	}
}

func (s *Reader) ReadSize() (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var buf [lenWidth]byte
	if _, err := io.ReadFull(s.ReadCloser, buf[:]); err != nil {
		return 0, err
	}
	return enc.Uint64(buf[:]), nil
}

func (s *Reader) Read(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ReadCloser.Read(p)
}

func (s *Reader) Close() (err error) {
	return s.ReadCloser.Close()
}
