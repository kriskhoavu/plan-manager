import { act, renderHook, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { WorkspaceConfig } from '../../lib/types';
import { useWorkstreamCheckout } from './useWorkstreamCheckout';

afterEach(() => { vi.unstubAllGlobals(); });

const workspace = { id: 'ws', name: 'Sample', path: '/repo', baselineBranch: 'main', sources: ['plans'], createdAt: '2026-10-01T00:00:00Z' } as unknown as WorkspaceConfig;
const result = { workspaceId: 'ws', branch: 'main', selectedBranch: 'main', branchRef: 'refs/heads/main', commit: '', currentCheckoutBranch: 'main', sourceMode: 'working_tree', mode: 'working_tree', editable: true, scannedAt: '', itemCount: 0, warnings: [], items: [] };

describe('useWorkstreamCheckout', () => {
	it('lets a Refresh finish when a plain reload comes meanwhile', async () => {
		const calls: { body: string; signal?: AbortSignal }[] = [];
		vi.stubGlobal('fetch', vi.fn((_input: RequestInfo | URL, init?: RequestInit) => {
			calls.push({ body: String(init?.body), signal: init?.signal ?? undefined });
			return Promise.resolve({ ok: true, status: 200, json: async () => result });
		}));
		const { result: hook } = renderHook(() => useWorkstreamCheckout(workspace, 0));
		await waitFor(() => expect(calls).toHaveLength(1));

		const refresh = hook.current.begin(true);
		await act(async () => { await hook.current.loadCheckout(false, { silent: true }); });
		expect(refresh.controller.signal.aborted).toBe(false);
		expect(calls).toHaveLength(1);

		refresh.finish();
		await act(async () => { await hook.current.loadCheckout(false, { silent: true }); });
		expect(calls).toHaveLength(2);
	});
});
