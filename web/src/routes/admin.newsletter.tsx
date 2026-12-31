import { useCallback, useEffect, useState } from 'react';
import { createFileRoute, Link } from '@tanstack/react-router';
import { LogOut, Moon, Plus, Sun } from 'lucide-react';
import {
  adminApi,
  type AdminAuthState,
  type AdminIssueListItem,
} from '@/lib/adminApi';
import { useTheme } from '@/lib/theme';
import {
  BTN_ICON,
  BTN_PRIMARY,
  BTN_SECONDARY,
  formatShortTimestamp,
  INPUT_CLS,
  LABEL_CLS,
  StatusPill,
} from '@/components/admin/adminUi';
import { IssueEditorView } from '@/components/admin/IssueEditorView';
import {
  SettingsTab,
  SubmissionsTab,
  SyncHealthTab,
} from '@/components/admin/AdminTabs';

type WorkspaceTab = 'issues' | 'submissions' | 'sync' | 'settings';

export const Route = createFileRoute('/admin/newsletter')({
  head: () => ({
    meta: [
      { title: 'Admin · webDavao Newsletter' },
      { name: 'robots', content: 'noindex,nofollow' },
    ],
  }),
  component: AdminNewsletterPage,
});

function AdminLoginScreen({ onLoggedIn }: { onLoggedIn: (state: AdminAuthState) => void }) {
  const { theme, toggle } = useTheme();
  const dark = theme === 'dark';
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      const state = await adminApi.login(email, password);
      onLoggedIn(state);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Sign-in failed.');
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="min-h-screen bg-[var(--bg)] flex flex-col">
      <header className="border-b border-[var(--border)] bg-[var(--cover-bg)]">
        <div className="max-w-[44rem] mx-auto px-5 h-14 flex items-center justify-between gap-4">
          <Link to="/" className="inline-flex items-center gap-2 no-underline text-[var(--ink)] font-bold">
            <img src="/brand/webdavao.svg" alt="" width={24} height={24} />
            <span>webDavao Admin</span>
          </Link>
          <button
            type="button"
            className={BTN_ICON}
            onClick={toggle}
            aria-label={dark ? 'Switch to light mode' : 'Switch to dark mode'}
          >
            {dark ? <Sun size={15} /> : <Moon size={15} />}
          </button>
        </div>
      </header>

      <main className="flex-1 flex items-center justify-center px-5 py-12">
        <form
          onSubmit={handleSubmit}
          className="w-full max-w-[26rem] rounded-[0.85rem] border border-[var(--border)] bg-[var(--surface)] p-6 grid gap-4"
        >
          <div className="grid gap-1">
            <h1 className="m-0 text-[1.45rem] font-bold">Sign in to newsletter admin</h1>
            <p className="m-0 text-[0.9rem] text-[var(--ink-muted)]">
              Use your PocketBase superuser email and password.
            </p>
          </div>

          <div>
            <label className={LABEL_CLS} htmlFor="admin-email">
              Email
            </label>
            <input
              id="admin-email"
              type="email"
              autoComplete="email"
              required
              className={INPUT_CLS}
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
          </div>

          <div>
            <label className={LABEL_CLS} htmlFor="admin-password">
              Password
            </label>
            <input
              id="admin-password"
              type="password"
              autoComplete="current-password"
              required
              className={INPUT_CLS}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>

          {error ? (
            <div
              role="alert"
              className="rounded-[0.5rem] border border-[var(--danger)] px-3 py-2 text-[0.85rem] text-[var(--danger)]"
            >
              {error}
            </div>
          ) : null}

          <button type="submit" className={BTN_PRIMARY} disabled={busy}>
            {busy ? 'Signing in…' : 'Sign in'}
          </button>
        </form>
      </main>
    </div>
  );
}

function AdminNewsletterPage() {
  const { theme, toggle } = useTheme();
  const dark = theme === 'dark';
  const [auth, setAuth] = useState<AdminAuthState | null>(null);
  const [authChecked, setAuthChecked] = useState(false);

  const [activeTab, setActiveTab] = useState<WorkspaceTab>('issues');
  const [issues, setIssues] = useState<AdminIssueListItem[]>([]);
  const [issuesLoading, setIssuesLoading] = useState(false);
  const [issuesError, setIssuesError] = useState<string | null>(null);
  const [creating, setCreating] = useState(false);
  const [editingIssueId, setEditingIssueId] = useState<string | null>(null);
  const [syncBadge, setSyncBadge] = useState<number>(0);

  const loadIssues = useCallback(async () => {
    setIssuesLoading(true);
    setIssuesError(null);
    try {
      const res = await adminApi.listIssues();
      setIssues(res.items);
    } catch (err) {
      setIssuesError(err instanceof Error ? err.message : 'Failed to load issues.');
    } finally {
      setIssuesLoading(false);
    }
  }, []);

  const loadSyncBadge = useCallback(async () => {
    try {
      const res = await adminApi.getSyncHealth();
      setSyncBadge((res.counts.pending_sync || 0) + (res.counts.sync_failed || 0));
    } catch {
      // non-fatal badge lookup
    }
  }, []);

  useEffect(() => {
    adminApi
      .me()
      .then((state) => {
        setAuth(state);
      })
      .catch(() => {
        setAuth(null);
      })
      .finally(() => {
        setAuthChecked(true);
      });
  }, []);

  useEffect(() => {
    if (!auth) return;
    void loadIssues();
    void loadSyncBadge();
  }, [auth, loadIssues, loadSyncBadge]);

  const handleLogout = async () => {
    try {
      await adminApi.logout();
    } finally {
      setAuth(null);
      setEditingIssueId(null);
      setIssues([]);
    }
  };

  const handleCreateDraft = async () => {
    setCreating(true);
    setIssuesError(null);
    try {
      const created = await adminApi.createIssue();
      await loadIssues();
      setEditingIssueId(created.id);
      setActiveTab('issues');
    } catch (err) {
      setIssuesError(err instanceof Error ? err.message : 'Could not create draft.');
    } finally {
      setCreating(false);
    }
  };

  if (!authChecked) {
    return (
      <div className="min-h-screen bg-[var(--bg)] flex items-center justify-center text-[0.92rem] text-[var(--ink-muted)]">
        Checking session…
      </div>
    );
  }

  if (!auth) {
    return (
      <AdminLoginScreen
        onLoggedIn={(state) => {
          setAuth(state);
        }}
      />
    );
  }

  const tabs: Array<{ id: WorkspaceTab; label: string; badge?: number }> = [
    { id: 'issues', label: 'Issues' },
    { id: 'submissions', label: 'Submissions' },
    { id: 'sync', label: 'Sync health', badge: syncBadge > 0 ? syncBadge : undefined },
    { id: 'settings', label: 'Settings' },
  ];

  return (
    <div className="min-h-screen bg-[var(--bg)] flex flex-col">
      {/* Workspace secondary top bar */}
      <header className="border-b border-[var(--border)] bg-[var(--cover-bg)]">
        <div className="max-w-[82rem] mx-auto px-4 sm:px-6 min-h-14 py-2 flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-4 min-w-0">
            <Link
              to="/"
              className="inline-flex items-center gap-2 no-underline text-[var(--ink)] font-bold whitespace-nowrap"
            >
              <img src="/brand/webdavao.svg" alt="" width={24} height={24} />
              <span>webDavao Admin</span>
            </Link>

            <nav aria-label="Admin sections" className="flex flex-wrap items-center gap-1">
              {tabs.map((tab) => {
                const active = activeTab === tab.id;
                return (
                  <button
                    key={tab.id}
                    type="button"
                    onClick={() => {
                      setActiveTab(tab.id);
                      if (tab.id !== 'issues') setEditingIssueId(null);
                    }}
                    aria-current={active ? 'page' : undefined}
                    className={`px-2.5 py-1.5 bg-transparent border-0 border-b-2 text-[0.88rem] font-semibold cursor-pointer inline-flex items-center gap-1.5 transition-colors ${
                      active
                        ? 'border-[var(--accent-strong)] text-[var(--accent-strong)]'
                        : 'border-transparent text-[var(--ink-muted)] hover:text-[var(--ink)]'
                    }`}
                  >
                    <span>{tab.label}</span>
                    {tab.badge ? (
                      <span className="inline-flex items-center justify-center min-w-[1.2rem] h-[1.2rem] px-1 rounded-full bg-[var(--danger)] text-[var(--bg)] text-[0.72rem] font-bold tabular-nums leading-none">
                        {tab.badge}
                      </span>
                    ) : null}
                  </button>
                );
              })}
            </nav>
          </div>

          <div className="flex items-center gap-2">
            <span className="hidden sm:inline text-[0.8rem] text-[var(--ink-muted)]">
              {auth.user.email}
            </span>
            <button
              type="button"
              className={BTN_ICON}
              onClick={toggle}
              aria-label={dark ? 'Switch to light mode' : 'Switch to dark mode'}
              title={dark ? 'Switch to light mode' : 'Switch to dark mode'}
            >
              {dark ? <Sun size={15} /> : <Moon size={15} />}
            </button>
            <button
              type="button"
              className={BTN_SECONDARY}
              onClick={() => void handleLogout()}
            >
              <LogOut size={14} />
              <span className="hidden sm:inline">Sign out</span>
            </button>
          </div>
        </div>
      </header>

      <main className="flex-1 w-full max-w-[82rem] mx-auto px-4 sm:px-6 py-6">
        {activeTab === 'issues' && editingIssueId ? (
          <IssueEditorView
            issueId={editingIssueId}
            resendConfigured={auth.resendConfigured}
            audienceConfigured={auth.audienceConfigured}
            replyTo={auth.replyTo}
            onBack={() => setEditingIssueId(null)}
            onIssueUpdated={() => {
              void loadIssues();
            }}
          />
        ) : null}

        {activeTab === 'issues' && !editingIssueId ? (
          <div className="grid gap-5">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="grid gap-1">
                <h1 className="m-0 text-[1.5rem] font-bold">Newsletter issues</h1>
                <p className="m-0 text-[0.9rem] text-[var(--ink-muted)]">
                  Compose structured drafts, preview web and email output, and run preflight checks before broadcasting.
                </p>
              </div>
              <button
                type="button"
                className={BTN_PRIMARY}
                disabled={creating}
                onClick={() => void handleCreateDraft()}
              >
                <Plus size={15} />
                {creating ? 'Creating…' : 'New draft'}
              </button>
            </div>

            {issuesError ? (
              <div
                role="alert"
                className="rounded-[0.6rem] border border-[var(--danger)] px-4 py-2.5 text-[0.88rem] text-[var(--danger)]"
              >
                {issuesError}
              </div>
            ) : null}

            {issuesLoading && issues.length === 0 ? (
              <p className="text-[0.9rem] text-[var(--ink-muted)]">Loading issues…</p>
            ) : issues.length === 0 ? (
              <div className="rounded-[0.75rem] border border-[var(--border)] bg-[var(--surface)] p-8 text-center grid gap-3">
                <p className="m-0 text-[0.95rem] text-[var(--ink-muted)]">
                  No newsletter issues yet.
                </p>
                <div className="flex justify-center">
                  <button
                    type="button"
                    className={BTN_PRIMARY}
                    onClick={() => void handleCreateDraft()}
                  >
                    <Plus size={15} />
                    Create draft
                  </button>
                </div>
              </div>
            ) : (
              <div className="rounded-[0.75rem] border border-[var(--border)] bg-[var(--surface)] overflow-x-auto">
                <table className="w-full text-left border-collapse text-[0.88rem]">
                  <thead>
                    <tr className="border-b border-[var(--border)] bg-[var(--secondary)]">
                      <th className="py-2.5 px-3 font-semibold w-[70px]">#</th>
                      <th className="py-2.5 px-3 font-semibold">Title</th>
                      <th className="py-2.5 px-3 font-semibold">Status</th>
                      <th className="py-2.5 px-3 font-semibold">Send state</th>
                      <th className="py-2.5 px-3 font-semibold">Contents</th>
                      <th className="py-2.5 px-3 font-semibold">Updated</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[var(--border)]">
                    {issues.map((issue) => (
                      <tr
                        key={issue.id}
                        className="hover:bg-[var(--secondary)]/60 transition-colors cursor-pointer"
                        onClick={() => setEditingIssueId(issue.id)}
                      >
                        <td className="py-3 px-3 font-bold tabular-nums text-[var(--ink)]">
                          {String(issue.issueNumber).padStart(2, '0')}
                        </td>
                        <td className="py-3 px-3 min-w-[220px]">
                          <button
                            type="button"
                            onClick={(e) => {
                              e.stopPropagation();
                              setEditingIssueId(issue.id);
                            }}
                            className="bg-transparent border-0 p-0 text-left font-semibold text-[var(--ink)] hover:text-[var(--accent-strong)] cursor-pointer underline decoration-transparent hover:decoration-current"
                          >
                            {issue.title}
                          </button>
                          <div className="text-[0.78rem] text-[var(--ink-muted)] mt-0.5 flex flex-wrap items-center gap-2">
                            <span>{issue.slug}</span>
                            {issue.isSample ? <StatusPill tone="warn">Sample</StatusPill> : null}
                          </div>
                        </td>
                        <td className="py-3 px-3">
                          <StatusPill tone={issue.status === 'published' ? 'good' : 'neutral'}>
                            {issue.status}
                          </StatusPill>
                        </td>
                        <td className="py-3 px-3">
                          <StatusPill
                            tone={
                              issue.sendState === 'sent'
                                ? 'good'
                                : issue.sendState === 'needs_reconciliation'
                                  ? 'danger'
                                  : issue.sendState === 'scheduled'
                                    ? 'warn'
                                    : 'neutral'
                            }
                          >
                            {issue.sendState.replace('_', ' ')}
                          </StatusPill>
                        </td>
                        <td className="py-3 px-3 text-[var(--ink-muted)] tabular-nums whitespace-nowrap">
                          {issue.blocksCount} blk · {issue.eventsCount} ev · {issue.projectsCount} proj
                        </td>
                        <td className="py-3 px-3 text-[var(--ink-muted)] tabular-nums whitespace-nowrap">
                          {formatShortTimestamp(issue.updatedAt)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        ) : null}

        {activeTab === 'submissions' ? (
          <SubmissionsTab
            issues={issues}
            onOpenIssue={(id) => {
              setActiveTab('issues');
              setEditingIssueId(id);
            }}
          />
        ) : null}

        {activeTab === 'sync' ? <SyncHealthTab onUpdated={setSyncBadge} /> : null}

        {activeTab === 'settings' ? <SettingsTab /> : null}
      </main>
    </div>
  );
}
