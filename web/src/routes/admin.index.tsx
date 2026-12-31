import { useEffect, useMemo, useState } from 'react';
import { createFileRoute, Link } from '@tanstack/react-router';
import { ArrowRight, ExternalLink } from 'lucide-react';
import { adminApi, type AdminSyncHealthResponse } from '@/lib/adminApi';
import { formatShortTimestamp, StatusPill } from '@/components/admin/adminUi';
import { useAdminWorkspace } from '@/components/admin/AdminWorkspaceContext';

export const Route = createFileRoute('/admin/')({
  head: () => ({
    meta: [
      { title: 'Admin · webDavao' },
      { name: 'robots', content: 'noindex,nofollow' },
    ],
  }),
  component: AdminOverviewPage,
});

function AdminOverviewPage() {
  const { auth, issues, issuesLoading, issuesError, setSyncBadge } = useAdminWorkspace();
  const [newSubmissionsCount, setNewSubmissionsCount] = useState<number | null>(null);
  const [submissionsError, setSubmissionsError] = useState<string | null>(null);
  const [syncCounts, setSyncCounts] = useState<AdminSyncHealthResponse['counts'] | null>(null);
  const [syncError, setSyncError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;

    adminApi
      .listSubmissions({ status: 'new' })
      .then((res) => {
        if (!active) return;
        setNewSubmissionsCount(res.items.length);
        setSubmissionsError(null);
      })
      .catch((err) => {
        if (!active) return;
        setSubmissionsError(
          err instanceof Error ? err.message : 'Unable to load submissions count.',
        );
      });

    adminApi
      .getSyncHealth()
      .then((res) => {
        if (!active) return;
        setSyncCounts(res.counts);
        setSyncError(null);
        setSyncBadge((res.counts.pending_sync || 0) + (res.counts.sync_failed || 0));
      })
      .catch((err) => {
        if (!active) return;
        setSyncError(err instanceof Error ? err.message : 'Unable to load subscriber counts.');
      });

    return () => {
      active = false;
    };
  }, [setSyncBadge]);

  const { totalCount, draftCount, sentCount, recentDrafts } = useMemo(() => {
    const drafts = issues
      .filter((i) => i.status === 'draft')
      .slice()
      .sort((a, b) => {
        const tA = new Date(a.updatedAt || 0).getTime();
        const tB = new Date(b.updatedAt || 0).getTime();
        return tB - tA;
      });
    const sent = issues.filter((i) => i.sendState === 'sent').length;
    return {
      totalCount: issues.length,
      draftCount: drafts.length,
      sentCount: sent,
      recentDrafts: drafts.slice(0, 5),
    };
  }, [issues]);

  const latestDraft = recentDrafts[0] ?? null;
  const syncAttentionCount = syncCounts
    ? (syncCounts.pending_sync || 0) + (syncCounts.sync_failed || 0)
    : 0;

  return (
    <div className="grid gap-6">
      <div className="grid gap-1">
        <h1 className="m-0 text-[1.5rem] font-bold">Admin</h1>
        <p className="m-0 text-[0.9rem] text-[var(--ink-muted)]">
          Manage the newsletter, incoming submissions, subscribers, and site settings.
        </p>
      </div>

      {!auth.resendConfigured || !auth.audienceConfigured ? (
        <div
          role="status"
          className="rounded-[0.65rem] border border-[var(--gold-warm)] bg-[var(--surface)] px-4 py-2.5 text-[0.86rem] text-[var(--ink)]"
        >
          Email delivery is not fully configured:{' '}
          {[
            !auth.resendConfigured ? 'RESEND_API_KEY' : null,
            !auth.audienceConfigured ? 'RESEND_AUDIENCE_ID' : null,
          ]
            .filter(Boolean)
            .join(' and ')}{' '}
          missing. Broadcast sending and audience sync retries are unavailable until set.
        </div>
      ) : null}

      {issuesError ? (
        <div
          role="alert"
          className="rounded-[0.6rem] border border-[var(--danger)] px-4 py-2.5 text-[0.88rem] text-[var(--danger)]"
        >
          {issuesError}
        </div>
      ) : null}

      <section
        aria-label="Summary"
        className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4"
      >
        {/* Newsletter */}
        <article className="rounded-[0.85rem] border border-[var(--border)] bg-[var(--surface)] p-5 flex flex-col justify-between gap-4 min-w-0">
          <div className="grid gap-2">
            <h2 className="m-0 text-[1.05rem] font-bold">Newsletter</h2>
            <p className="m-0 text-[1.9rem] font-bold tabular-nums leading-none text-[var(--ink)]">
              {issuesLoading && issues.length === 0 ? '—' : totalCount}
            </p>
            <p className="m-0 text-[0.86rem] text-[var(--ink-muted)] tabular-nums">
              {issuesLoading && issues.length === 0
                ? 'Loading issues…'
                : `${draftCount} draft · ${sentCount} sent`}
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-x-4 gap-y-1.5 pt-3 border-t border-[var(--border)] text-[0.86rem] font-semibold">
            <Link to="/admin/newsletter" className="inline-flex items-center gap-1">
              <span>Manage issues</span>
              <ArrowRight size={14} aria-hidden="true" />
            </Link>
            {latestDraft ? (
              <Link
                to="/admin/newsletter"
                search={{ issue: latestDraft.id }}
                className="text-[var(--ink-muted)] hover:text-[var(--ink)]"
              >
                Open latest draft
              </Link>
            ) : null}
          </div>
        </article>

        {/* Submissions */}
        <article className="rounded-[0.85rem] border border-[var(--border)] bg-[var(--surface)] p-5 flex flex-col justify-between gap-4 min-w-0">
          <div className="grid gap-2">
            <h2 className="m-0 text-[1.05rem] font-bold">Submissions</h2>
            <p className="m-0 text-[1.9rem] font-bold tabular-nums leading-none text-[var(--ink)]">
              {submissionsError ? '—' : (newSubmissionsCount ?? '—')}
            </p>
            <p className="m-0 text-[0.86rem] text-[var(--ink-muted)]">
              {submissionsError
                ? submissionsError
                : newSubmissionsCount === null
                  ? 'Checking inbox…'
                  : newSubmissionsCount === 0
                    ? 'No new items waiting'
                    : newSubmissionsCount === 1
                      ? '1 new item waiting for review'
                      : `${newSubmissionsCount} new items waiting for review`}
            </p>
          </div>
          <div className="pt-3 border-t border-[var(--border)] text-[0.86rem] font-semibold">
            <Link to="/admin/submissions" className="inline-flex items-center gap-1">
              <span>Review submissions</span>
              <ArrowRight size={14} aria-hidden="true" />
            </Link>
          </div>
        </article>

        {/* Subscribers */}
        <article className="rounded-[0.85rem] border border-[var(--border)] bg-[var(--surface)] p-5 flex flex-col justify-between gap-4 min-w-0">
          <div className="grid gap-2">
            <h2 className="m-0 text-[1.05rem] font-bold">Subscribers</h2>
            <p className="m-0 text-[1.9rem] font-bold tabular-nums leading-none text-[var(--ink)]">
              {syncError ? '—' : (syncCounts?.active ?? '—')}
            </p>
            <p
              className={`m-0 text-[0.86rem] tabular-nums ${
                syncAttentionCount > 0 ? 'text-[var(--danger)] font-medium' : 'text-[var(--ink-muted)]'
              }`}
            >
              {syncError
                ? syncError
                : !syncCounts
                  ? 'Loading sync status…'
                  : syncAttentionCount > 0
                    ? `${syncCounts.pending_sync || 0} pending sync · ${syncCounts.sync_failed || 0} failed`
                    : 'All confirmed subscribers synced'}
            </p>
          </div>
          <div className="pt-3 border-t border-[var(--border)] text-[0.86rem] font-semibold">
            <Link to="/admin/subscribers" className="inline-flex items-center gap-1">
              <span>View sync health</span>
              <ArrowRight size={14} aria-hidden="true" />
            </Link>
          </div>
        </article>

        {/* Events */}
        <article className="rounded-[0.85rem] border border-[var(--border)] bg-[var(--surface)] p-5 flex flex-col justify-between gap-4 min-w-0">
          <div className="grid gap-2">
            <h2 className="m-0 text-[1.05rem] font-bold">Events</h2>
            <p className="m-0 text-[0.95rem] font-semibold leading-snug text-[var(--ink)] pt-1">
              Managed in PocketBase Admin for now
            </p>
            <p className="m-0 text-[0.86rem] text-[var(--ink-muted)]">
              Create, update, and publish community events directly in PocketBase.
            </p>
          </div>
          <div className="pt-3 border-t border-[var(--border)] text-[0.86rem] font-semibold">
            <a
              href="/_/"
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1"
            >
              <span>Manage events</span>
              <ExternalLink size={13} aria-hidden="true" />
            </a>
          </div>
        </article>
      </section>

      {/* Recent drafts */}
      <section aria-labelledby="recent-drafts-heading" className="grid gap-3 pt-2 border-t border-[var(--border)]">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 id="recent-drafts-heading" className="m-0 text-[1.2rem] font-bold">
            Recent drafts
          </h2>
          <Link to="/admin/newsletter" className="text-[0.86rem] font-semibold">
            All issues
          </Link>
        </div>

        {issuesLoading && issues.length === 0 ? (
          <p className="m-0 text-[0.9rem] text-[var(--ink-muted)]">Loading drafts…</p>
        ) : recentDrafts.length === 0 ? (
          <div className="rounded-[0.85rem] border border-[var(--border)] bg-[var(--surface)] p-5 text-[0.9rem] text-[var(--ink-muted)] flex flex-wrap items-center justify-between gap-3">
            <span>No draft issues right now.</span>
            <Link to="/admin/newsletter" className="font-semibold">
              Open newsletter
            </Link>
          </div>
        ) : (
          <div className="rounded-[0.85rem] border border-[var(--border)] bg-[var(--surface)] divide-y divide-[var(--border)]">
            {recentDrafts.map((draft) => (
              <div
                key={draft.id}
                className="px-4 py-3.5 flex flex-wrap items-center justify-between gap-3"
              >
                <div className="flex items-start gap-3 min-w-0">
                  <span className="font-bold tabular-nums text-[0.9rem] text-[var(--ink-muted)] pt-0.5 shrink-0">
                    #{String(draft.issueNumber).padStart(2, '0')}
                  </span>
                  <div className="grid gap-0.5 min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <Link
                        to="/admin/newsletter"
                        search={{ issue: draft.id }}
                        className="font-semibold text-[var(--ink)] hover:text-[var(--accent-strong)]"
                      >
                        {draft.title}
                      </Link>
                      {draft.isSample ? <StatusPill tone="warn">Sample</StatusPill> : null}
                      {draft.sendState === 'needs_reconciliation' ? (
                        <StatusPill tone="danger">needs reconciliation</StatusPill>
                      ) : draft.sendState === 'scheduled' ? (
                        <StatusPill tone="warn">scheduled</StatusPill>
                      ) : null}
                    </div>
                    <div className="text-[0.8rem] text-[var(--ink-muted)] tabular-nums">
                      {draft.blocksCount} blk · {draft.eventsCount} ev · {draft.projectsCount} proj
                    </div>
                  </div>
                </div>
                <div className="flex items-center gap-3 text-[0.82rem] text-[var(--ink-muted)] tabular-nums shrink-0">
                  <span>{formatShortTimestamp(draft.updatedAt)}</span>
                  <Link
                    to="/admin/newsletter"
                    search={{ issue: draft.id }}
                    className="font-semibold"
                  >
                    Edit
                  </Link>
                </div>
              </div>
            ))}
          </div>
        )}
      </section>

      {/* Quick links */}
      <section aria-label="Shortcuts" className="pt-2 border-t border-[var(--border)] flex flex-wrap items-center gap-x-5 gap-y-2 text-[0.88rem]">
        <span className="text-[var(--ink-muted)]">Quick links:</span>
        <Link to="/admin/newsletter" className="font-semibold">
          Newsletter issues
        </Link>
        <Link to="/admin/submissions" className="font-semibold">
          Submissions
        </Link>
        <Link to="/admin/subscribers" className="font-semibold">
          Subscribers
        </Link>
        <Link to="/admin/settings" className="font-semibold">
          Site settings
        </Link>
        <a
          href="/_/"
          target="_blank"
          rel="noreferrer"
          className="inline-flex items-center gap-1 font-semibold"
        >
          <span>PocketBase Admin</span>
          <ExternalLink size={12} aria-hidden="true" />
        </a>
      </section>
    </div>
  );
}
