package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"kode-stream/internal/common/models"
)

func TestCloudCommandRejectsViewerWriteCapability(t *testing.T) {
	apiHandler, workspaceID := cloudCommandTestAPI(t, true)
	handler := apiHandler.Routes()

	response := postAsCloudEditor(handler, "/api/workspaces/"+workspaceID+"/commands", `{"type":"file"}`, "viewer")

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d body = %s", response.Code, response.Body.String())
	}
}

func TestCloudDeniesHostedExecutionRoutes(t *testing.T) {
	apiHandler, workspaceID := cloudCommandTestAPI(t, true)
	handler := apiHandler.Routes()

	response := postAsCloudEditor(handler, "/api/workspaces/"+workspaceID+"/git/pull", `{}`, "admin")

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d body = %s", response.Code, response.Body.String())
	}
}

func cloudCommandTestAPI(t *testing.T, connected bool) (*API, string) {
	t.Helper()
	apiHandler, _, _, _ := reliabilityTestAPI(t)
	apiHandler = withTestRuntime(apiHandler, testCloudRuntimeConfig())
	userID := stableCloudUserID("editor")
	workspace := models.WorkspaceConfig{ID: "ws-command", Name: "Command", OwnerUserID: userID, AgentID: "agent-1", Location: models.WorkspaceLocationCloudAgent, Sources: models.SourceList()}
	if _, err := apiHandler.cloud.workspaces.Upsert(context.Background(), workspace); err != nil {
		t.Fatal(err)
	}
	status := "offline"
	if connected {
		status = "connected"
	}
	if _, err := apiHandler.cloud.agents.Upsert(context.Background(), models.CloudAgent{ID: "agent-1", UserID: userID, Name: "MacBook", Status: status, LastSeenAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	return apiHandler, workspace.ID
}

func postAsCloudEditor(handler http.Handler, path, body, role string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.Header.Set("X-Kode-Stream-Subject", "editor")
	request.Header.Set("X-Kode-Stream-Role", role)
	request.Header.Set(csrfHeader, stableCloudUserID("editor:csrf"))
	handler.ServeHTTP(response, request)
	return response
}
