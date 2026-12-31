import { useEffect, useRef, useState } from 'react';
import { RefreshCw, Send } from 'lucide-react';
import {
  adminApi,
  type AdminIssueListItem,
  type AdminSettings,
  type AdminSubmission,
  type AdminSyncHealthResponse,
} from '@/lib/adminApi';
import {
  BTN_PRIMARY,
  BTN_SECONDARY,
  formatShortTimestamp,
  INPUT_CLS,
  LABEL_CLS,
  SELECT_CLS,
  StatusPill,
} from './adminUi';

const SUBMISSION_STATUS_FILTERS = ['new', 'reviewed', 'featured', 'archived', 'all'] as const;

export function SubmissionsTab({
  issues,
  onOpenIssue,
  onPromoted,
}: {
  issues: AdminIssueListItem[];
  onOpenIssue: (id: string) => void;
  onPromoted?: () => void;
}) {
  const [statusFilter, setStatusFilter] = useState<string>('new');
  const [kindFilter, setKindFilter] = useState<string>('all');
  const [items, setItems] = useState<AdminSubmission[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [promoting, setPromoting] = useState<AdminSubmission | null>(null);
  const [targetIssueId, setTargetIssueId] = useState<string>(
    () => (issues.find((i) => i.status === 'draft') || issues[0])?.id || '',
  );
  const [targetType, setTargetType] = useState<'linkCard' | 'event' | 'project'>('linkCard');
  const [createDraftEvent, setCreateDraftEvent] = useState(false);
  const [promoBusy, setPromoBusy] = useState(false);
  const [notice, setNotice] = useState<string | null>(null);
  const [promotedIssueId, setPromotedIssueId] = useState<string | null>(null);
  const reqIdRef = useRef(0);

  const load = async () => {
    const reqId = ++reqIdRef.current;
    setLoading(true);
    setError(null);
    try {
      const res = await adminApi.listSubmissions({ status: statusFilter, kind: kindFilter });
      if (reqIdRef.current !== reqId) return;
      setItems(res.items);
    } catch (err) {
      if (reqIdRef.current !== reqId) return;
      setError(err instanceof Error ? err.message : 'Failed to load submissions.');
    } finally {
      if (reqIdRef.current === reqId) {
        setLoading(false);
      }
    }
  };

  useEffect(() => {
    void load();
  }, [statusFilter, kindFilter]);

  useEffect(() => {
    if (!targetIssueId && issues.length > 0) {
      const firstDraft = issues.find((i) => i.status === 'draft') || issues[0];
      if (firstDraft) setTargetIssueId(firstDraft.id);
    }
  }, [issues, targetIssueId]);

  useEffect(() => {
    if (!promoting) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setPromoting(null);
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [promoting]);

  const openPromote = (sub: AdminSubmission) => {
    setPromoting(sub);
    setNotice(null);
    setPromotedIssueId(null);
    if (sub.kind === 'event') setTargetType('event');
    else if (sub.kind === 'project') setTargetType('project');
    else setTargetType('linkCard');
    setCreateDraftEvent(false);
  };

  const confirmPromote = async () => {
    if (!promoting || !targetIssueId) return;
    setPromoBusy(true);
    setError(null);
    try {
      const res = await adminApi.promoteSubmission(promoting.id, {
        target: targetType,
        issueId: targetIssueId,
        createDraftEvent: targetType === 'event' ? createDraftEvent : false,
      });
      setNotice(`Promoted "${promoting.title}" to ${res.promotedRef}.`);
      setPromotedIssueId(res.issueId || targetIssueId);
      setPromoting(null);
      onPromoted?.();
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Promotion failed.');
    } finally {
      setPromoBusy(false);
    }
  };

  return (
    <div className="grid gap-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="grid gap-1">
          <h1 className="m-0 text-[1.5rem] font-bold">Submissions</h1>
          <p className="m-0 text-[0.9rem] text-[var(--ink-muted)]">
            Triage community projects, events, and workshop ideas into issue drafts.
          </p>
        </div>

        <select
          className={SELECT_CLS}
          aria-label="Filter submissions by kind"
          value={kindFilter}
          onChange={(e) => setKindFilter(e.target.value)}
        >
          <option value="all">All kinds</option>
          <option value="project">Projects</option>
          <option value="event">Events</option>
          <option value="idea">Ideas</option>
        </select>
      </div>

      <div className="flex flex-wrap gap-2" role="tablist" aria-label="Filter by status">
        {SUBMISSION_STATUS_FILTERS.map((st) => {
          const active = statusFilter === st;
          return (
            <button
              key={st}
              type="button"
              role="tab"
              aria-selected={active}
              onClick={() => setStatusFilter(st)}
              className={`px-3 py-1.5 rounded-full border text-[0.82rem] font-semibold capitalize cursor-pointer ${
                active
                  ? 'bg-[var(--secondary)] text-[var(--accent-strong)] border-[var(--accent-strong)]'
                  : 'bg-[var(--surface)] text-[var(--ink-muted)] border-[var(--border)] hover:text-[var(--ink)]'
              }`}
            >
              {st}
            </button>
          );
        })}
      </div>

      {notice ? (
        <div
          role="status"
          className="rounded-[0.6rem] border border-[var(--accent-strong)]/40 bg-[var(--secondary)] px-4 py-2.5 text-[0.88rem] text-[var(--ink)] flex flex-wrap items-center justify-between gap-2"
        >
          <span>{notice}</span>
          {promotedIssueId ? (
            <button
              type="button"
              className="bg-transparent border-0 p-0 text-[var(--accent-strong)] font-semibold underline underline-offset-[3px] cursor-pointer"
              onClick={() => onOpenIssue(promotedIssueId)}
            >
              Open issue
            </button>
          ) : null}
        </div>
      ) : null}

      {error ? (
        <div
          role="alert"
          className="rounded-[0.6rem] border border-[var(--danger)] px-4 py-2.5 text-[0.88rem] text-[var(--danger)]"
        >
          {error}
        </div>
      ) : null}

      {loading ? (
        <p className="text-[0.9rem] text-[var(--ink-muted)]">Loading submissions…</p>
      ) : items.length === 0 ? (
        <div className="rounded-[0.75rem] border border-[var(--border)] bg-[var(--surface)] p-6 text-center text-[0.9rem] text-[var(--ink-muted)]">
          No submissions match this filter.
        </div>
      ) : (
        <div className="rounded-[0.75rem] border border-[var(--border)] bg-[var(--surface)] divide-y divide-[var(--border)]">
          {items.map((sub) => (
            <article key={sub.id} className="p-4 grid gap-2">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="grid gap-1 min-w-0">
                  <div className="flex flex-wrap items-center gap-2">
                    <StatusPill>{sub.kind}</StatusPill>
                    <StatusPill tone={sub.status === 'featured' ? 'good' : 'neutral'}>
                      {sub.status}
                    </StatusPill>
                    <span className="text-[0.78rem] text-[var(--ink-muted)] tabular-nums">
                      {formatShortTimestamp(sub.createdAt)}
                    </span>
                  </div>
                  <h2 className="m-0 text-[1.05rem] font-bold">{sub.title}</h2>
                </div>
                <button
                  type="button"
                  className={BTN_SECONDARY}
                  disabled={issues.length === 0}
                  onClick={() => openPromote(sub)}
                >
                  Promote to draft…
                </button>
              </div>

              <p className="m-0 text-[0.9rem] text-[var(--ink-muted)]">{sub.description}</p>

              <div className="flex flex-wrap gap-x-4 gap-y-1 text-[0.82rem] text-[var(--ink-muted)]">
                {sub.url ? (
                  <a href={sub.url} target="_blank" rel="noreferrer">
                    {sub.url}
                  </a>
                ) : null}
                {sub.locationLabel ? <span>{sub.locationLabel}</span> : null}
                {sub.whenLabel ? <span>{sub.whenLabel}</span> : null}
                {sub.submitterName ? <span>By {sub.submitterName}</span> : null}
                {sub.promotedRef ? (
                  <span className="text-[var(--accent-strong)] font-semibold">
                    Promoted: {sub.promotedRef}
                  </span>
                ) : null}
              </div>
            </article>
          ))}
        </div>
      )}

      {promoting ? (
        <div
          role="dialog"
          aria-modal="true"
          aria-labelledby="promote-dialog-title"
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4 overflow-y-auto"
          onClick={(e) => {
            if (e.target === e.currentTarget) setPromoting(null);
          }}
        >
          <div className="w-full max-w-[30rem] rounded-[0.85rem] border border-[var(--border)] bg-[var(--bg)] p-5 grid gap-4">
            <div className="grid gap-1">
              <h2 id="promote-dialog-title" className="m-0 text-[1.2rem] font-bold">
                Promote to draft
              </h2>
              <p className="m-0 text-[0.88rem] text-[var(--ink-muted)]">{promoting.title}</p>
            </div>

            <div>
              <label className={LABEL_CLS} htmlFor="promo-issue">
                Target issue
              </label>
              <select
                id="promo-issue"
                className={`${SELECT_CLS} w-full`}
                value={targetIssueId}
                onChange={(e) => setTargetIssueId(e.target.value)}
              >
                {issues.map((i) => (
                  <option key={i.id} value={i.id}>
                    #{String(i.issueNumber).padStart(2, '0')} · {i.title} ({i.status})
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label className={LABEL_CLS} htmlFor="promo-target">
                Destination
              </label>
              <select
                id="promo-target"
                className={`${SELECT_CLS} w-full`}
                value={targetType}
                onChange={(e) =>
                  setTargetType(e.target.value as 'linkCard' | 'event' | 'project')
                }
              >
                <option value="linkCard">Link card block</option>
                <option value="event">Tech event (issue_events)</option>
                <option value="project">Featured project</option>
              </select>
            </div>

            {targetType === 'event' ? (
              <label className="inline-flex items-center gap-2 text-[0.86rem] text-[var(--ink)] cursor-pointer">
                <input
                  type="checkbox"
                  checked={createDraftEvent}
                  onChange={(e) => setCreateDraftEvent(e.target.checked)}
                />
                Also create an unpublished draft record in events
              </label>
            ) : null}

            <div className="flex flex-wrap items-center justify-end gap-2 pt-2 border-t border-[var(--border)]">
              <button
                type="button"
                className={BTN_SECONDARY}
                onClick={() => setPromoting(null)}
              >
                Cancel
              </button>
              <button
                type="button"
                className={BTN_PRIMARY}
                disabled={promoBusy || !targetIssueId}
                onClick={() => void confirmPromote()}
              >
                <Send size={14} />
                {promoBusy ? 'Promoting…' : 'Promote'}
              </button>
              <button
                type="button"
                className={BTN_SECONDARY}
                onClick={() => {
                  const id = targetIssueId;
                  setPromoting(null);
                  if (id) onOpenIssue(id);
                }}
              >
                Open issue
              </button>
            </div>
          </div>
        </div>
      ) : null}
    </div>
  );
}

export function SyncHealthTab({ onUpdated }: { onUpdated: (count: number) => void }) {
  const [data, setData] = useState<AdminSyncHealthResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [retrying, setRetrying] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const load = async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await adminApi.getSyncHealth();
      setData(res);
      onUpdated((res.counts.pending_sync || 0) + (res.counts.sync_failed || 0));
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load sync health.');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void load();
  }, []);

  const handleRetry = async () => {
    setRetrying(true);
    setError(null);
    setNotice(null);
    try {
      const res = await adminApi.retrySync();
      setNotice(
        `Processed ${res.processed}: ${res.succeeded} synced, ${res.rescheduled} rescheduled, ${res.failed} failed.`,
      );
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Retry failed.');
    } finally {
      setRetrying(false);
    }
  };

  const counts = data?.counts;

  return (
    <div className="grid gap-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="grid gap-1">
          <h1 className="m-0 text-[1.5rem] font-bold">Sync health</h1>
          <p className="m-0 text-[0.9rem] text-[var(--ink-muted)]">
            Monitor double opt-in confirmation and Resend audience sync retries.
          </p>
        </div>

        <button
          type="button"
          className={BTN_PRIMARY}
          disabled={retrying}
          onClick={() => void handleRetry()}
        >
          <RefreshCw size={15} />
          {retrying ? 'Retrying…' : 'Retry pending syncs'}
        </button>
      </div>

      {notice ? (
        <div
          role="status"
          className="rounded-[0.6rem] border border-[var(--accent-strong)]/40 bg-[var(--secondary)] px-4 py-2.5 text-[0.88rem]"
        >
          {notice}
        </div>
      ) : null}

      {error ? (
        <div
          role="alert"
          className="rounded-[0.6rem] border border-[var(--danger)] px-4 py-2.5 text-[0.88rem] text-[var(--danger)]"
        >
          {error}
        </div>
      ) : null}

      {loading && !data ? (
        <p className="text-[0.9rem] text-[var(--ink-muted)]">Loading subscriber sync status…</p>
      ) : counts ? (
        <>
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
            {[
              { label: 'Active', value: counts.active, tone: 'good' as const },
              { label: 'Pending confirm', value: counts.pending_confirm, tone: 'neutral' as const },
              { label: 'Pending sync', value: counts.pending_sync, tone: 'warn' as const },
              { label: 'Sync failed', value: counts.sync_failed, tone: 'danger' as const },
            ].map((card) => (
              <div
                key={card.label}
                className="rounded-[0.7rem] border border-[var(--border)] bg-[var(--surface)] p-4 grid gap-1"
              >
                <span className="text-[0.82rem] font-semibold text-[var(--ink-muted)]">
                  {card.label}
                </span>
                <span
                  className={`text-[1.75rem] font-bold tabular-nums leading-none ${
                    card.tone === 'danger' && card.value > 0
                      ? 'text-[var(--danger)]'
                      : card.tone === 'good'
                        ? 'text-[var(--accent-strong)]'
                        : 'text-[var(--ink)]'
                  }`}
                >
                  {card.value}
                </span>
              </div>
            ))}
          </div>

          <div className="rounded-[0.75rem] border border-[var(--border)] bg-[var(--surface)] overflow-x-auto">
            {data.rows.length === 0 ? (
              <p className="m-0 p-6 text-center text-[0.9rem] text-[var(--ink-muted)]">
                All confirmed subscribers are synced with Resend.
              </p>
            ) : (
              <table className="w-full text-left border-collapse text-[0.86rem]">
                <thead>
                  <tr className="border-b border-[var(--border)] bg-[var(--secondary)]">
                    <th className="py-2.5 px-3 font-semibold">Email</th>
                    <th className="py-2.5 px-3 font-semibold">Status</th>
                    <th className="py-2.5 px-3 font-semibold">Attempts</th>
                    <th className="py-2.5 px-3 font-semibold">Next retry</th>
                    <th className="py-2.5 px-3 font-semibold">Last error</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[var(--border)]">
                  {data.rows.map((row) => (
                    <tr key={row.id}>
                      <td className="py-2.5 px-3 font-medium">{row.email}</td>
                      <td className="py-2.5 px-3">
                        <StatusPill tone={row.status === 'sync_failed' ? 'danger' : 'warn'}>
                          {row.status}
                        </StatusPill>
                      </td>
                      <td className="py-2.5 px-3 tabular-nums">{row.syncAttempts}</td>
                      <td className="py-2.5 px-3 tabular-nums whitespace-nowrap text-[var(--ink-muted)]">
                        {formatShortTimestamp(row.nextSyncAt)}
                      </td>
                      <td className="py-2.5 px-3 text-[var(--danger)] max-w-[280px] truncate" title={row.lastSyncError}>
                        {row.lastSyncError || '—'}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        </>
      ) : null}
    </div>
  );
}

export function SettingsTab() {
  const [form, setForm] = useState<AdminSettings | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [savedNotice, setSavedNotice] = useState<string | null>(null);

  useEffect(() => {
    adminApi
      .getSettings()
      .then((res) => setForm(res))
      .catch((err) => setError(err instanceof Error ? err.message : 'Failed to load settings.'))
      .finally(() => setLoading(false));
  }, []);

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form) return;
    setSaving(true);
    setError(null);
    setSavedNotice(null);
    try {
      const updated = await adminApi.patchSettings(form);
      setForm(updated);
      setSavedNotice('Settings saved and SSR cache invalidated.');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save settings.');
    } finally {
      setSaving(false);
    }
  };

  if (loading) {
    return <p className="text-[0.9rem] text-[var(--ink-muted)]">Loading settings…</p>;
  }
  if (!form) {
    return (
      <div role="alert" className="text-[var(--danger)] text-[0.9rem]">
        {error || 'Settings unavailable.'}
      </div>
    );
  }

  return (
    <form onSubmit={handleSave} className="grid gap-5 max-w-[44rem]">
      <div className="grid gap-1">
        <h1 className="m-0 text-[1.5rem] font-bold">Newsletter settings</h1>
        <p className="m-0 text-[0.9rem] text-[var(--ink-muted)]">
          Changes take effect immediately across the website, SubscribeWell, and outgoing emails.
        </p>
      </div>

      {savedNotice ? (
        <div
          role="status"
          className="rounded-[0.6rem] border border-[var(--accent-strong)]/40 bg-[var(--secondary)] px-4 py-2.5 text-[0.88rem]"
        >
          {savedNotice}
        </div>
      ) : null}

      {error ? (
        <div
          role="alert"
          className="rounded-[0.6rem] border border-[var(--danger)] px-4 py-2.5 text-[0.88rem] text-[var(--danger)]"
        >
          {error}
        </div>
      ) : null}

      <div className="rounded-[0.75rem] border border-[var(--border)] bg-[var(--surface)] p-5 grid gap-4">
        <div>
          <label className={LABEL_CLS} htmlFor="set-cadence">
            Cadence adjective
          </label>
          <input
            id="set-cadence"
            type="text"
            className={INPUT_CLS}
            value={form.cadenceAdjective}
            maxLength={40}
            required
            onChange={(e) => setForm({ ...form, cadenceAdjective: e.target.value })}
          />
        </div>

        <div>
          <label className={LABEL_CLS} htmlFor="set-schedule">
            Schedule sentence
          </label>
          <input
            id="set-schedule"
            type="text"
            className={INPUT_CLS}
            value={form.scheduleSentence}
            maxLength={180}
            required
            onChange={(e) => setForm({ ...form, scheduleSentence: e.target.value })}
          />
        </div>

        <div>
          <label className={LABEL_CLS} htmlFor="set-location">
            Sender location
          </label>
          <input
            id="set-location"
            type="text"
            className={INPUT_CLS}
            value={form.senderLocation}
            maxLength={120}
            onChange={(e) => setForm({ ...form, senderLocation: e.target.value })}
          />
        </div>

        <div className="grid sm:grid-cols-2 gap-4">
          <div>
            <label className={LABEL_CLS} htmlFor="set-replyto">
              Reply-to email
            </label>
            <input
              id="set-replyto"
              type="email"
              className={INPUT_CLS}
              value={form.replyToEmail}
              onChange={(e) => setForm({ ...form, replyToEmail: e.target.value })}
            />
          </div>
          <div>
            <label className={LABEL_CLS} htmlFor="set-notice">
              Consent notice version
            </label>
            <input
              id="set-notice"
              type="text"
              className={`${INPUT_CLS} tabular-nums`}
              value={form.noticeVersion}
              maxLength={32}
              required
              onChange={(e) => setForm({ ...form, noticeVersion: e.target.value })}
            />
          </div>
        </div>

        <div className="pt-2">
          <button type="submit" className={BTN_PRIMARY} disabled={saving}>
            {saving ? 'Saving…' : 'Save settings'}
          </button>
        </div>
      </div>

      {/* Live copy preview */}
      <div className="rounded-[0.75rem] border border-[var(--border)] bg-[var(--secondary)] p-5 grid gap-3">
        <h2 className="m-0 text-[1.05rem] font-bold">Live copy preview</h2>
        <div className="grid gap-1 text-[0.9rem]">
          <p className="m-0 font-semibold text-[var(--ink)]">SubscribeWell helper</p>
          <p className="m-0 text-[var(--ink-muted)]">
            {form.scheduleSentence} Sent from newsletter@webdavao.org. We never sell or share your
            address (processed via Resend).
          </p>
        </div>
        <div className="grid gap-1 text-[0.9rem] pt-2 border-t border-[var(--border)]">
          <p className="m-0 font-semibold text-[var(--ink)]">WelcomeEmail &amp; hero blurb</p>
          <p className="m-0 text-[var(--ink-muted)]">
            Our <strong className="text-[var(--ink)]">{form.cadenceAdjective || 'weekly'}</strong>{' '}
            dispatch from {form.senderLocation || 'Davao City, Philippines'}. Replies go to{' '}
            {form.replyToEmail || 'hello@webdavao.org'}.
          </p>
        </div>
      </div>
    </form>
  );
}
