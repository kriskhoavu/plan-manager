import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ItemWorkspacePage } from './ItemWorkspacePage';
import { run, stage, status, task } from '../features/harness/testData';

vi.mock('./WorkstreamExplorer', () => ({
	WorkstreamExplorer: ({ rightPanel }: { rightPanel?: { content?: React.ReactNode } }) => <div data-testid="embedded-explorer">{rightPanel?.content}</div>
}));

const workspaces = [{ id: 'ws-1', name: 'Workspace', path: '/repo', baselineBranch: 'main', sources: ['plans'], createdAt: '2026-07-10T00:00:00Z' }];
const working = task('PM-012', { workspaceId: 'ws-1', state: 'running', runId: 'run-1' });
const building = stage('run-1', 'implement', { state: 'running', round: 1, ordinal: 2, startedAt: '2026-11-04T08:10:00.000Z' });
const theRun = run('run-1', working.id, { workspaceId: 'ws-1', currentStageId: building.id, currentStage: building });

type Stub = { tasks?: unknown[]; runs?: unknown[]; enabled?: boolean; item?: Record<string, unknown> };

const planItem = { id: 'item-1', workspaceId: 'ws-1', workspaceName: 'Workspace', scope: 'platform', branch: 'main', identifier: 'PM-012', title: 'Drag cards', status: 'in_progress', tags: [], metadataSource: 'plan.yaml', itemPath: 'plans/platform/PM-012', counts: { files: 1 }, warnings: [] };

function stub({ tasks = [working], runs = [theRun], enabled = true, item = planItem }: Stub = {}) {
	vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL) => {
		const url = String(input);
		if (url === '/api/items/item-1') return Promise.resolve(response(item));
		if (url === '/api/items/item-1/files' || url.startsWith('/api/items/item-1/files?')) return Promise.resolve(response([{ id: 'readme', name: 'README.md', path: 'README.md', type: 'file', editable: true, kind: 'markdown' }]));
		if (url.startsWith('/api/items/item-1/files/readme')) return Promise.resolve(response({ id: 'readme', path: 'README.md', content: '# Drag cards', hash: 'hash', kind: 'markdown', sizeBytes: 12, editable: true, truncated: false }));
		if (url === '/api/items/item-1/diff') return Promise.resolve(response({ diff: '' }));
		if (url === '/api/workspaces/ws-1/git/status') return Promise.resolve(response({ workspaceId: 'ws-1', branch: 'main', ahead: 0, behind: 0, dirty: false, conflicted: false, changes: [] }));
		if (url === '/api/workspaces/ws-1/git/branches') return Promise.resolve(response({ workspaceId: 'ws-1', current: 'main', branches: ['main'] }));
		if (url === '/api/workspaces') return Promise.resolve(response(workspaces));
		if (url === '/api/harness/status') return Promise.resolve(response(status({ enabled })));
		if (url === '/api/harness/tasks') return Promise.resolve(response({ tasks }));
		if (url === '/api/harness/runs') return Promise.resolve(response({ runs }));
		if (url === '/api/harness/settings') return Promise.resolve(response({ revision: 1, enabled: true, autoStart: true, requireReview: true, askQuestions: true, slots: {}, paused: {}, sources: [], modelPolicy: {} }));
		if (url === '/api/harness/approvals') return Promise.resolve(response({ approvals: [] }));
		if (url === '/api/harness/runs/run-1') return Promise.resolve(response({ run: theRun, task: working, stages: [building], agentRuns: [], approvals: [] }));
		if (url.startsWith('/api/ai/session-records')) return Promise.resolve(response([]));
		return Promise.resolve(response({}));
	}));
}

function response(payload: unknown) {
	return { ok: true, json: async () => payload };
}

afterEach(() => { vi.unstubAllGlobals(); });

const pageTabs = () => within(screen.getByRole('tablist', { name: 'Item page' }));
const pageTab = (name: string) => pageTabs().getByRole('tab', { name });

describe('ItemWorkspacePage tabs', () => {
	it('opens a key whose run works on its Run tab, full width, with Stop in its bar', async () => {
		stub();
		const onViewChange = vi.fn();
		const onBack = vi.fn();
		render(<ItemWorkspacePage itemId="item-1" refreshKey={0} workspaces={workspaces} onBack={onBack} onViewChange={onViewChange} />);
		expect(await screen.findByRole('region', { name: 'Harness run, full width' })).toBeInTheDocument();
		await waitFor(() => expect(screen.getByRole('button', { name: 'Stop' })).toBeInTheDocument());
		expect(screen.getByRole('list', { name: 'Progress for PM-012' })).toBeInTheDocument();
		expect(pageTab('Run')).toHaveAttribute('aria-selected', 'true');
		expect(screen.queryByTestId('embedded-explorer')).not.toBeInTheDocument();
		fireEvent.click(pageTab('Plan'));
		expect(onViewChange).toHaveBeenCalledWith('plan');
		fireEvent.click(screen.getByRole('button', { name: 'Back to the board' }));
		expect(onBack).toHaveBeenCalled();
	});

	it('keeps the run on the Plan tab\'s Agents panel, with Open full width', async () => {
		stub();
		render(<ItemWorkspacePage itemId="item-1" view="plan" refreshKey={0} workspaces={workspaces} onBack={vi.fn()} onViewChange={vi.fn()} />);
		fireEvent.click(await screen.findByRole('button', { name: /Agents/ }));
		expect(await screen.findByRole('tab', { name: 'Harness run' })).toHaveAttribute('aria-selected', 'true');
		expect(await screen.findByText('Working · Build · round 1 of 3')).toBeInTheDocument();
		expect(screen.getByRole('button', { name: 'Open full width' })).toBeInTheDocument();
	});

	it('opens a plan with no run on its Plan tab, and offers Run with the harness on the Run tab', async () => {
		stub({ tasks: [], runs: [] });
		const onViewChange = vi.fn();
		const { rerender } = render(<ItemWorkspacePage itemId="item-1" refreshKey={0} workspaces={workspaces} onBack={vi.fn()} onViewChange={onViewChange} />);
		expect(await screen.findByTestId('embedded-explorer')).toBeInTheDocument();
		await waitFor(() => expect(pageTab('Plan')).toHaveAttribute('aria-selected', 'true'));
		fireEvent.click(pageTab('Run'));
		expect(onViewChange).toHaveBeenCalledWith('run');
		rerender(<ItemWorkspacePage itemId="item-1" view="run" refreshKey={0} workspaces={workspaces} onBack={vi.fn()} onViewChange={onViewChange} />);
		expect(await screen.findByText('The harness has not run this plan.')).toBeInTheDocument();
		fireEvent.click(screen.getByRole('button', { name: 'Run with the harness' }));
		expect(await screen.findByRole('dialog', { name: 'Run PM-012 with the harness' })).toBeInTheDocument();
	});

	it('reads a plan on another person\'s branch, read only, with no Run tab and its branch in the header', async () => {
		stub({ tasks: [], runs: [], item: { ...planItem, branch: 'origin/feature/PM-012', sourceMode: 'snapshot', editable: false, commit: 'abc123' } });
		render(<ItemWorkspacePage itemId="item-1" refreshKey={0} workspaces={workspaces} onBack={vi.fn()} onViewChange={vi.fn()} />);
		expect(await screen.findByRole('region', { name: 'PM-012, plan read only' })).toBeInTheDocument();
		expect(screen.getByText('Plan on origin/feature/PM-012')).toBeInTheDocument();
		expect(screen.queryByRole('tablist', { name: 'Item page' })).not.toBeInTheDocument();
		expect(await screen.findByText('Read only · origin/feature/PM-012')).toBeInTheDocument();
		const calls = (fetch as unknown as ReturnType<typeof vi.fn>).mock.calls.map(([url]) => String(url));
		expect(calls).toContain('/api/items/item-1/files?expectedCommit=abc123');
		expect(calls).not.toContain('/api/items/item-1/diff');
	});

	it('opens a ticket with a run and no plan on its Run tab, and its Plan tab shows the ticket', async () => {
		stub();
		const onViewChange = vi.fn();
		const { rerender } = render(<ItemWorkspacePage itemId={`harness:${working.id}`} refreshKey={0} workspaces={workspaces} onBack={vi.fn()} onViewChange={onViewChange} />);
		expect(await screen.findByRole('region', { name: 'Harness run, full width' })).toBeInTheDocument();
		expect(pageTab('Run')).toHaveAttribute('aria-selected', 'true');
		rerender(<ItemWorkspacePage itemId={`harness:${working.id}`} view="plan" refreshKey={0} workspaces={workspaces} onBack={vi.fn()} onViewChange={onViewChange} />);
		expect(await screen.findByText('No plan yet. The harness writes it when the run starts.')).toBeInTheDocument();
		expect(pageTab('Plan')).toHaveAttribute('aria-selected', 'true');
	});
});
