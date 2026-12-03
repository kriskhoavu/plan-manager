package cloudstate

import (
	"context"

	"kode-stream/internal/common/models"
	"kode-stream/internal/provider"
)

type Repository interface {
	ListWorkspaces(context.Context, string) ([]models.WorkspaceConfig, error)
	GetWorkspace(context.Context, string, string) (models.WorkspaceConfig, bool, error)
	UpsertWorkspace(context.Context, string, models.WorkspaceConfig) (models.WorkspaceConfig, error)
	GetProviderInstance(context.Context, string, string) (provider.Instance, bool, error)
	UpsertProviderInstance(context.Context, string, provider.Instance) error
	GetEncryptedConnection(context.Context, string, string) (string, bool, error)
	SaveEncryptedConnection(context.Context, string, string, string) error
	RevokeConnection(context.Context, string, string) error
}
