import { useEffect, useMemo, useRef, useState } from 'react';
import { Pencil, Plus, RefreshCw, Search, Send } from 'lucide-react';
import {
  adminApi,
  type AdminIssueListItem,
  type AdminSettings,
  type AdminSubmission,
  type AdminSubscribersResponse,
} from '@/lib/adminApi';
import {
  BTN_PRIMARY,
  BTN_SECONDARY,
  formatShortTimestamp,
  INPUT_CLS,
  LABEL_CLS,
  SELECT_CLS,
  StatusPill,
  TEXTAREA_CLS,
} from './adminUi';

const SUBMISSION_STATUS_FILTERS = ['new', 'reviewed', 'featured', 'archived', 'all'] as const;

const SUBMISSION_SOURCE_FILTERS = [
  { id: 'all', label: 'All' },
  { id: 'community', label: 'Community' },
  { id: 'editor', label: 'Mine' },
] as const;

const SUBSCRIBER_STATUS_FILTERS = [
  { id: 'attention', label: 'Needs attention' },
  { id: 'all', label: 'All' },
  { id: 'active', label: 'Active' },
  { id: 'pending_confirm', label: 'Pending confirm' },
  { id: 'pending_sync', label: 'Pending sync' },
  { id: 'sync_failed', label: 'Sync failed' },
  { id: 'unsubscribed', label: 'Unsubscribed' },
] as const;

type PromoteTarget = 'linkCard' | 'callout' | 'event' | 'project';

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
  const [sourceFilter, setSourceFilter] = useState<string>('all');
  const [kindFilter, setKindFilter] = useState<string>('all');
  const [items, setItems] = useState<AdminSubmission[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [saveLinkOpen, setSaveLinkOpen] = useState(false);
  const [saveLinkBusy, setSaveLinkBusy] = useState(false);
  const [saveLinkError, setSaveLinkError] = useState<string | null>(null);
  const [saveLinkForm, setSaveLinkForm] = useState<{
    url: string;
    kind: 'link' | 'project' | 'event' | 'idea';
    title: string;
    description: string;
    whenLabel: string;
    locationLabel: string;
  }>({
    url: '',
    kind: 'link',
    title: '',
    description: '',
    whenLabel: '',
    locationLabel: '',
  });
  const [promoting, setPromoting] = useState<AdminSubmission | null>(null);
  const [createdDrafts, setCreatedDrafts] = useState<AdminIssueListItem[]>([]);
  const [creatingDraft, setCreatingDraft] = useState(false);
  const [targetIssueId, setTargetIssueId] = useState<string>('');
  const [targetType, setTargetType] = useState<PromoteTarget>('linkCard');
  const [createDraftEvent, setCreateDraftEvent] = useState(false);
  const [promoBusy, setPromoBusy] = useState(false);
  const [promoError, setPromoError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [promotedIssueId, setPromotedIssueId] = useState<string | null>(null);
  const [rowBusyId, setRowBusyId] = useState<string | null>(null);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editDraft, setEditDraft] = useState<{
    title: string;
    description: string;
    whenLabel: string;
    locationLabel: string;
  }>({ title: '', description: '', whenLabel: '', locationLabel: '' });
  const reqIdRef = useRef(0);

  const availableIssues = useMemo(() => {
    const seen = new Set(issues.map((i) => i.id));
    const extras = createdDrafts.filter((d) => !seen.has(d.id));
    return [...extras, ...issues];
  }, [issues, createdDrafts]);

  const draftIssues = useMemo(
    () => availableIssues.filter((i) => i.status === 'draft'),
    [availableIssues],
  );

  const selectedIssue = useMemo(
    () => availableIssues.find((i) => i.id === targetIssueId) || null,
    [availableIssues, targetIssueId],
  );

  const load = async (
    nextStatus = statusFilter,
    nextKind = kindFilter,
    nextSource = sourceFilter,
  ) => {
    const reqId = ++reqIdRef.current;
    setLoading(true);
    setError(null);
    try {
      const res = await adminApi.listSubmissions({
        status: nextStatus,
        kind: nextKind,
        source: nextSource,
      });
      if (reqIdRef.current !== reqId) return;
      setItems(res.items);
    } catch (err) {
      if (reqIdRef.current !== reqId) return;
      setError(err instanceof Error ? err.message : 'Failed to load inbox items.');
    } finally {
      if (reqIdRef.current === reqId) {
        setLoading(false);
      }
    }
  };

  useEffect(() => {
    void load(statusFilter, kindFilter, sourceFilter);
  }, [statusFilter, kindFilter, sourceFilter]);

  useEffect(() => {
    if (!promoting && !saveLinkOpen) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return;
      if (promoting) setPromoting(null);
      if (saveLinkOpen) setSaveLinkOpen(false);
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [promoting, saveLinkOpen]);

  const openSaveLinkModal = () => {
    setSaveLinkError(null);
    setSaveLinkForm({
      url: '',
      kind: 'link',
      title: '',
      description: '',
      whenLabel: '',
      locationLabel: '',
    });
    setSaveLinkOpen(true);
  };

  const handleSaveLink = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaveLinkBusy(true);
    setSaveLinkError(null);
    try {
      const created = await adminApi.createSavedLink({
        url: saveLinkForm.url.trim(),
        kind: saveLinkForm.kind,
        title: saveLinkForm.title.trim(),
        description: saveLinkForm.description.trim(),
        whenLabel: saveLinkForm.kind === 'event' ? saveLinkForm.whenLabel.trim() : '',
        locationLabel: saveLinkForm.kind === 'event' ? saveLinkForm.locationLabel.trim() : '',
      });
      setSaveLinkOpen(false);
      setNotice(`Saved "${created.title}" to Inbox.`);
      const nextStatus = statusFilter !== 'new' && statusFilter !== 'all' ? 'new' : statusFilter;
      const nextSource = sourceFilter === 'community' ? 'editor' : sourceFilter;
      const nextKind = kindFilter !== 'all' && kindFilter !== created.kind ? 'all' : kindFilter;
      setStatusFilter(nextStatus);
      setSourceFilter(nextSource);
      setKindFilter(nextKind);
      await load(nextStatus, nextKind, nextSource);
    } catch (err) {
      setSaveLinkError(err instanceof Error ? err.message : 'Could not save link.');
    } finally {
      setSaveLinkBusy(false);
    }
  };

  const openPromote = (sub: AdminSubmission) => {
    const hasUrl = Boolean(sub.url?.trim());
    setPromoting(sub);
    setPromoError(null);
    setNotice(null);
    setPromotedIssueId(null);
    setTargetIssueId(draftIssues[0]?.id || '');
    if (sub.kind === 'event') {
      setTargetType('event');
    } else if (sub.kind === 'project') {
      setTargetType(hasUrl ? 'project' : 'callout');
    } else {
      setTargetType(hasUrl ? 'linkCard' : 'callout');
    }
    setCreateDraftEvent(false);
  };

  const handleCreateDraftForPromote = async () => {
    setCreatingDraft(true);
    setPromoError(null);
    try {
      const created = await adminApi.createIssue();
      const summary: AdminIssueListItem = {
        id: created.id,
        slug: created.slug,
        issueNumber: created.issueNumber,
        title: created.title,
        summary: created.summary,
        status: created.status,
        sendState: created.sendState,
        publishedAt: created.publishedAt,
        scheduledFor: created.scheduledFor,
        sentAt: created.sentAt,
        resendBroadcastId: created.resendBroadcastId,
        isSample: created.isSample,
        picksCount: 0,
        eventsCount: created.events.length,
        projectsCount: created.featuredProjectIds.length,
        blocksCount: created.document?.blocks?.length || 0,
        mediaCount: created.media.length,
        updatedAt: created.updatedAt,
      };
      setCreatedDrafts((prev) => [summary, ...prev]);
      setTargetIssueId(summary.id);
      onPromoted?.();
    } catch (err) {
      setPromoError(err instanceof Error ? err.message : 'Could not create draft issue.');
    } finally {
      setCreatingDraft(false);
    }
  };

  const confirmPromote = async () => {
    if (!promoting || !targetIssueId) return;
    setPromoBusy(true);
    setPromoError(null);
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
      setPromoError(err instanceof Error ? err.message : 'Promotion failed.');
    } finally {
      setPromoBusy(false);
    }
  };

  const updateStatus = async (
    sub: AdminSubmission,
    nextStatus: 'new' | 'reviewed' | 'featured' | 'archived',
  ) => {
    setRowBusyId(sub.id);
    setError(null);
    setNotice(null);
    try {
      await adminApi.updateSubmission(sub.id, { status: nextStatus });
      setNotice(`Marked "${sub.title}" as ${nextStatus}.`);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not update submission status.');
    } finally {
      setRowBusyId(null);
    }
  };

  const startEdit = (sub: AdminSubmission) => {
    setEditingId(sub.id);
    setError(null);
    setEditDraft({
      title: sub.title,
      description: sub.description,
      whenLabel: sub.whenLabel || '',
      locationLabel: sub.locationLabel || '',
    });
  };

  const saveEdit = async (sub: AdminSubmission) => {
    setRowBusyId(sub.id);
    setError(null);
    setNotice(null);
    try {
      const updated = await adminApi.updateSubmission(sub.id, {
        title: editDraft.title,
        description: editDraft.description,
        whenLabel: editDraft.whenLabel,
        locationLabel: editDraft.locationLabel,
      });
      setItems((prev) => prev.map((it) => (it.id === updated.id ? updated : it)));
      setEditingId(null);
      setNotice(`Updated "${updated.title}".`);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not save submission edits.');
    } finally {
      setRowBusyId(null);
    }
  };

  const promotingHasUrl = Boolean(promoting?.url?.trim());

  return (
    <div className="grid gap-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="grid gap-1">
          <h1 className="m-0 text-[1.5rem] font-bold">Inbox</h1>
          <p className="m-0 text-[0.9rem] text-[var(--ink-muted)]">
            Community tips and your own saved links, ready to promote into any issue.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <select
            className={SELECT_CLS}
            aria-label="Filter inbox by kind"
            value={kindFilter}
            onChange={(e) => setKindFilter(e.target.value)}
          >
            <option value="all">All kinds</option>
            <option value="link">Links</option>
            <option value="project">Projects</option>
            <option value="event">Events</option>
            <option value="idea">Ideas</option>
          </select>

          <button type="button" className={BTN_PRIMARY} onClick={openSaveLinkModal}>
            <Plus size={15} />
            Save link
          </button>
        </div>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3">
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

        <div className="flex flex-wrap gap-1.5" role="tablist" aria-label="Filter by source">
          {SUBMISSION_SOURCE_FILTERS.map((src) => {
            const active = sourceFilter === src.id;
            return (
              <button
                key={src.id}
                type="button"
                role="tab"
                aria-selected={active}
                onClick={() => setSourceFilter(src.id)}
                className={`px-2.5 py-1 rounded-full border text-[0.78rem] font-semibold cursor-pointer ${
                  active
                    ? 'bg-[var(--secondary)] text-[var(--accent-strong)] border-[var(--accent-strong)]'
                    : 'bg-[var(--surface)] text-[var(--ink-muted)] border-[var(--border)] hover:text-[var(--ink)]'
                }`}
              >
                {src.label}
              </button>
            );
          })}
        </div>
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
          {items.map((sub) => {
            const isEditing = editingId === sub.id;
            const isBusy = rowBusyId === sub.id;
            return (
              <article key={sub.id} className="p-4 grid gap-2.5">
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div className="grid gap-1 min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <StatusPill>{sub.kind}</StatusPill>
                      <StatusPill tone={sub.source === 'editor' ? 'good' : 'neutral'}>
                        {sub.source === 'editor' ? 'Mine' : 'Community'}
                      </StatusPill>
                      <StatusPill tone={sub.status === 'featured' ? 'good' : 'neutral'}>
                        {sub.status}
                      </StatusPill>
                      <span className="text-[0.78rem] text-[var(--ink-muted)] tabular-nums">
                        {formatShortTimestamp(sub.createdAt)}
                      </span>
                    </div>
                    {!isEditing ? (
                      <h2 className="m-0 text-[1.05rem] font-bold">{sub.title}</h2>
                    ) : null}
                  </div>
                  <div className="flex flex-wrap items-center gap-2">
                    {sub.status === 'new' ? (
                      <button
                        type="button"
                        className={BTN_SECONDARY}
                        disabled={isBusy}
                        onClick={() => void updateStatus(sub, 'reviewed')}
                      >
                        Mark reviewed
                      </button>
                    ) : null}
                    {sub.status !== 'archived' ? (
                      <button
                        type="button"
                        className={BTN_SECONDARY}
                        disabled={isBusy}
                        onClick={() => void updateStatus(sub, 'archived')}
                      >
                        Archive
                      </button>
                    ) : null}
                    {sub.status !== 'new' ? (
                      <button
                        type="button"
                        className={BTN_SECONDARY}
                        disabled={isBusy}
                        onClick={() => void updateStatus(sub, 'new')}
                      >
                        Reopen
                      </button>
                    ) : null}
                    <button
                      type="button"
                      className={BTN_SECONDARY}
                      disabled={isBusy}
                      onClick={() => (isEditing ? setEditingId(null) : startEdit(sub))}
                    >
                      <Pencil size={13} />
                      {isEditing ? 'Cancel edit' : 'Edit'}
                    </button>
                    <button
                      type="button"
                      className={BTN_SECONDARY}
                      disabled={Boolean(sub.promotedRef)}
                      title={sub.promotedRef ? `Already promoted (${sub.promotedRef})` : undefined}
                      onClick={() => openPromote(sub)}
                    >
                      {sub.promotedRef ? 'Promoted' : 'Promote to draft…'}
                    </button>
                  </div>
                </div>

                {isEditing ? (
                  <div className="rounded-[0.6rem] border border-[var(--border)] bg-[var(--secondary)] p-3 grid gap-2.5">
                    <div>
                      <label className={LABEL_CLS} htmlFor={`edit-sub-title-${sub.id}`}>
                        Title
                      </label>
                      <input
                        id={`edit-sub-title-${sub.id}`}
                        type="text"
                        className={INPUT_CLS}
                        value={editDraft.title}
                        onChange={(e) => setEditDraft({ ...editDraft, title: e.target.value })}
                      />
                    </div>
                    <div className="grid sm:grid-cols-2 gap-2.5">
                      <div>
                        <label className={LABEL_CLS} htmlFor={`edit-sub-when-${sub.id}`}>
                          When
                        </label>
                        <input
                          id={`edit-sub-when-${sub.id}`}
                          type="text"
                          className={INPUT_CLS}
                          value={editDraft.whenLabel}
                          onChange={(e) => setEditDraft({ ...editDraft, whenLabel: e.target.value })}
                        />
                      </div>
                      <div>
                        <label className={LABEL_CLS} htmlFor={`edit-sub-loc-${sub.id}`}>
                          Location
                        </label>
                        <input
                          id={`edit-sub-loc-${sub.id}`}
                          type="text"
                          className={INPUT_CLS}
                          value={editDraft.locationLabel}
                          onChange={(e) =>
                            setEditDraft({ ...editDraft, locationLabel: e.target.value })
                          }
                        />
                      </div>
                    </div>
                    <div>
                      <label className={LABEL_CLS} htmlFor={`edit-sub-desc-${sub.id}`}>
                        Description
                      </label>
                      <textarea
                        id={`edit-sub-desc-${sub.id}`}
                        rows={3}
                        className={TEXTAREA_CLS}
                        value={editDraft.description}
                        onChange={(e) =>
                          setEditDraft({ ...editDraft, description: e.target.value })
                        }
                      />
                    </div>
                    <div className="flex justify-end gap-2">
                      <button
                        type="button"
                        className={BTN_SECONDARY}
                        onClick={() => setEditingId(null)}
                      >
                        Cancel
                      </button>
                      <button
                        type="button"
                        className={BTN_PRIMARY}
                        disabled={isBusy}
                        onClick={() => void saveEdit(sub)}
                      >
                        {isBusy ? 'Saving…' : 'Save changes'}
                      </button>
                    </div>
                  </div>
                ) : sub.description ? (
                  <p className="m-0 text-[0.9rem] text-[var(--ink-muted)]">{sub.description}</p>
                ) : null}

                <div className="flex flex-wrap gap-x-4 gap-y-1 text-[0.82rem] text-[var(--ink-muted)]">
                  {sub.url ? (
                    <a href={sub.url} target="_blank" rel="noreferrer">
                      {sub.url}
                    </a>
                  ) : null}
                  {sub.locationLabel ? <span>{sub.locationLabel}</span> : null}
                  {sub.whenLabel ? <span>{sub.whenLabel}</span> : null}
                  {sub.submitterName ? <span>By {sub.submitterName}</span> : null}
                  {sub.submitterEmail ? (
                    <a href={`mailto:${sub.submitterEmail}`}>{sub.submitterEmail}</a>
                  ) : null}
                  {sub.promotedRef ? (
                    <span className="text-[var(--accent-strong)] font-semibold">
                      Promoted: {sub.promotedRef}
                    </span>
                  ) : null}
                </div>
              </article>
            );
          })}
        </div>
      )}

      {saveLinkOpen ? (
        <div
          role="dialog"
          aria-modal="true"
          aria-labelledby="save-link-dialog-title"
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4 overflow-y-auto"
          onClick={(e) => {
            if (e.target === e.currentTarget) setSaveLinkOpen(false);
          }}
        >
          <form
            onSubmit={(e) => void handleSaveLink(e)}
            className="w-full max-w-[30rem] rounded-[0.85rem] border border-[var(--border)] bg-[var(--bg)] p-5 grid gap-4"
          >
            <div className="grid gap-1">
              <h2 id="save-link-dialog-title" className="m-0 text-[1.2rem] font-bold">
                Save link
              </h2>
              <p className="m-0 text-[0.86rem] text-[var(--ink-muted)]">
                Stash a link, project, event, or idea for a future issue. No alert email is sent.
              </p>
            </div>

            <div className="grid sm:grid-cols-[1fr_130px] gap-3">
              <div>
                <label className={LABEL_CLS} htmlFor="save-link-url">
                  URL{saveLinkForm.kind === 'idea' ? ' (optional)' : ''}
                </label>
                <input
                  id="save-link-url"
                  type="url"
                  autoFocus
                  required={saveLinkForm.kind !== 'idea'}
                  placeholder="https://..."
                  className={INPUT_CLS}
                  value={saveLinkForm.url}
                  onChange={(e) => {
                    setSaveLinkForm({ ...saveLinkForm, url: e.target.value });
                    setSaveLinkError(null);
                  }}
                />
              </div>
              <div>
                <label className={LABEL_CLS} htmlFor="save-link-kind">
                  Kind
                </label>
                <select
                  id="save-link-kind"
                  className={`${SELECT_CLS} w-full`}
                  value={saveLinkForm.kind}
                  onChange={(e) =>
                    setSaveLinkForm({
                      ...saveLinkForm,
                      kind: e.target.value as 'link' | 'project' | 'event' | 'idea',
                    })
                  }
                >
                  <option value="link">Link</option>
                  <option value="project">Project</option>
                  <option value="event">Event</option>
                  <option value="idea">Idea</option>
                </select>
              </div>
            </div>

            <div>
              <label className={LABEL_CLS} htmlFor="save-link-title">
                Title (optional)
              </label>
              <input
                id="save-link-title"
                type="text"
                maxLength={160}
                placeholder="Defaults to hostname/path from URL"
                className={INPUT_CLS}
                value={saveLinkForm.title}
                onChange={(e) => setSaveLinkForm({ ...saveLinkForm, title: e.target.value })}
              />
            </div>

            {saveLinkForm.kind === 'event' ? (
              <div className="grid sm:grid-cols-2 gap-3">
                <div>
                  <label className={LABEL_CLS} htmlFor="save-link-when">
                    When (optional)
                  </label>
                  <input
                    id="save-link-when"
                    type="text"
                    maxLength={120}
                    placeholder="Sat, Jan 23 · 6:00 PM PHT"
                    className={INPUT_CLS}
                    value={saveLinkForm.whenLabel}
                    onChange={(e) =>
                      setSaveLinkForm({ ...saveLinkForm, whenLabel: e.target.value })
                    }
                  />
                </div>
                <div>
                  <label className={LABEL_CLS} htmlFor="save-link-loc">
                    Location (optional)
                  </label>
                  <input
                    id="save-link-loc"
                    type="text"
                    maxLength={120}
                    placeholder="Davao City or Online"
                    className={INPUT_CLS}
                    value={saveLinkForm.locationLabel}
                    onChange={(e) =>
                      setSaveLinkForm({ ...saveLinkForm, locationLabel: e.target.value })
                    }
                  />
                </div>
              </div>
            ) : null}

            <div>
              <label className={LABEL_CLS} htmlFor="save-link-note">
                Note (optional)
              </label>
              <textarea
                id="save-link-note"
                rows={2}
                maxLength={2000}
                placeholder="Why this is worth sharing in an upcoming issue."
                className={TEXTAREA_CLS}
                value={saveLinkForm.description}
                onChange={(e) =>
                  setSaveLinkForm({ ...saveLinkForm, description: e.target.value })
                }
              />
            </div>

            {saveLinkError ? (
              <div
                role="alert"
                className="rounded-[0.55rem] border border-[var(--danger)] px-3 py-2 text-[0.84rem] text-[var(--danger)]"
              >
                {saveLinkError}
              </div>
            ) : null}

            <div className="flex flex-wrap items-center justify-end gap-2 pt-2 border-t border-[var(--border)]">
              <button
                type="button"
                className={BTN_SECONDARY}
                onClick={() => setSaveLinkOpen(false)}
              >
                Cancel
              </button>
              <button type="submit" className={BTN_PRIMARY} disabled={saveLinkBusy}>
                <Plus size={14} />
                {saveLinkBusy ? 'Saving…' : 'Save link'}
              </button>
            </div>
          </form>
        </div>
      ) : null}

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

            {draftIssues.length === 0 ? (
              <div className="rounded-[0.6rem] border border-[var(--gold-warm)] bg-[var(--secondary)] p-3 grid gap-2 text-[0.84rem]">
                <p className="m-0 text-[var(--ink)]">
                  No draft issue exists yet. Create a new draft first so you do not edit a published issue by mistake.
                </p>
                <div>
                  <button
                    type="button"
                    className={BTN_SECONDARY}
                    disabled={creatingDraft}
                    onClick={() => void handleCreateDraftForPromote()}
                  >
                    <Plus size={14} />
                    {creatingDraft ? 'Creating draft…' : 'Create draft first'}
                  </button>
                </div>
              </div>
            ) : null}

            <div>
              <label className={LABEL_CLS} htmlFor="promo-issue">
                Target issue
              </label>
              <select
                id="promo-issue"
                className={`${SELECT_CLS} w-full`}
                value={targetIssueId}
                onChange={(e) => {
                  setTargetIssueId(e.target.value);
                  setPromoError(null);
                }}
              >
                <option value="">Choose a target issue…</option>
                {availableIssues.map((i) => (
                  <option key={i.id} value={i.id}>
                    #{String(i.issueNumber).padStart(2, '0')} · {i.title} ({i.status})
                  </option>
                ))}
              </select>
              {selectedIssue?.status === 'published' ? (
                <p className="m-0 mt-1.5 text-[0.8rem] text-[var(--danger)]">
                  This issue is already published. Promoting will modify its live web archive blocks.
                </p>
              ) : null}
            </div>

            <div>
              <label className={LABEL_CLS} htmlFor="promo-target">
                Destination
              </label>
              <select
                id="promo-target"
                className={`${SELECT_CLS} w-full`}
                value={targetType}
                onChange={(e) => {
                  setTargetType(e.target.value as PromoteTarget);
                  setPromoError(null);
                }}
              >
                <option value="callout">Callout block</option>
                <option value="linkCard" disabled={!promotingHasUrl}>
                  Link card block{!promotingHasUrl ? ' (requires URL)' : ''}
                </option>
                <option value="event">Tech event (issue_events)</option>
                <option value="project" disabled={!promotingHasUrl}>
                  Featured project{!promotingHasUrl ? ' (requires URL)' : ''}
                </option>
              </select>
              {!promotingHasUrl ? (
                <p className="m-0 mt-1.5 text-[0.8rem] text-[var(--ink-muted)]">
                  This submission has no URL, so link card and featured project are unavailable. Use Callout block or Event.
                </p>
              ) : null}
            </div>

            {targetType === 'event' ? (
              <div className="grid gap-1">
                <label className="inline-flex items-center gap-2 text-[0.86rem] text-[var(--ink)] cursor-pointer">
                  <input
                    type="checkbox"
                    checked={createDraftEvent}
                    onChange={(e) => setCreateDraftEvent(e.target.checked)}
                  />
                  Also create an unpublished draft record in events
                </label>
                {createDraftEvent ? (
                  <p className="m-0 pl-5 text-[0.78rem] text-[var(--ink-muted)]">
                    Its <code>starts_at</code> defaults to 7 days from today until edited in PocketBase (<code>/_/</code>).
                  </p>
                ) : null}
              </div>
            ) : null}

            {promoError ? (
              <div
                role="alert"
                className="rounded-[0.55rem] border border-[var(--danger)] px-3 py-2 text-[0.84rem] text-[var(--danger)]"
              >
                {promoError}
              </div>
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
            </div>
          </div>
        </div>
      ) : null}
    </div>
  );
}

export function SyncHealthTab({
  onUpdated,
  resendConfigured = true,
  audienceConfigured = true,
}: {
  onUpdated: (count: number) => void;
  resendConfigured?: boolean;
  audienceConfigured?: boolean;
}) {
  const [data, setData] = useState<AdminSubscribersResponse | null>(null);
  const [statusFilter, setStatusFilter] = useState<string>('attention');
  const [searchQuery, setSearchQuery] = useState<string>('');
  const [loading, setLoading] = useState(true);
  const [retrying, setRetrying] = useState(false);
  const [retryingRowId, setRetryingRowId] = useState<string | null>(null);
  const [waitingOnBackoff, setWaitingOnBackoff] = useState<number>(0);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const reqIdRef = useRef(0);

  const load = async (status = statusFilter, q = searchQuery) => {
    const reqId = ++reqIdRef.current;
    setLoading(true);
    setError(null);
    try {
      const res = await adminApi.listSubscribers({ status, q });
      if (reqIdRef.current !== reqId) return;
      setData(res);
      onUpdated((res.counts.pending_sync || 0) + (res.counts.sync_failed || 0));
    } catch (err) {
      if (reqIdRef.current !== reqId) return;
      setError(err instanceof Error ? err.message : 'Failed to load subscribers.');
    } finally {
      if (reqIdRef.current === reqId) {
        setLoading(false);
      }
    }
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void load(statusFilter, searchQuery);
    }, searchQuery ? 200 : 0);
    return () => window.clearTimeout(timer);
  }, [statusFilter, searchQuery]);

  const handleRetry = async (opts?: { force?: boolean; id?: string }) => {
    if (opts?.id) {
      setRetryingRowId(opts.id);
    } else {
      setRetrying(true);
    }
    setError(null);
    setNotice(null);
    try {
      const res = await adminApi.retrySync(opts);
      setWaitingOnBackoff(opts?.force || opts?.id ? 0 : res.waitingOnBackoff || 0);
      const parts = [
        `Processed ${res.processed}: ${res.succeeded} synced, ${res.rescheduled} rescheduled, ${res.failed} failed`,
      ];
      if (!opts?.force && !opts?.id && res.waitingOnBackoff > 0) {
        parts.push(`(${res.waitingOnBackoff} waiting on backoff)`);
      }
      setNotice(`${parts.join(' ')}.`);
      await load(statusFilter, searchQuery);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Retry failed.');
    } finally {
      setRetrying(false);
      setRetryingRowId(null);
    }
  };

  const counts = data?.counts;

  return (
    <div className="grid gap-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="grid gap-1">
          <h1 className="m-0 text-[1.5rem] font-bold">Subscribers</h1>
          <p className="m-0 text-[0.9rem] text-[var(--ink-muted)]">
            Monitor double opt-in confirmation, search subscribers, and retry Resend audience syncs.
          </p>
        </div>

        <button
          type="button"
          className={BTN_PRIMARY}
          disabled={retrying || !resendConfigured || !audienceConfigured}
          onClick={() => void handleRetry({ force: false })}
        >
          <RefreshCw size={15} />
          {retrying ? 'Retrying…' : 'Retry pending syncs'}
        </button>
      </div>

      {!resendConfigured || !audienceConfigured ? (
        <div
          role="status"
          className="rounded-[0.65rem] border border-[var(--gold-warm)] bg-[var(--surface)] px-4 py-2.5 text-[0.86rem] text-[var(--ink)]"
        >
          Resend audience sync is paused:{' '}
          {[
            !resendConfigured ? 'RESEND_API_KEY' : null,
            !audienceConfigured ? 'RESEND_AUDIENCE_ID' : null,
          ]
            .filter(Boolean)
            .join(' and ')}{' '}
          missing.
        </div>
      ) : null}

      {notice ? (
        <div
          role="status"
          className="rounded-[0.6rem] border border-[var(--accent-strong)]/40 bg-[var(--secondary)] px-4 py-2.5 text-[0.88rem] flex flex-wrap items-center justify-between gap-2"
        >
          <span>{notice}</span>
          {waitingOnBackoff > 0 && resendConfigured && audienceConfigured ? (
            <button
              type="button"
              className="bg-transparent border-0 p-0 text-[var(--accent-strong)] font-semibold underline underline-offset-[3px] cursor-pointer"
              disabled={retrying}
              onClick={() => void handleRetry({ force: true })}
            >
              Retry all now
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

          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex flex-wrap gap-2" role="tablist" aria-label="Filter subscribers by status">
              {SUBSCRIBER_STATUS_FILTERS.map((st) => {
                const active = statusFilter === st.id;
                return (
                  <button
                    key={st.id}
                    type="button"
                    role="tab"
                    aria-selected={active}
                    onClick={() => setStatusFilter(st.id)}
                    className={`px-3 py-1.5 rounded-full border text-[0.82rem] font-semibold cursor-pointer ${
                      active
                        ? 'bg-[var(--secondary)] text-[var(--accent-strong)] border-[var(--accent-strong)]'
                        : 'bg-[var(--surface)] text-[var(--ink-muted)] border-[var(--border)] hover:text-[var(--ink)]'
                    }`}
                  >
                    {st.label}
                  </button>
                );
              })}
            </div>

            <div className="relative w-full sm:w-[240px]">
              <Search
                size={14}
                aria-hidden="true"
                className="absolute left-3 top-1/2 -translate-y-1/2 text-[var(--ink-muted)] pointer-events-none"
              />
              <input
                type="search"
                aria-label="Search subscribers by email"
                placeholder="Search email…"
                className={`${INPUT_CLS} pl-8`}
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
              />
            </div>
          </div>

          <div className="rounded-[0.75rem] border border-[var(--border)] bg-[var(--surface)] overflow-x-auto">
            {data.items.length === 0 ? (
              <p className="m-0 p-6 text-center text-[0.9rem] text-[var(--ink-muted)]">
                {statusFilter === 'attention' && !searchQuery
                  ? 'All confirmed subscribers are synced with Resend.'
                  : 'No subscribers match this filter.'}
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
                    <th className="py-2.5 px-3 font-semibold text-right">Action</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[var(--border)]">
                  {data.items.map((row) => {
                    const canRetry =
                      (row.status === 'pending_sync' || row.status === 'sync_failed') &&
                      Boolean(row.confirmedAt);
                    return (
                      <tr key={row.id}>
                        <td className="py-2.5 px-3 font-medium">{row.email}</td>
                        <td className="py-2.5 px-3">
                          <StatusPill
                            tone={
                              row.status === 'active'
                                ? 'good'
                                : row.status === 'sync_failed'
                                  ? 'danger'
                                  : row.status === 'pending_sync'
                                    ? 'warn'
                                    : 'neutral'
                            }
                          >
                            {row.status}
                          </StatusPill>
                        </td>
                        <td className="py-2.5 px-3 tabular-nums">{row.syncAttempts}</td>
                        <td className="py-2.5 px-3 tabular-nums whitespace-nowrap text-[var(--ink-muted)]">
                          {formatShortTimestamp(row.nextSyncAt)}
                        </td>
                        <td
                          className="py-2.5 px-3 text-[var(--danger)] max-w-[260px] truncate"
                          title={row.lastSyncError}
                        >
                          {row.lastSyncError || '—'}
                        </td>
                        <td className="py-2.5 px-3 text-right whitespace-nowrap">
                          {canRetry ? (
                            <button
                              type="button"
                              className={BTN_SECONDARY}
                              disabled={
                                retryingRowId === row.id ||
                                !resendConfigured ||
                                !audienceConfigured
                              }
                              onClick={() => void handleRetry({ id: row.id })}
                            >
                              {retryingRowId === row.id ? 'Retrying…' : 'Retry now'}
                            </button>
                          ) : (
                            <span className="text-[var(--ink-muted)]">—</span>
                          )}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            )}
          </div>
          {data.total > data.items.length ? (
            <p className="m-0 text-[0.8rem] text-[var(--ink-muted)] tabular-nums">
              Showing {data.items.length} of {data.total} matching subscribers. Refine search to narrow results.
            </p>
          ) : null}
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
          <p className="m-0 font-semibold text-[var(--ink)]">Welcome &amp; confirm email</p>
          <p className="m-0 text-[var(--ink-muted)]">
            {form.scheduleSentence} Sent from newsletter@webdavao.org. We never sell or share your
            address (processed via Resend).
          </p>
        </div>
        <div className="grid gap-1 text-[0.9rem] pt-2 border-t border-[var(--border)]">
          <p className="m-0 font-semibold text-[var(--ink)]">Hero &amp; newsletter intro</p>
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
