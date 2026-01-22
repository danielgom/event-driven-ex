package adapters

import (
	"context"
	"fmt"
	"sync"
)

type FileAPIClientStub struct {
	lock  sync.Mutex
	Files map[string]string
}

func (f *FileAPIClientStub) UploadFile(_ context.Context, fileID string, fileContent string) error {
	f.lock.Lock()
	defer f.lock.Unlock()
	if f.Files == nil {
		f.Files = make(map[string]string)
	}

	f.Files[fileID] = fileContent
	return nil
}

func (f *FileAPIClientStub) DownloadFile(_ context.Context, fileID string) (string, error) {
	f.lock.Lock()
	defer f.lock.Unlock()

	if f.Files == nil {
		f.Files = make(map[string]string)
	}

	fileContent, ok := f.Files[fileID]
	if !ok {
		return "", fmt.Errorf("file %s not found", fileID)
	}

	return fileContent, nil
}
