package adapters

import (
	"context"
	"sync"
)

type SpreadsheetsAPIClientStub struct {
	lock sync.Mutex
	Rows map[string][][]string
}

func (s *SpreadsheetsAPIClientStub) AppendRow(_ context.Context, spreadSheetName string, row []string) error {
	s.lock.Lock()
	defer s.lock.Unlock()
	if s.Rows == nil {
		s.Rows = make(map[string][][]string)
	}

	s.Rows[spreadSheetName] = append(s.Rows[spreadSheetName], row)
	return nil
}
