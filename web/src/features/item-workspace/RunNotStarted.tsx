import { Play } from 'lucide-react';
import { canStartTask, startPending } from '../harness/harnessState';
import type { HarnessController } from '../harness/useHarness';
import type { CardWork } from '../workstream/harnessJoin';

// The Run tab of a key whose run has not started: Start for a ticket in the queue, Run with the harness for a plan
// the harness does not hold yet.
export function RunNotStarted({ work, harness, onRunWithHarness }: { work?: CardWork; harness: HarnessController; onRunWithHarness?: () => void }) {
	const task = work?.task;
	return (
		<section className="item-run-empty empty-state" aria-label="No run yet">
			{task
				? <>
					<p>{startPending(task) ? 'The run is starting.' : 'The run has not started.'}</p>
					{canStartTask(task) && !startPending(task) && <button type="button" className="primary" onClick={() => void harness.start(task)}><Play size={14} aria-hidden="true" /> Start</button>}
				</>
				: <>
					<p>The harness has not run this plan.</p>
					{onRunWithHarness && <button type="button" className="primary" onClick={onRunWithHarness}><Play size={14} aria-hidden="true" /> Run with the harness</button>}
				</>}
		</section>
	);
}
