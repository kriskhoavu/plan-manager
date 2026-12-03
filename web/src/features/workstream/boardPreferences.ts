import { Columns3, ListOrdered } from 'lucide-react';
import { readStringPreference } from '../../shared/preferences/store';
import type { ItemStatus } from '../../lib/types';
import { type ViewSwitcherOption } from '../../components/ViewSwitcher';

export type BoardLayout = 'board' | 'list';
export const boardLayouts: ViewSwitcherOption<BoardLayout>[] = [{ id: 'board', label: 'Board', icon: Columns3 }, { id: 'list', label: 'List', icon: ListOrdered }];
export const layoutPreference = 'workstreamLayout';
export const columnLabels: Partial<Record<ItemStatus, string>> = { unsorted: 'To do' };
export const taskStartColumn: ItemStatus = 'draft';
export function readBoardLayout(): BoardLayout {
  return readStringPreference(layoutPreference) === 'list' ? 'list' : 'board';
}
