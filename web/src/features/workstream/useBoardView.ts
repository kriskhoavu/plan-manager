import { useState } from 'react';
import { writePreference } from '../../shared/preferences/store';
import { type BoardLayout, layoutPreference, readBoardLayout } from './boardPreferences';

export function useBoardView() {
	const [layout, setLayoutState] = useState<BoardLayout>(() => readBoardLayout());
	const setLayout = (next: BoardLayout) => {
		setLayoutState(next);
		writePreference(layoutPreference, next);
	};
	return { layout, setLayout };
}
