import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { ItemGitPanel } from '../features/item-git/ItemGitPanel';
import type { ItemGit } from '../features/item-git/useItemGit';
import type { RuntimeContext } from '../lib/types';
import { localRuntimeContext, RuntimeContextProvider } from './runtimeCapabilities';

const headless: RuntimeContext = {
  mode: 'cloud',
  profile: 'headless',
  role: 'admin',
  capabilities: { read: true, write: false, workspace_registration: false, git: false, system: true, terminal: false, ai: false, runtime: false, verification: false, harness: true },
  agent: { available: false, status: 'offline' }
};

describe('runtime capabilities', () => {
  it('hides Git actions when the server turns Git off', () => {
    const git = { status: { branch: 'main', ahead: 0, behind: 0, changes: [] }, busy: '' } as unknown as ItemGit;
    render(<RuntimeContextProvider value={headless}><ItemGitPanel git={git} className="git" activityOpenPreference="test.git" branchPlaceholder="branch" unavailable={{ className: 'off', hint: '' }} /></RuntimeContextProvider>);
    expect(screen.getByText('Git is off on this server')).toBeTruthy();
    expect(screen.queryByText('main')).toBeNull();
  });

  it('keeps every control in Local mode', () => {
    expect(Object.values(localRuntimeContext.capabilities).every(Boolean)).toBe(true);
  });
});
