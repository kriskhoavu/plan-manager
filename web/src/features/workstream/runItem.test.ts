import { afterEach, describe, expect, it, vi } from 'vitest';
import { runItemId } from './runItem';
import { run, task } from '../harness/testData';

afterEach(() => { vi.unstubAllGlobals(); });

const theTask = task('PM-7', { workspaceId: 'ws', runId: 'run-7' });
const detail = { run: run('run-7', theTask.id, { workspaceId: 'ws' }), task: theTask, stages: [], agentRuns: [], approvals: [] };
const checkout = (identifiers: string[]) => ({ workspaceId: 'ws', branch: 'main', selectedBranch: 'main', branchRef: 'refs/heads/main', commit: '', currentCheckoutBranch: 'main', sourceMode: 'working_tree', mode: 'working_tree', editable: true, scannedAt: '', itemCount: identifiers.length, warnings: [], items: identifiers.map((identifier) => ({ id: `item-${identifier}`, workspaceId: 'ws', workspaceName: 'Sample', branch: 'main', scope: 'platform', identifier, title: identifier, status: 'draft', tags: [], metadataSource: 'plan.yaml' })) });

function stub(items: string[], runOk = true, checkoutOk = true) {
	vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL) => {
		const url = String(input);
		if (url === '/api/harness/runs/run-7') return Promise.resolve({ ok: runOk, status: runOk ? 200 : 404, json: async () => (runOk ? detail : { error: 'no such run', code: 'not_found' }) });
		if (url === '/api/workspaces/ws/workstream/checkout') return Promise.resolve(checkoutOk ? { ok: true, json: async () => checkout(items) } : { ok: false, status: 403, json: async () => ({ error: 'forbidden' }) });
		return Promise.resolve({ ok: false, status: 404, json: async () => ({}) });
	}));
}

describe('runItemId', () => {
	it('names the plan of the run\'s key, whatever the case', async () => {
		stub(['PM-1', 'pm-7']);
		expect(await runItemId('run-7')).toBe('item-pm-7');
	});

	it('names the ticket\'s own page when no plan holds the key, or the checkout is refused', async () => {
		stub(['PM-1']);
		expect(await runItemId('run-7')).toBe(`harness:${theTask.id}`);
		stub(['PM-7'], true, false);
		expect(await runItemId('run-7')).toBe(`harness:${theTask.id}`);
	});

	it('names nothing for a run the server does not know', async () => {
		stub(['PM-7'], false);
		expect(await runItemId('run-7')).toBeUndefined();
	});
});
