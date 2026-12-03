import { useState } from 'react';
import type { ReactNode } from 'react';
import type { HarnessRunTab } from '../../app/router';
import { RunView } from '../harness/RunView';
import { RunDrawer } from '../harness/RunDrawer';
import { RunWorkbench } from '../harness/RunWorkbench';
import { queueOrder, type CardWork } from '../workstream/harnessJoin';
import type { HarnessController } from '../harness/useHarness';
import { KeyHeader } from './KeyTabs';

// The item page's Run tab: the key's harness run whole, full width.
export function ItemRunView({ title, path, tabs, actions, work, harness, onBack }: {
	title: string;
	path: ReactNode;
	tabs: ReactNode;
	actions?: ReactNode;
	work: CardWork & { run: NonNullable<CardWork['run']> };
	harness: HarnessController;
	onBack: () => void;
}) {
	const [runTab, setRunTab] = useState<{ tab: HarnessRunTab; agentRunId?: string } | undefined>();
	const run = work.run;
	return (
		<section className="workspace-page item-run-page hx" aria-label="Harness run, full width">
			<KeyHeader title={title} path={path} tabs={tabs} actions={actions} onBack={onBack} />
			<RunView state={harness.state} runId={run.id} onSelectRun={() => undefined} onRefresh={() => void harness.refresh()} loadRun={harness.loadRun} onApprove={harness.approve} onReject={harness.reject} onCancel={harness.cancelRun} onOpenTab={(tab, agentRunId) => setRunTab({ tab, agentRunId })} workbench={(detail, request) => <RunWorkbench client={harness.client} detail={detail} request={request} />} />
			{runTab && <RunDrawer state={harness.state} client={harness.client} taskId={work.task.id} tab={runTab.tab} agentRunId={runTab.agentRunId} queue={queueOrder(harness.state, work.task.workspaceId)} onTabChange={(tab) => setRunTab({ tab })} onClose={() => setRunTab(undefined)} onCancel={harness.cancelRun} loadRun={harness.loadRun} onApprove={harness.approve} onReject={harness.reject} onPin={harness.pin} onMove={() => undefined} onSetQuestions={harness.setQuestions} askDefault={harness.state.status?.askQuestions ?? true} />}
		</section>
	);
}
