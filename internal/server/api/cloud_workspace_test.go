package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"kode-stream/internal/common/models"
)

func TestCloudWorkspaceRegistrationFromAgentStoresMetadata(t *testing.T) {
	apiHandler, _, _, auditStore := reliabilityTestAPI(t)
	apiHandler = withTestRuntime(apiHandler, testCloudRuntimeConfig())
	handler := apiHandler.Routes()
	token := apiHandler.cloud.signAgentToken(agentConnectToken{ID: "connect-1", WorkspacePublicationID: "publish-1", UserID: "user-1", AgentID: "agent-1", Name: "MacBook", ExpiresAt: time.Now().UTC().Add(time.Minute)})

	create := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/workspaces/from-agent", strings.NewReader(`{"name":"Platform","baselineBranch":"main","sources":["plans"],"remoteUrl":"git@example.com:repo.git","localRootLabel":"/Users/kdvu/src/repo","publishedSummary":true}`))
	request.Header.Set("Authorization", "Bearer "+token)
	handler.ServeHTTP(create, request)
	if create.Code != http.StatusCreated {
		t.Fatalf("create status = %d body = %s", create.Code, create.Body.String())
	}
	var workspace models.WorkspaceConfig
	if err := json.Unmarshal(create.Body.Bytes(), &workspace); err != nil {
		t.Fatal(err)
	}
	if workspace.Location != models.WorkspaceLocationCloudAgent || workspace.OwnerUserID != "user-1" || workspace.AgentID != "agent-1" || workspace.Path != "" || workspace.LocalRootLabel != ".../repo" {
		t.Fatalf("workspace = %#v", workspace)
	}
	if workspace.AccessMode != models.WorkspaceAccessModeAgentBacked {
		t.Fatalf("access mode = %q", workspace.AccessMode)
	}
	events, err := auditStore.Recent(1)
	if err != nil || len(events) != 1 || events[0].Operation != "cloud_workspace_register" || events[0].OwnerUserID != "user-1" || events[0].ActorUserID != "user-1" {
		t.Fatalf("registration audit=%#v err=%v", events, err)
	}
}

func TestCloudAgentWorkspacePublicationIsSingleUseAndRevisionProtected(t *testing.T) {
	apiHandler, _, _, _ := reliabilityTestAPI(t)
	apiHandler = withTestRuntime(apiHandler, testCloudRuntimeConfig())
	handler := apiHandler.Routes()
	publish := func(token agentConnectToken, revision int64) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/api/workspaces/from-agent", strings.NewReader(`{"name":"Platform","baselineBranch":"main","sources":["plans"],"revision":`+strconv.FormatInt(revision, 10)+`}`))
		request.Header.Set("Authorization", "Bearer "+apiHandler.cloud.signAgentToken(token))
		handler.ServeHTTP(response, request)
		return response
	}
	expires := time.Now().UTC().Add(time.Minute)
	first := agentConnectToken{ID: "connect-a", WorkspacePublicationID: "publication-a", UserID: "user", AgentID: "agent", Name: "Agent", ExpiresAt: expires}
	if response := publish(first, 0); response.Code != http.StatusCreated {
		t.Fatalf("first publication=%d %s", response.Code, response.Body.String())
	}
	if response := publish(first, 0); response.Code != http.StatusUnauthorized {
		t.Fatalf("replayed publication=%d %s", response.Code, response.Body.String())
	}
	stale := agentConnectToken{ID: "connect-b", WorkspacePublicationID: "publication-b", UserID: "user", AgentID: "agent", Name: "Agent", ExpiresAt: expires}
	if response := publish(stale, 0); response.Code != http.StatusConflict {
		t.Fatalf("stale publication=%d %s", response.Code, response.Body.String())
	}
}

func TestCloudWorkspaceStoreMigratesLegacyAgentWorkspaceAccessMode(t *testing.T) {
	store := newCloudWorkspaceStore()
	workspace, err := store.Upsert(context.Background(), models.WorkspaceConfig{ID: "legacy", OwnerUserID: "user", AgentID: "agent", Location: models.WorkspaceLocationCloudAgent})
	if err != nil {
		t.Fatal(err)
	}
	if workspace.AccessMode != models.WorkspaceAccessModeAgentBacked {
		t.Fatalf("access mode = %q", workspace.AccessMode)
	}
	if workspace.Location != models.WorkspaceLocationCloudAgent {
		t.Fatalf("location = %q", workspace.Location)
	}
}

func TestCloudRefusesWorkspaceRegistration(t *testing.T) {
	apiHandler, _, _, _ := reliabilityTestAPI(t)
	handler := withTestRuntime(apiHandler, testCloudRuntimeConfig()).Routes()

	for _, body := range []string{
		`{"name":"Direct","path":"/tmp/repo","baselineBranch":"main","sources":["plans"]}`,
		`{"name":"Clone","remoteUrl":"https://example.com/repo.git","registrationMode":"remote_clone","baselineBranch":"main","sources":["plans"]}`,
	} {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/api/workspaces", strings.NewReader(body))
		request.Header.Set("X-Kode-Stream-Subject", "admin")
		request.Header.Set("X-Kode-Stream-Role", "admin")
		request.Header.Set(csrfHeader, stableCloudUserID("admin:csrf"))
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusForbidden {
			t.Fatalf("status = %d body = %s", response.Code, response.Body.String())
		}
	}
}
