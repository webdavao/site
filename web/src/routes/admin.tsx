import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { createFileRoute, Link, Outlet } from '@tanstack/react-router';
import { ExternalLink, LogOut, Moon, Sun } from 'lucide-react';
import {
  adminApi,
  AdminApiError,
  type AdminAuthState,
  type AdminIssueListItem,
} from '@/lib/adminApi';
import { useTheme } from '@/lib/theme';
import {
  BTN_ICON,
  BTN_PRIMARY,
  BTN_SECONDARY,
  INPUT_CLS,
  LABEL_CLS,
} from '@/components/admin/adminUi';
import {
  AdminWorkspaceContext,
  type AdminWorkspaceContextValue,
} from '@/components/admin/AdminWorkspaceContext';

export const Route = createFileRoute('/admin')({
  head: () => ({
    meta: [
      { title: 'Admin · webDavao' },
      { name: 'robots', content: 'noindex,nofollow' },
    ],
  }),
  component: AdminLayout,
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
            <h1 className="m-0 text-[1.45rem] font-bold">Sign in to webDavao Admin</h1>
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

const NAV_LINK_BASE =
  'px-2.5 py-1.5 no-underline border-b-2 text-[0.88rem] font-semibold inline-flex items-center gap-1.5 whitespace-nowrap transition-colors';
const NAV_LINK_ACTIVE = 'border-[var(--accent-strong)] text-[var(--accent-strong)]';
const NAV_LINK_INACTIVE =
  'border-transparent text-[var(--ink-muted)] hover:text-[var(--ink)] hover:border-[var(--border)]';

const ADMIN_NAV_ITEMS = [
  { to: '/admin' as const, label: 'Overview', exact: true },
  { to: '/admin/newsletter' as const, label: 'Newsletter', exact: false },
  { to: '/admin/submissions' as const, label: 'Submissions', exact: false },
  { to: '/admin/subscribers' as const, label: 'Subscribers', exact: false, showSyncBadge: true },
  { to: '/admin/settings' as const, label: 'Settings', exact: false },
];

function AdminLayout() {
  const { theme, toggle } = useTheme();
  const dark = theme === 'dark';
  const [auth, setAuth] = useState<AdminAuthState | null>(null);
  const [authChecked, setAuthChecked] = useState(false);

  const [issues, setIssues] = useState<AdminIssueListItem[]>([]);
  const [issuesLoading, setIssuesLoading] = useState(false);
  const [issuesError, setIssuesError] = useState<string | null>(null);
  const [syncBadge, setSyncBadge] = useState<number>(0);
  const authGenRef = useRef(0);

  const clearSessionState = useCallback(() => {
    authGenRef.current += 1;
    setAuth(null);
    setIssues([]);
    setIssuesLoading(false);
    setIssuesError(null);
    setSyncBadge(0);
  }, []);

  const loadIssues = useCallback(async () => {
    const gen = authGenRef.current;
    setIssuesLoading(true);
    setIssuesError(null);
    try {
      const res = await adminApi.listIssues();
      if (authGenRef.current !== gen) return;
      setIssues(res.items);
    } catch (err) {
      if (authGenRef.current !== gen) return;
      if (err instanceof AdminApiError && err.status === 401) {
        clearSessionState();
        return;
      }
      setIssuesError(err instanceof Error ? err.message : 'Failed to load issues.');
    } finally {
      if (authGenRef.current === gen) {
        setIssuesLoading(false);
      }
    }
  }, [clearSessionState]);

  const loadSyncBadge = useCallback(async () => {
    const gen = authGenRef.current;
    try {
      const res = await adminApi.getSyncHealth();
      if (authGenRef.current !== gen) return;
      setSyncBadge((res.counts.pending_sync || 0) + (res.counts.sync_failed || 0));
    } catch (err) {
      if (authGenRef.current !== gen) return;
      if (err instanceof AdminApiError && err.status === 401) {
        clearSessionState();
      }
    }
  }, [clearSessionState]);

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

  const logout = useCallback(async () => {
    try {
      await adminApi.logout();
    } finally {
      clearSessionState();
    }
  }, [clearSessionState]);

  const contextValue = useMemo<AdminWorkspaceContextValue | null>(() => {
    if (!auth) return null;
    return {
      auth,
      issues,
      issuesLoading,
      issuesError,
      loadIssues,
      syncBadge,
      loadSyncBadge,
      setSyncBadge,
      logout,
    };
  }, [auth, issues, issuesLoading, issuesError, loadIssues, syncBadge, loadSyncBadge, logout]);

  if (!authChecked) {
    return (
      <div className="min-h-screen bg-[var(--bg)] flex items-center justify-center text-[0.92rem] text-[var(--ink-muted)]">
        Checking session…
      </div>
    );
  }

  if (!auth || !contextValue) {
    return (
      <AdminLoginScreen
        onLoggedIn={(state) => {
          setAuth(state);
        }}
      />
    );
  }

  return (
    <AdminWorkspaceContext.Provider value={contextValue}>
      <div className="min-h-screen bg-[var(--bg)] flex flex-col">
        <header className="border-b border-[var(--border)] bg-[var(--cover-bg)]">
          <div className="max-w-[82rem] mx-auto px-4 sm:px-6 min-h-14 py-2 flex flex-wrap items-center justify-between gap-3">
            <div className="flex flex-wrap items-center gap-x-5 gap-y-2 min-w-0">
              <Link
                to="/admin"
                className="inline-flex items-center gap-2 no-underline text-[var(--ink)] font-bold whitespace-nowrap"
              >
                <img src="/brand/webdavao.svg" alt="" width={24} height={24} />
                <span>webDavao Admin</span>
              </Link>

              <nav aria-label="Admin sections" className="flex flex-wrap items-center gap-1 min-w-0">
                {ADMIN_NAV_ITEMS.map((item) => (
                  <Link
                    key={item.to}
                    to={item.to}
                    activeOptions={{ exact: item.exact }}
                    activeProps={{
                      className: `${NAV_LINK_BASE} ${NAV_LINK_ACTIVE}`,
                      'aria-current': 'page',
                    }}
                    inactiveProps={{
                      className: `${NAV_LINK_BASE} ${NAV_LINK_INACTIVE}`,
                    }}
                  >
                    <span>{item.label}</span>
                    {item.showSyncBadge && syncBadge > 0 ? (
                      <span className="inline-flex items-center justify-center min-w-[1.2rem] h-[1.2rem] px-1 rounded-full bg-[var(--danger)] text-[var(--bg)] text-[0.72rem] font-bold tabular-nums leading-none">
                        {syncBadge}
                      </span>
                    ) : null}
                  </Link>
                ))}
              </nav>
            </div>

            <div className="flex items-center gap-2">
              <a
                href="/_/"
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1 px-2 py-1 text-[0.82rem] font-medium text-[var(--ink-muted)] hover:text-[var(--ink)] no-underline whitespace-nowrap"
              >
                <span>PocketBase</span>
                <ExternalLink size={12} aria-hidden="true" />
              </a>
              <span className="hidden lg:inline text-[0.8rem] text-[var(--ink-muted)] whitespace-nowrap">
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
                onClick={() => void logout()}
              >
                <LogOut size={14} />
                <span className="hidden sm:inline">Sign out</span>
              </button>
            </div>
          </div>
        </header>

        <main className="flex-1 w-full max-w-[82rem] mx-auto px-4 sm:px-6 py-6">
          <Outlet />
        </main>
      </div>
    </AdminWorkspaceContext.Provider>
  );
}
