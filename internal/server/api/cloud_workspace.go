package api

import (
	"context"
	"net/http"
	"strings"
	"sync"

	"kode-stream/internal/cloudstate"
	"kode-stream/internal/common/models"
	"kode-stream/internal/system"
)

type cloudWorkspaceStore struct {
	mu          sync.RWMutex
	workspaces  map[string]map[string]models.WorkspaceConfig
	persistence cloudstate.Repository
}

func newCloudWorkspaceStore(persistence ...cloudstate.Repository) *cloudWorkspaceStore {
	var repository cloudstate.Repository
	if len(persistence) > 0 {
		repository = persistence[0]
	}
	return &cloudWorkspaceStore{workspaces: map[string]map[string]models.WorkspaceConfig{}, persistence: repository}
}

func (s *cloudWorkspaceStore) List(ctx context.Context, userID string) ([]models.WorkspaceConfig, error) {
	if s.persistence != nil {
		return s.persistence.ListWorkspaces(ctx, userID)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	owned := s.workspaces[userID]
	if len(owned) == 0 {
		return []models.WorkspaceConfig{}, nil
	}
	result := make([]models.WorkspaceConfig, 0, len(owned))
	for _, workspace := range owned {
		result = append(result, workspace)
	}
	return result, nil
}

func (s *cloudWorkspaceStore) Get(ctx context.Context, userID, workspaceID string) (models.WorkspaceConfig, bool, error) {
	if s.persistence != nil {
		return s.persistence.GetWorkspace(ctx, userID, workspaceID)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	workspace, ok := s.workspaces[userID][workspaceID]
	return workspace, ok, nil
}

func (s *cloudWorkspaceStore) Upsert(ctx context.Context, workspace models.WorkspaceConfig) (models.WorkspaceConfig, error) {
	workspace = normalizeCloudWorkspaceAccess(workspace)
	if s.persistence != nil {
		return s.persistence.UpsertWorkspace(ctx, workspace.OwnerUserID, workspace)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.workspaces[workspace.OwnerUserID] == nil {
		s.workspaces[workspace.OwnerUserID] = map[string]models.WorkspaceConfig{}
	}
	s.workspaces[workspace.OwnerUserID][workspace.ID] = workspace
	return workspace, nil
}

func normalizeCloudWorkspaceAccess(workspace models.WorkspaceConfig) models.WorkspaceConfig {
	if workspace.AccessMode == models.WorkspaceAccessModeRemoteSnapshot {
		workspace.Location = models.WorkspaceLocationCloudRemoteSnapshot
		workspace.Path = ""
		workspace.LocalRootLabel = ""
		workspace.RemoteURL = ""
	}
	return workspace
}

func (a *workspaceController) rejectCloudBrowserWorkspaceRegistration(w http.ResponseWriter, input models.WorkspaceInput) bool {
	if a.runtimeConfig.Mode != models.RuntimeModeCloud {
		return false
	}
	if strings.TrimSpace(input.Path) != "" {
		writeError(w, http.StatusBadRequest, "Cloud workspaces are declared in "+system.EnvWorkspacesFile)
		return true
	}
	if input.RegistrationMode == models.WorkspaceRegistrationModeRemoteClone || strings.TrimSpace(input.RemoteURL) != "" {
		writeError(w, http.StatusBadRequest, "Cloud does not clone repositories")
		return true
	}
	writeError(w, http.StatusBadRequest, "Cloud workspaces are declared in "+system.EnvWorkspacesFile)
	return true
}
