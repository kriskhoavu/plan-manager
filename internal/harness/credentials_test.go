package harness

import (
	"context"
	"strings"
	"testing"
	"time"

	"kode-stream/internal/harness/domain"
	"kode-stream/internal/harness/ports"
)

func envOf(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func TestAHeadlessEngineNeedsExactlyOneCredential(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		problem string
	}{
		{"none", map[string]string{}, "Engine claudecode has no credential. Set one of CLAUDE_CODE_OAUTH_TOKEN"},
		{"one", map[string]string{"CLAUDE_CODE_OAUTH_TOKEN": "sk-oauth-secret"}, ""},
		{"two", map[string]string{"CLAUDE_CODE_OAUTH_TOKEN": "sk-oauth-secret", "ANTHROPIC_API_KEY": "sk-api-secret"}, "Engine claudecode has 2 credentials: CLAUDE_CODE_OAUTH_TOKEN, ANTHROPIC_API_KEY. Keep one."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := newPipeline(t, happyScript)
			fixture.service.config = Config{Headless: true, Getenv: envOf(tc.env)}
			status, err := fixture.service.Status(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			engine := status.Engines[0]
			if !strings.HasPrefix(engine.Problem, tc.problem) || (tc.problem == "") != (engine.Problem == "") {
				t.Fatalf("problem = %q, want %q", engine.Problem, tc.problem)
			}
			if strings.Contains(engine.Problem, "secret") {
				t.Fatalf("the problem shows a value: %q", engine.Problem)
			}
			if blocked := fixture.service.blockedEngines(); (len(blocked) == 0) != (tc.problem == "") {
				t.Fatalf("blocked = %v", blocked)
			}
		})
	}
	local := newPipeline(t, happyScript)
	local.service.config.Getenv = envOf(map[string]string{})
	if problem := local.service.engineProblem("claudecode"); problem != "" {
		t.Fatalf("local mode problem = %q", problem)
	}
}

func TestTheCostBasisFollowsTheCredential(t *testing.T) {
	service := New(Dependencies{Config: Config{Headless: true}})
	for env, want := range map[string]domain.CostBasis{
		"CLAUDE_CODE_OAUTH_TOKEN": domain.CostEstimated,
		"ANTHROPIC_AUTH_TOKEN":    domain.CostBilled,
		"ANTHROPIC_API_KEY":       domain.CostBilled,
		"CLAUDE_CODE_USE_BEDROCK": domain.CostBilled,
		"":                        domain.CostEstimated,
	} {
		service.config.Getenv = envOf(map[string]string{env: "x"})
		if got := service.costBasis("claudecode"); got != want {
			t.Fatalf("%s: basis = %s, want %s", env, got, want)
		}
	}
}

func authFailureScript(role domain.Role, call int, invocation ports.Invocation) (map[string]any, ports.Result) {
	return nil, ports.Result{IsError: true, StopReason: "success", ExitCode: 1, FinalText: "Invalid API key · Please run /login"}
}

func TestAnAuthFailureStopsTheEngineUntilRestart(t *testing.T) {
	ctx := context.Background()
	fixture := newPipeline(t, authFailureScript)
	notifier := &fakeNotifier{}
	fixture.service.notifier = notifier
	fixture.service.config = Config{Headless: true, Getenv: envOf(map[string]string{"CLAUDE_CODE_OAUTH_TOKEN": "t"})}
	if err := fixture.service.dispatchCycle(ctx); err != nil {
		t.Fatal(err)
	}
	if err := fixture.service.roleCycle(ctx, domain.RoleKeyPlanner); err != nil {
		t.Fatal(err)
	}
	failed := waitAgentRun(t, fixture, domain.AgentFailed)
	if failed.CostBasis != domain.CostEstimated {
		t.Fatalf("cost basis = %q", failed.CostBasis)
	}
	events, _ := fixture.repository.EventsAfter(ctx, 0, 1000)
	unavailable := 0
	for _, event := range events {
		if event.Kind == domain.EventEngineUnavailable {
			unavailable++
		}
	}
	if unavailable != 1 {
		t.Fatalf("engine.unavailable events = %d", unavailable)
	}
	due, _ := fixture.repository.DueNotifications(ctx, time.Now().Add(time.Hour), 100)
	if len(due) == 0 {
		t.Fatal("engine.unavailable reached no outbox")
	}
	status, _ := fixture.service.Status(ctx)
	if !strings.Contains(status.Engines[0].Problem, "failed authentication") {
		t.Fatalf("problem = %q", status.Engines[0].Problem)
	}

	queued := domain.AgentRun{ID: "agt-next", RunID: failed.RunID, StageID: failed.StageID, Role: domain.RolePlanner, Engine: "claudecode", State: domain.AgentQueued, QueuedAt: time.Now().UTC()}
	if err := fixture.repository.InsertAgentRun(ctx, queued); err != nil {
		t.Fatal(err)
	}
	calls := fixture.engine.calls[domain.RolePlanner]
	if err := fixture.service.roleCycle(ctx, domain.RoleKeyPlanner); err != nil {
		t.Fatal(err)
	}
	if again, _ := fixture.repository.GetAgentRun(ctx, queued.ID); again.State != domain.AgentQueued || fixture.engine.calls[domain.RolePlanner] != calls {
		t.Fatalf("the harness started a run on an unavailable engine: %s", again.State)
	}
}

func TestTheDailyBudgetStopsNewAgentRuns(t *testing.T) {
	ctx := context.Background()
	fixture := newPipeline(t, happyScript)
	fixture.service.config.DailyBudgetUSD = 5
	now := time.Now().UTC()
	spent := func(id string, cost float64, basis domain.CostBasis) {
		run := domain.AgentRun{ID: id, RunID: "run-old", StageID: "stg-old", Role: domain.RolePlanner, Engine: "claudecode", State: domain.AgentSucceeded, CostUSD: cost, CostBasis: basis, QueuedAt: now, FinishedAt: &now}
		if err := fixture.repository.InsertAgentRun(ctx, run); err != nil {
			t.Fatal(err)
		}
	}
	spent("agt-estimated", 50, domain.CostEstimated)
	status, err := fixture.service.Status(ctx)
	if err != nil || status.Budget == nil || status.Budget.Reached || status.Budget.BilledTodayUSD != 0 {
		t.Fatalf("budget = %#v err=%v", status.Budget, err)
	}
	spent("agt-billed", 5, domain.CostBilled)
	status, _ = fixture.service.Status(ctx)
	if !status.Budget.Reached || status.Budget.BilledTodayUSD != 5 {
		t.Fatalf("budget = %#v", status.Budget)
	}
	if err := fixture.service.dispatchCycle(ctx); err != nil {
		t.Fatal(err)
	}
	if err := fixture.service.roleCycle(ctx, domain.RoleKeyPlanner); err != nil {
		t.Fatal(err)
	}
	running, _ := fixture.repository.ListAgentRuns(ctx, domain.AgentRunFilter{States: []domain.AgentRunState{domain.AgentRunning}})
	queued, _ := fixture.repository.ListAgentRuns(ctx, domain.AgentRunFilter{States: []domain.AgentRunState{domain.AgentQueued}})
	if len(running) != 0 || len(queued) != 1 {
		t.Fatalf("running = %d queued = %d after the budget was reached", len(running), len(queued))
	}
}

func TestDailyBudgetReadsAPositiveNumber(t *testing.T) {
	if budget, err := DailyBudget(envOf(map[string]string{})); budget != 0 || err != nil {
		t.Fatalf("unset = %v %v", budget, err)
	}
	if budget, err := DailyBudget(envOf(map[string]string{EnvDailyBudget: "12.5"})); budget != 12.5 || err != nil {
		t.Fatalf("12.5 = %v %v", budget, err)
	}
	for _, bad := range []string{"-1", "0", "ten"} {
		if _, err := DailyBudget(envOf(map[string]string{EnvDailyBudget: bad})); err == nil {
			t.Fatalf("%q was accepted", bad)
		}
	}
}

func waitAgentRun(t *testing.T, fixture *pipelineFixture, state domain.AgentRunState) domain.AgentRun {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		runs, _ := fixture.repository.ListAgentRuns(context.Background(), domain.AgentRunFilter{States: []domain.AgentRunState{state}})
		fixture.service.mu.Lock()
		busy := fixture.service.busy[domain.RoleKeyPlanner]
		fixture.service.mu.Unlock()
		if len(runs) > 0 && busy == 0 {
			return runs[0]
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no agent run reached %s", state)
	return domain.AgentRun{}
}
