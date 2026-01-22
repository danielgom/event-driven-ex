package adapters

import (
	"context"
	"fmt"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"net/http"
)

type FilesAPIClient struct {
	clients *clients.Clients
}

func NewFilesApiClient(clients *clients.Clients) *FilesAPIClient {
	if clients == nil {
		panic("NewFilesApiClient: clients is nil")
	}

	return &FilesAPIClient{clients: clients}
}

func (f *FilesAPIClient) UploadFile(ctx context.Context, fileID string, fileContent string) error {
	response, err := f.clients.Files.PutFilesFileIdContentWithTextBodyWithResponse(ctx, fileID, fileContent)
	if err != nil {
		return fmt.Errorf("failed to upload file: %w", err)
	}

	if response.StatusCode() == http.StatusConflict {
		log.FromContext(ctx).With("ID", fileID).Info("File already exists")
		return nil
	}

	if response.StatusCode() != http.StatusCreated {
		return fmt.Errorf("unexpected status code for PUT files-api/files/%s/content: %d", fileID, response.StatusCode())
	}

	return nil
}

func (f *FilesAPIClient) DownloadFile(ctx context.Context, fileID string) (string, error) {
	response, err := f.clients.Files.GetFilesFileIdContentWithResponse(ctx, fileID)
	if err != nil {
		return "", fmt.Errorf("failed to get file: %w", err)
	}

	if response.StatusCode() == http.StatusNotFound {
		return "", nil
	}

	if response.StatusCode() != http.StatusOK {
		return "", fmt.Errorf("unexpected status code for GET files-api/files/%s/content: %d", fileID, response.StatusCode())
	}

	return string(response.Body), nil
}
