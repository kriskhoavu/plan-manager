import { useEffect, useRef, useState } from 'react';
import type { HarnessTask } from '../../lib/types';
import { api } from '../../shared/api';
import { itemJoinKey, taskJoinKey } from './harnessJoin';
import { HarnessRunPage } from './HarnessRunPage';

export function HarnessRunRedirect({ runId, onResolved, onMissing, onBack }: { runId: string; onResolved: (itemId: string) => void; onMissing: () => void; onBack: () => void }) {
	const [ticket, setTicket] = useState<HarnessTask | undefined>();
	// Handlers live in a ref so the lookup runs once per run, not on every new callback.
	const handlers = useRef({ onResolved, onMissing });
	handlers.current = { onResolved, onMissing };
	useEffect(() => {
		const controller = new AbortController();
		setTicket(undefined);
		(async () => {
			let task: HarnessTask;
			try {
				task = (await api.harnessRun(runId, controller.signal)).task;
			} catch {
				if (!controller.signal.aborted) handlers.current.onMissing();
				return;
			}
			// Cloud mode refuses the checkout, and a task may have no card: the run's own page shows it then.
			const item = await api.loadWorkstreamCheckout(task.workspaceId, {}, controller.signal)
				.then((checkout) => checkout.items.find((candidate) => itemJoinKey(candidate) === taskJoinKey(task)))
				.catch(() => undefined);
			if (controller.signal.aborted) return;
			if (item) handlers.current.onResolved(item.id); else setTicket(task);
		})();
		return () => controller.abort();
	}, [runId]);
	if (ticket) return <HarnessRunPage runId={runId} task={ticket} onBack={onBack} />;
	return <section className="empty-state" role="status">Opening this run…</section>;
}
