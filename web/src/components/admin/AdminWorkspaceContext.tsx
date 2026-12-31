import { createContext, useContext } from 'react';
import type { AdminAuthState, AdminIssueListItem } from '@/lib/adminApi';

export interface AdminWorkspaceContextValue {
  auth: AdminAuthState;
  issues: AdminIssueListItem[];
  issuesLoading: boolean;
  issuesError: string | null;
  loadIssues: () => Promise<void>;
  syncBadge: number;
  loadSyncBadge: () => Promise<void>;
  setSyncBadge: (count: number) => void;
  logout: () => Promise<void>;
}

export const AdminWorkspaceContext = createContext<AdminWorkspaceContextValue | null>(null);

export function useAdminWorkspace(): AdminWorkspaceContextValue {
  const ctx = useContext(AdminWorkspaceContext);
  if (!ctx) {
    throw new Error('useAdminWorkspace must be used inside /admin layout.');
  }
  return ctx;
}
