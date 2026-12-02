import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { NeedsYouStrip } from './NeedsYouStrip';
import { initialHarnessState } from '../harness/harnessState';
import { status } from '../harness/testData';

afterEach(cleanup);

describe('NeedsYouStrip', () => {
	it('says why no agent run starts when the budget is spent or an engine has no credential', () => {
		const state = {
			...initialHarnessState,
			status: status({
				mode: 'cloud',
				budget: { dailyUsd: 20, billedTodayUsd: 21.5, reached: true },
				engines: [{ id: 'claudecode', available: true, problem: 'Engine claudecode has no credential. Set one of CLAUDE_CODE_OAUTH_TOKEN.' }]
			})
		};
		render(<NeedsYouStrip state={state} onApprove={vi.fn()} onReject={vi.fn()} />);
		expect(screen.getByText(/\$21\.50 of \$20\.00 billed today/)).toBeTruthy();
		expect(screen.getByText(/Engine claudecode has no credential/)).toBeTruthy();
		expect(screen.getByRole('heading', { name: /Needs you/ }).textContent).toContain('2');
	});

	it('shows nothing when nothing waits and the server can start runs', () => {
		const state = { ...initialHarnessState, status: status({ budget: { dailyUsd: 20, billedTodayUsd: 3, reached: false } }) };
		const { container } = render(<NeedsYouStrip state={state} onApprove={vi.fn()} onReject={vi.fn()} />);
		expect(container.textContent).toBe('');
	});
});
