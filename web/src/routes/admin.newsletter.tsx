import { useState } from 'react';
import { createFileRoute, Link } from '@tanstack/react-router';
import { Plus } from 'lucide-react';
import { adminApi } from '@/lib/adminApi';
import {
  BTN_PRIMARY,
  formatShortTimestamp,
  StatusPill,
} from '@/components/admin/adminUi';
import { IssueEditorView } from '@/components/admin/IssueEditorView';
import { useAdminWorkspace } from '@/components/admin/AdminWorkspaceContext';

export const Route = createFileRoute('/admin/newsletter')({
  validateSearch: (search: Record<string, unknown>): { issue?: string } => ({
    issue:
      typeof search.issue === 'string' && search.issue.trim()
        ? search.issue.trim()
        : undefined,
  }),
  head: () => ({
    meta: [
      { title: 'Newsletter · webDavao Admin' },
      { name: 'robots', content: 'noindex,nofollow' },
    ],
  }),
  component: AdminNewsletterPage,
});

function AdminNewsletterPage() {
  const { issue: editingIssueId } = Route.useSearch();
  const navigate = Route.useNavigate();
  const { auth, issues, issuesLoading, issuesError, loadIssues } = useAdminWorkspace();

  const [creating, setCreating] = useState(false);
  const [createError, setCreateError] = useState<string | null>(null);

  const openIssue = (id: string) => {
    void navigate({ to: '/admin/newsletter', search: { issue: id } });
  };

  const handleCreateDraft = async () => {
    setCreating(true);
    setCreateError(null);
    try {
      const created = await adminApi.createIssue();
      await loadIssues();
      openIssue(created.id);
    } catch (err) {
      setCreateError(err instanceof Error ? err.message : 'Could not create draft.');
    } finally {
      setCreating(false);
    }
  };

  if (editingIssueId) {
    return (
      <IssueEditorView
        issueId={editingIssueId}
        resendConfigured={auth.resendConfigured}
        audienceConfigured={auth.audienceConfigured}
        replyTo={auth.replyTo}
        onBack={() => {
          void navigate({ to: '/admin/newsletter', search: {} });
        }}
        onIssueUpdated={() => {
          void loadIssues();
        }}
      />
    );
  }

  const displayError = createError || issuesError;

  return (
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

      {displayError ? (
        <div
          role="alert"
          className="rounded-[0.6rem] border border-[var(--danger)] px-4 py-2.5 text-[0.88rem] text-[var(--danger)]"
        >
          {displayError}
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
              disabled={creating}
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
                  onClick={() => openIssue(issue.id)}
                >
                  <td className="py-3 px-3 font-bold tabular-nums text-[var(--ink)]">
                    {String(issue.issueNumber).padStart(2, '0')}
                  </td>
                  <td className="py-3 px-3 min-w-[220px]">
                    <Link
                      to="/admin/newsletter"
                      search={{ issue: issue.id }}
                      onClick={(e) => e.stopPropagation()}
                      className="font-semibold text-[var(--ink)] hover:text-[var(--accent-strong)] underline decoration-transparent hover:decoration-current"
                    >
                      {issue.title}
                    </Link>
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
                    <div className="grid gap-0.5 justify-items-start">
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
                      {issue.sendState === 'scheduled' && issue.scheduledFor ? (
                        <span className="text-[0.74rem] text-[var(--ink-muted)] tabular-nums whitespace-nowrap">
                          {formatShortTimestamp(issue.scheduledFor)}
                        </span>
                      ) : issue.sendState === 'sent' && issue.sentAt ? (
                        <span className="text-[0.74rem] text-[var(--ink-muted)] tabular-nums whitespace-nowrap">
                          {formatShortTimestamp(issue.sentAt)}
                        </span>
                      ) : null}
                    </div>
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
  );
}
