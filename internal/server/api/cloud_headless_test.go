package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"kode-stream/internal/common/models"
	"kode-stream/internal/harness"
	"kode-stream/internal/storage"
	"kode-stream/internal/system"
)

func testHeadlessRuntimeConfig() system.RuntimeConfig {
	config := testCloudRuntimeConfig()
	config.Profile = models.CloudProfileHeadless
	return config
}

var headlessDeniedCapabilities = []models.Capability{
	models.CapabilityTerminal,
	models.CapabilityAI,
	models.CapabilityGit,
	models.CapabilityWrite,
	models.CapabilityRuntime,
	models.CapabilityVerification,
	models.CapabilityWorkspaceRegistration,
}

func cloudRequest(method, path string, role models.CloudRole) *http.Request {
	request := httptest.NewRequest(method, path, strings.NewReader(`{}`))
	request.RemoteAddr = "192.0.2.10:1234"
	request.Header.Set("X-Kode-Stream-Subject", string(role))
	request.Header.Set("X-Kode-Stream-Role", string(role))
	if isMutatingMethod(method) {
		request.Header.Set(csrfHeader, stableCloudUserID(string(role)+":csrf"))
	}
	return request
}

func TestHeadlessProfileGrantsOnlyReadHarnessAndSystem(t *testing.T) {
	cases := map[models.CloudRole][]models.Capability{
		models.CloudRoleViewer: {models.CapabilityRead},
		models.CloudRoleEditor: {models.CapabilityRead, models.CapabilityHarness},
		models.CloudRoleAdmin:  {models.CapabilityRead, models.CapabilityHarness, models.CapabilitySystem},
	}
	for role, granted := range cases {
		capabilities := roleCapabilities(models.CloudProfileHeadless, role)
		want := map[models.Capability]bool{}
		for _, capability := range granted {
			want[capability] = true
		}
		for _, capability := range append(headlessDeniedCapabilities, models.CapabilityRead, models.CapabilityHarness, models.CapabilitySystem) {
			if capabilities[capability] != want[capability] {
				t.Errorf("role %s capability %s = %v, want %v", role, capability, capabilities[capability], want[capability])
			}
		}
	}
}

func TestHeadlessProfileRefusesEveryDeniedRouteForAnAdmin(t *testing.T) {
	headlessAPI, _, _, _ := reliabilityTestAPI(t)
	headless := withTestRuntime(headlessAPI, testHeadlessRuntimeConfig()).Routes()
	defaultAPI, _, _, _ := reliabilityTestAPI(t)
	cloud := withTestRuntime(defaultAPI, testCloudRuntimeConfig()).Routes()
	denied := map[models.Capability]bool{}
	for _, capability := range headlessDeniedCapabilities {
		denied[capability] = true
	}
	checked := map[models.Capability]int{}
	for _, route := range routeManifest(headlessAPI) {
		if route.access != protectedRoute {
			continue
		}
		policy, _ := policyForRoute(route)
		if !denied[policy.capability] {
			continue
		}
		checked[policy.capability]++
		path := "/api" + strings.ReplaceAll(strings.ReplaceAll(route.path, ":id", "w1"), ":", "x")
		response := httptest.NewRecorder()
		headless.ServeHTTP(response, cloudRequest(route.method, path, models.CloudRoleAdmin))
		if response.Code != http.StatusForbidden {
			t.Errorf("headless admin %s %s status = %d, want 403", route.method, route.path, response.Code)
		}
		if policy.capability == models.CapabilityGit || isMutatingMethod(route.method) {
			response = httptest.NewRecorder()
			cloud.ServeHTTP(response, cloudRequest(route.method, path, models.CloudRoleAdmin))
			if response.Code == http.StatusForbidden || response.Code == http.StatusUnauthorized {
				t.Errorf("default Cloud admin %s %s status = %d, want the route reached", route.method, route.path, response.Code)
			}
		}
	}
	for _, capability := range []models.Capability{models.CapabilityAI, models.CapabilityGit, models.CapabilityWrite, models.CapabilityVerification} {
		if checked[capability] == 0 {
			t.Errorf("no route checked for capability %s", capability)
		}
	}
}

func TestHeadlessStateReportsProfileAndCapabilities(t *testing.T) {
	apiHandler, _, _, _ := reliabilityTestAPI(t)
	handler := withTestRuntime(apiHandler, testHeadlessRuntimeConfig()).Routes()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, cloudRequest(http.MethodGet, "/api/state", models.CloudRoleEditor))
	if response.Code != http.StatusOK {
		t.Fatalf("state status = %d body = %s", response.Code, response.Body.String())
	}
	var payload struct {
		Profile      models.CloudProfile        `json:"profile"`
		Capabilities map[models.Capability]bool `json:"capabilities"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Profile != models.CloudProfileHeadless || !payload.Capabilities[models.CapabilityHarness] || payload.Capabilities[models.CapabilityTerminal] || payload.Capabilities[models.CapabilityWrite] {
		t.Fatalf("payload = %#v", payload)
	}
}

func TestHeadlessServerTakesHarnessChangesButNoReviewSession(t *testing.T) {
	repository, closeStore, err := storage.OpenSQLiteHarness(filepath.Join(t.TempDir(), "harness.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = closeStore() })
	service := harness.New(harness.Dependencies{Repository: repository, Workspaces: harnessTestWorkspaces{"ws": {ID: "ws"}}, Config: harness.Config{Headless: true}})
	headless := New(Dependencies{Harness: service, RuntimeConfig: testHeadlessRuntimeConfig()}).Routes()

	created := httptest.NewRecorder()
	headless.ServeHTTP(created, cloudRequestWithBody(http.MethodPost, "/api/harness/tasks", models.CloudRoleEditor, `{"workspaceId":"ws","key":"PM-9","startNow":false}`))
	if created.Code != http.StatusCreated {
		t.Fatalf("headless create = %d body = %s", created.Code, created.Body.String())
	}
	session := httptest.NewRecorder()
	headless.ServeHTTP(session, cloudRequestWithBody(http.MethodPost, "/api/harness/runs/run-1/review-session", models.CloudRoleAdmin, `{"provider":"claude","columns":80,"rows":24}`))
	if session.Code != http.StatusForbidden {
		t.Fatalf("headless review session = %d body = %s", session.Code, session.Body.String())
	}

	cloud := New(Dependencies{Harness: service, RuntimeConfig: testCloudRuntimeConfig()}).Routes()
	refused := httptest.NewRecorder()
	cloud.ServeHTTP(refused, cloudRequestWithBody(http.MethodPost, "/api/harness/tasks", models.CloudRoleEditor, `{"workspaceId":"ws","key":"PM-10"}`))
	if refused.Code != http.StatusServiceUnavailable {
		t.Fatalf("default Cloud create = %d body = %s", refused.Code, refused.Body.String())
	}
}

func cloudRequestWithBody(method, path string, role models.CloudRole, body string) *http.Request {
	request := cloudRequest(method, path, role)
	request.Body = io.NopCloser(strings.NewReader(body))
	request.ContentLength = int64(len(body))
	request.Header.Set("Content-Type", "application/json")
	return request
}
