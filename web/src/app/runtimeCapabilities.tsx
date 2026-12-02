import { createContext, useContext } from 'react';
import type { Capability, RuntimeContext } from '../lib/types';

export const localRuntimeContext: RuntimeContext = {
  mode: 'local',
  role: 'admin',
  capabilities: {
    read: true,
    write: true,
    workspace_registration: true,
    git: true,
    system: true,
    terminal: true,
    ai: true,
    runtime: true,
    verification: true,
    harness: true
  },
  agent: { available: true, status: 'local' }
};

const RuntimeContextValue = createContext<RuntimeContext>(localRuntimeContext);

export const RuntimeContextProvider = RuntimeContextValue.Provider;

export function useRuntimeContext(): RuntimeContext {
  return useContext(RuntimeContextValue);
}

// The server refuses a route whose capability is off. This only hides the control that would be refused.
export function useCapability(capability: Capability): boolean {
  return useContext(RuntimeContextValue).capabilities[capability] !== false;
}
