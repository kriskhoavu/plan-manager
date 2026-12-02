package api

import (
	"net/http"

	"kode-stream/internal/common/models"
	workspacecap "kode-stream/internal/workspace"
)

type cloudCommandInput struct {
	Type       string            `json:"type"`
	Capability models.Capability `json:"capability"`
	Payload    map[string]string `json:"payload"`
	Log        string            `json:"log"`
}

type workspaceAccessAdapter interface {
	Command(cloudSession, models.WorkspaceConfig, cloudCommandInput) (models.CommandResult, int, string)
}

type agentAccessAdapter struct {
	agents  *cloudAgentStore
	profile models.CloudProfile
}

func (a agentAccessAdapter) Command(session cloudSession, workspace models.WorkspaceConfig, input cloudCommandInput) (models.CommandResult, int, string) {
	capability := input.Capability
	if capability == "" {
		capability = capabilityForCommandType(input.Type)
	}
	connected := a.agents.HasConnected(session.User.ID, workspace.AgentID)
	if action, ok := commandAction(capability); ok {
		resolved := workspacecap.ResolveActionCapabilities(workspacecap.ActionCapabilityInput{
			Axes:               workspacecap.ProviderAxes(models.RuntimeModeCloud, models.AppStateDatastorePostgres, workspace),
			Authorization:      roleCapabilities(a.profile, session.User.Role),
			ContentAvailable:   connected,
			ExecutionAvailable: connected,
			Writable:           true,
		})[action]
		if resolved.State != models.ActionCapabilityAvailable {
			return models.CommandResult{}, actionCapabilityHTTPStatus(resolved.State), resolved.Message
		}
	} else if !connected {
		return models.CommandResult{}, http.StatusServiceUnavailable, "Cloud Agent is offline"
	}
	if !roleCapabilities(a.profile, session.User.Role)[capability] {
		return models.CommandResult{}, http.StatusForbidden, "role cannot run this command"
	}
	// No durable command queue exists yet, so refuse work that cannot be delivered exactly once.
	return models.CommandResult{}, http.StatusServiceUnavailable, "Cloud Agent command delivery is unavailable"
}

func commandAction(capability models.Capability) (models.WorkspaceAction, bool) {
	switch capability {
	case models.CapabilityRead:
		return models.WorkspaceActionRepositoryRead, true
	case models.CapabilityGit:
		return models.WorkspaceActionGitStatus, true
	case models.CapabilityTerminal:
		return models.WorkspaceActionTerminalLaunch, true
	case models.CapabilityVerification:
		return models.WorkspaceActionVerificationRun, true
	default:
		return "", false
	}
}

func actionCapabilityHTTPStatus(state models.ActionCapabilityState) int {
	switch state {
	case models.ActionCapabilityUnavailable:
		return http.StatusServiceUnavailable
	case models.ActionCapabilityForbidden:
		return http.StatusForbidden
	case models.ActionCapabilityConflicted:
		return http.StatusConflict
	default:
		return http.StatusUnprocessableEntity
	}
}

func (a *cloudController) workspaceAccessAdapter(workspace models.WorkspaceConfig) (workspaceAccessAdapter, int, string) {
	switch workspace.AccessMode {
	case "", models.WorkspaceAccessModeAgentBacked:
		return agentAccessAdapter{agents: a.agents, profile: a.runtimeConfig.Profile}, http.StatusOK, ""
	case models.WorkspaceAccessModeRemoteSnapshot:
		return remoteSnapshotAdapter{providers: a.providers}, http.StatusOK, ""
	case models.WorkspaceAccessModeHosted:
		return hostedAccessAdapter{profile: a.runtimeConfig.Profile}, http.StatusOK, ""
	default:
		return nil, http.StatusBadRequest, "unsupported workspace access mode"
	}
}

// A hosted workspace is a checkout the server owns. The harness works in it, and nobody sends it commands.
type hostedAccessAdapter struct {
	profile models.CloudProfile
}

func (a hostedAccessAdapter) Command(session cloudSession, _ models.WorkspaceConfig, input cloudCommandInput) (models.CommandResult, int, string) {
	capability := input.Capability
	if capability == "" {
		capability = capabilityForCommandType(input.Type)
	}
	if !roleCapabilities(a.profile, session.User.Role)[capability] {
		return models.CommandResult{}, http.StatusForbidden, "role cannot run this command"
	}
	return models.CommandResult{}, http.StatusConflict, "a hosted workspace takes no commands; the harness works in it"
}
