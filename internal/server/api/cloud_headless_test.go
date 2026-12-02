package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kode-stream/internal/common/models"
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
