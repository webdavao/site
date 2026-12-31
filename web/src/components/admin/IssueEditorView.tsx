import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useBlocker } from '@tanstack/react-router';
import {
  AlertTriangle,
  ArrowDown,
  ArrowLeft,
  ArrowUp,
  Check,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Copy,
  Download,
  ExternalLink,
  Mail,
  Plus,
  RefreshCw,
  Save,
  Send,
  Trash2,
  X,
} from 'lucide-react';
import { IssueBlocks } from '@/components/IssueBlocks';
import {
  adminApi,
  AdminApiError,
  type AdminIssueEventItem,
  type AdminIssuePayload,
  type AdminIssuePatch,
  type AdminPreviewResponse,
  type OpenAjangDiscoveredFeed,
  type OpenAjangFeedLink,
  type PreflightReport,
} from '@/lib/adminApi';
import type { IssueBlock, IssueDocument } from '@/lib/blocks';
import { scopeLabel } from '@/lib/format';
import { BlockEditor } from './BlockEditor';
import {
  BTN_DANGER,
  BTN_ICON,
  BTN_PRIMARY,
  BTN_SECONDARY,
  formatBytesKB,
  formatShortTimestamp,
  INPUT_CLS,
  LABEL_CLS,
  manilaLocalToUtcIso,
  SELECT_CLS,
  StatusPill,
  TEXTAREA_CLS,
} from './adminUi';

const GMAIL_WARN_BYTES = 90 * 1024;
const GMAIL_CLIP_BYTES = 102 * 1024;

type PreviewMode = 'web' | 'desktop' | 'mobile' | 'text';

function buildPatchFromState(
  state: EditorState,
  events: AdminIssueEventItem[],
  featuredProjectIds: string[],
  blocks: IssueBlock[],
): AdminIssuePatch {
  return {
    title: state.title,
    issueNumber: Number(state.issueNumber) || 1,
    slug: state.slug,
    summary: state.summary,
    emailSubject: state.emailSubject,
    status: state.status,
    publishedAt: state.publishedAt,
    isSample: state.isSample,
    document: { version: 1, blocks },
    events: events.map((ev) => ({
      id: ev.id,
      eventId: ev.eventId,
      title: ev.title,
      url: ev.url,
      whenLabel: ev.whenLabel,
      locationLabel: ev.locationLabel,
      scope: ev.scope,
      organizer: ev.organizer,
      note: ev.note,
      openajangUrl: ev.openajangUrl,
      icsUrl: ev.icsUrl,
    })),
    featuredProjectIds,
  };
}

interface EditorState {
  title: string;
  issueNumber: string;
  slug: string;
  summary: string;
  emailSubject: string;
  status: 'draft' | 'published';
  publishedAt: string;
  isSample: boolean;
}

function toEditorState(issue: AdminIssuePayload): EditorState {
  return {
    title: issue.title,
    issueNumber: String(issue.issueNumber),
    slug: issue.slug,
    summary: issue.summary,
    emailSubject: issue.emailSubject || '',
    status: issue.status,
    publishedAt: issue.publishedAt || '',
    isSample: issue.isSample,
  };
}

export function IssueEditorView({
  issueId,
  resendConfigured,
  audienceConfigured,
  replyTo,
  onBack,
  onIssueUpdated,
}: {
  issueId: string;
  resendConfigured: boolean;
  audienceConfigured: boolean;
  replyTo: string;
  onBack: () => void;
  onIssueUpdated: () => void;
}) {
  const [issue, setIssue] = useState<AdminIssuePayload | null>(null);
  const [meta, setMeta] = useState<EditorState | null>(null);
  const [blocks, setBlocks] = useState<IssueBlock[]>([]);
  const [events, setEvents] = useState<AdminIssueEventItem[]>([]);
  const [featuredIds, setFeaturedIds] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  const [dirty, setDirty] = useState(false);
  const [saving, setSaving] = useState(false);
  const [saveNotice, setSaveNotice] = useState<string | null>(null);
  const [saveError, setSaveError] = useState<string | null>(null);
  const [lastSavedAt, setLastSavedAt] = useState<Date | null>(null);

  const [metaOpen, setMetaOpen] = useState(false);
  const [narrowPane, setNarrowPane] = useState<'edit' | 'preview'>('edit');
  const [previewMode, setPreviewMode] = useState<PreviewMode>('desktop');
  const [preview, setPreview] = useState<AdminPreviewResponse | null>(null);
  const [previewLoading, setPreviewLoading] = useState(false);
  const [previewError, setPreviewError] = useState<string | null>(null);

  // Event & OpenAjang import state
  const [selectedLocalEventId, setSelectedLocalEventId] = useState('');
  const [openAjangInput, setOpenAjangInput] = useState('');
  const [importingOA, setImportingOA] = useState(false);
  const [importingFeedUrl, setImportingFeedUrl] = useState<string | null>(null);
  const [importError, setImportError] = useState<string | null>(null);
  const [importWarnings, setImportWarnings] = useState<string[]>([]);
  const [importedNotice, setImportedNotice] = useState<{
    title: string;
    status?: string;
    registrationUrl?: string;
  } | null>(null);
  const [discoveredFeed, setDiscoveredFeed] = useState<OpenAjangDiscoveredFeed | null>(null);
  const [discoveredFeedLinks, setDiscoveredFeedLinks] = useState<OpenAjangFeedLink[]>([]);

  // Featured project picker
  const [selectedProjectId, setSelectedProjectId] = useState('');

  // Dialogs
  const [testDialogOpen, setTestDialogOpen] = useState(false);
  const [testEmailTo, setTestEmailTo] = useState(replyTo || '');
  const [testBusy, setTestBusy] = useState(false);
  const [testNotice, setTestNotice] = useState<string | null>(null);
  const [testError, setTestError] = useState<string | null>(null);

  const [sendDialogOpen, setSendDialogOpen] = useState(false);
  const [warnAck, setWarnAck] = useState(false);
  const [sendMode, setSendMode] = useState<'now' | 'schedule'>('now');
  const [scheduleManila, setScheduleManila] = useState('');
  const [confirmText, setConfirmText] = useState('');
  const [sendBusy, setSendBusy] = useState(false);
  const [sendError, setSendError] = useState<string | null>(null);
  const [sendPreflight, setSendPreflight] = useState<PreflightReport | null>(null);

  const [reconciling, setReconciling] = useState(false);
  const [reconcileNotice, setReconcileNotice] = useState<string | null>(null);
  const [copiedLink, setCopiedLink] = useState(false);
  const [leavingSaveBusy, setLeavingSaveBusy] = useState(false);

  const previewTimerRef = useRef<number | null>(null);
  const importAbortRef = useRef<AbortController | null>(null);
  const dirtyRef = useRef(false);
  const bypassBlockerRef = useRef(false);
  const copiedTimerRef = useRef<number | null>(null);

  useEffect(() => {
    dirtyRef.current = dirty;
    if (!dirty) {
      bypassBlockerRef.current = false;
    }
  }, [dirty]);

  // Native beforeunload guard when there are unsaved changes
  useEffect(() => {
    if (!dirty) return;
    const onBeforeUnload = (e: BeforeUnloadEvent) => {
      if (bypassBlockerRef.current) return;
      e.preventDefault();
      e.returnValue = '';
    };
    window.addEventListener('beforeunload', onBeforeUnload);
    return () => window.removeEventListener('beforeunload', onBeforeUnload);
  }, [dirty]);

  // In-app TanStack Router navigation guard (top-nav, Issues back button, browser back)
  const blocker = useBlocker({
    shouldBlockFn: () => dirtyRef.current && !bypassBlockerRef.current,
    enableBeforeUnload: false,
    withResolver: true,
  });

  useEffect(() => {
    return () => {
      if (copiedTimerRef.current) window.clearTimeout(copiedTimerRef.current);
    };
  }, []);

  const cancelOpenAjangImport = useCallback(() => {
    if (importAbortRef.current) {
      importAbortRef.current.abort();
      importAbortRef.current = null;
    }
    setImportingOA(false);
    setImportingFeedUrl(null);
  }, []);

  const resetOpenAjangState = useCallback(() => {
    cancelOpenAjangImport();
    setOpenAjangInput('');
    setImportError(null);
    setImportWarnings([]);
    setImportedNotice(null);
    setDiscoveredFeed(null);
    setDiscoveredFeedLinks([]);
  }, [cancelOpenAjangImport]);

  const applyIssuePayload = useCallback((loaded: AdminIssuePayload) => {
    setIssue(loaded);
    setMeta(toEditorState(loaded));
    setBlocks(loaded.document?.blocks ? loaded.document.blocks : []);
    setEvents(loaded.events || []);
    setFeaturedIds(loaded.featuredProjectIds || []);
    setDirty(false);
  }, []);

  const refreshPreview = useCallback(
    async (id: string, overrides?: AdminIssuePatch) => {
      setPreviewLoading(true);
      setPreviewError(null);
      try {
        const res = await adminApi.previewIssue(id, overrides);
        setPreview(res);
        setSendPreflight(res.preflight);
      } catch (err) {
        setPreviewError(err instanceof Error ? err.message : 'Preview failed.');
      } finally {
        setPreviewLoading(false);
      }
    },
    [],
  );

  useEffect(() => {
    let active = true;
    resetOpenAjangState();
    setLoading(true);
    setLoadError(null);
    adminApi
      .getIssue(issueId)
      .then((loaded) => {
        if (!active) return;
        applyIssuePayload(loaded);
        if (!loaded.title || !loaded.summary) {
          setMetaOpen(true);
        }
        void refreshPreview(loaded.id);
      })
      .catch((err) => {
        if (!active) return;
        setLoadError(err instanceof Error ? err.message : 'Failed to load issue.');
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
      cancelOpenAjangImport();
    };
  }, [issueId, applyIssuePayload, refreshPreview, resetOpenAjangState, cancelOpenAjangImport]);

  // Debounced live preview on unsaved edits
  useEffect(() => {
    if (!issue || !meta || !dirty) return;
    if (previewTimerRef.current) {
      window.clearTimeout(previewTimerRef.current);
    }
    previewTimerRef.current = window.setTimeout(() => {
      const patch = buildPatchFromState(meta, events, featuredIds, blocks);
      void refreshPreview(issue.id, patch);
    }, 650);
    return () => {
      if (previewTimerRef.current) window.clearTimeout(previewTimerRef.current);
    };
  }, [dirty, issue, meta, blocks, events, featuredIds, refreshPreview]);

  const markDirty = () => {
    setDirty(true);
    setSaveNotice(null);
    setSaveError(null);
  };

  const handleSave = async (): Promise<AdminIssuePayload | null> => {
    if (!issue || !meta) return null;
    setSaving(true);
    setSaveError(null);
    setSaveNotice(null);
    try {
      const patch = buildPatchFromState(meta, events, featuredIds, blocks);
      const updated = await adminApi.patchIssue(issue.id, patch);
      dirtyRef.current = false;
      applyIssuePayload(updated);
      setLastSavedAt(new Date());
      const saveLabel =
        updated.sendState === 'sent' || updated.sendState === 'scheduled'
          ? 'Saved web changes'
          : updated.status === 'published'
            ? 'Saved changes'
            : 'Saved draft';
      setSaveNotice(saveLabel);
      onIssueUpdated();
      void refreshPreview(updated.id);
      return updated;
    } catch (err) {
      setSaveError(err instanceof Error ? err.message : 'Save failed.');
      return null;
    } finally {
      setSaving(false);
    }
  };

  const handleCopyLiveLink = async () => {
    if (!meta) return;
    const url = `${window.location.origin}/newsletter/${encodeURIComponent(meta.slug)}`;
    try {
      await navigator.clipboard.writeText(url);
      setCopiedLink(true);
      if (copiedTimerRef.current) window.clearTimeout(copiedTimerRef.current);
      copiedTimerRef.current = window.setTimeout(() => setCopiedLink(false), 2000);
    } catch {
      setSaveNotice(`Live link: ${url}`);
    }
  };

  const jumpToBlocker = (code: string, blockId?: string) => {
    setSendDialogOpen(false);
    setNarrowPane('edit');

    const focusLater = (selector: string) => {
      window.setTimeout(() => {
        const el = document.querySelector<HTMLElement>(selector);
        if (!el) return;
        el.scrollIntoView({ behavior: 'smooth', block: 'center' });
        const focusable = el.matches('input, select, textarea, button')
          ? el
          : el.querySelector<HTMLElement>('input, select, textarea, button');
        focusable?.focus({ preventScroll: true });
      }, 60);
    };

    if (code === 'empty_title') {
      setMetaOpen(true);
      focusLater('#meta-title');
    } else if (code === 'empty_summary') {
      setMetaOpen(true);
      focusLater('#meta-summary');
    } else if (code === 'not_published') {
      setMetaOpen(true);
      focusLater('#meta-status');
    } else if (code === 'sample_issue') {
      setMetaOpen(true);
      focusLater('#meta-sample');
    } else if (code === 'missing_image_alt' && blockId) {
      focusLater(`#img-alt-${CSS.escape(blockId)}`);
    } else if (code === 'invalid_block_url' && blockId) {
      const lcUrl = document.querySelector(`#lc-url-${CSS.escape(blockId)}`);
      focusLater(lcUrl ? `#lc-url-${CSS.escape(blockId)}` : `#block-${CSS.escape(blockId)}`);
    } else if (code === 'invalid_event_url') {
      focusLater('#issue-events-section');
    } else if (code === 'invalid_project_url') {
      focusLater('#issue-projects-section');
    }
  };

  const handleUploadMedia = async (file: File): Promise<string> => {
    if (!issue) throw new Error('No issue loaded');
    const res = await adminApi.uploadMedia(issue.id, file);
    setIssue((prev) =>
      prev ? { ...prev, media: res.issue.media, mediaUrls: res.issue.mediaUrls } : res.issue,
    );
    return res.filename;
  };

  const handleDeleteMedia = async (filename: string) => {
    if (!issue) return;
    const res = await adminApi.deleteMedia(issue.id, filename);
    setIssue((prev) =>
      prev ? { ...prev, media: res.issue.media, mediaUrls: res.issue.mediaUrls } : res.issue,
    );
  };

  const handleAddLocalEvent = () => {
    if (!issue || !selectedLocalEventId) return;
    const opt = issue.availableEvents.find((e) => e.id === selectedLocalEventId);
    if (!opt) return;
    setEvents((prev) => [
      ...prev,
      {
        eventId: opt.id,
        title: opt.title,
        url: `/events/${encodeURIComponent(opt.slug)}/`,
        whenLabel: opt.whenLabel,
        locationLabel: opt.locationLabel,
        scope: 'davao',
        organizer: opt.organizer,
        note: '',
        localEventSlug: opt.slug,
      },
    ]);
    setSelectedLocalEventId('');
    markDirty();
  };

  const handleAddExternalEvent = () => {
    setEvents((prev) => [
      ...prev,
      {
        title: '',
        url: 'https://',
        whenLabel: '',
        locationLabel: '',
        scope: 'ph',
        organizer: '',
        note: '',
      },
    ]);
    markDirty();
  };

  const importOpenAjangUrl = async (rawUrl: string, fromPicker = false) => {
    const trimmed = rawUrl.trim();
    if (!trimmed) return;
    if (importAbortRef.current) {
      importAbortRef.current.abort();
    }
    const controller = new AbortController();
    importAbortRef.current = controller;

    if (fromPicker) {
      setImportingFeedUrl(trimmed);
    } else {
      setImportingOA(true);
      setDiscoveredFeed(null);
      setDiscoveredFeedLinks([]);
    }
    setImportError(null);
    setImportWarnings([]);
    setImportedNotice(null);
    try {
      const res = await adminApi.importOpenAjang(trimmed, controller.signal);
      if (importAbortRef.current !== controller) return;
      if (res.kind === 'feed') {
        setDiscoveredFeed(res.feed || null);
        setDiscoveredFeedLinks(res.discoveredFeeds || []);
        setImportWarnings(res.warnings || []);
        if (!res.feed?.entries?.length && !(res.discoveredFeeds?.length)) {
          setImportError('Feed parsed, but no events with links were found.');
        }
        return;
      }
      if (res.event) {
        const ev = res.event;
        setEvents((prev) => [
          ...prev,
          {
            title: ev.title,
            url: ev.url,
            whenLabel: ev.whenLabel,
            locationLabel: ev.locationLabel,
            scope: ev.scope,
            organizer: ev.organizer,
            note: ev.note,
            openajangUrl: ev.openajangUrl,
            icsUrl: ev.icsUrl,
          },
        ]);
        setImportWarnings(res.warnings || []);
        setImportedNotice({
          title: ev.title,
          status: ev.status,
          registrationUrl: ev.registrationUrl,
        });
        if (!fromPicker) {
          setOpenAjangInput('');
        }
        markDirty();
      }
    } catch (err) {
      if (controller.signal.aborted || (err instanceof DOMException && err.name === 'AbortError')) {
        return;
      }
      if (importAbortRef.current !== controller) return;
      setImportError(err instanceof Error ? err.message : 'OpenAjang import failed.');
    } finally {
      if (importAbortRef.current === controller) {
        importAbortRef.current = null;
        setImportingOA(false);
        setImportingFeedUrl(null);
      }
    }
  };

  const handleImportOpenAjang = () => importOpenAjangUrl(openAjangInput, false);

  const moveEvent = (from: number, to: number) => {
    if (to < 0 || to >= events.length) return;
    setEvents((prev) => {
      const next = [...prev];
      const [item] = next.splice(from, 1);
      if (!item) return prev;
      next.splice(to, 0, item);
      return next;
    });
    markDirty();
  };

  const handleAttachProject = () => {
    if (!selectedProjectId || featuredIds.includes(selectedProjectId)) return;
    setFeaturedIds((prev) => [...prev, selectedProjectId]);
    setSelectedProjectId('');
    markDirty();
  };

  const moveProject = (from: number, to: number) => {
    if (to < 0 || to >= featuredIds.length) return;
    setFeaturedIds((prev) => {
      const next = [...prev];
      const [item] = next.splice(from, 1);
      if (!item) return prev;
      next.splice(to, 0, item);
      return next;
    });
    markDirty();
  };

  const handleSendTest = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!issue) return;
    setTestBusy(true);
    setTestError(null);
    setTestNotice(null);
    try {
      if (dirty) {
        const saved = await handleSave();
        if (!saved) {
          setTestBusy(false);
          return;
        }
      }
      const res = await adminApi.sendTestEmail(issue.id, testEmailTo.trim());
      setTestNotice(`Test email sent to ${res.to}.`);
    } catch (err) {
      setTestError(err instanceof Error ? err.message : 'Failed to send test email.');
    } finally {
      setTestBusy(false);
    }
  };

  const openSendDialog = async () => {
    if (!issue || !meta) return;
    setSendError(null);
    setWarnAck(false);
    setConfirmText('');
    setSendDialogOpen(true);
    if (dirty) {
      await refreshPreview(issue.id, buildPatchFromState(meta, events, featuredIds, blocks));
    } else {
      await refreshPreview(issue.id);
    }
  };

  const handleBroadcast = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!issue || !meta) return;
    setSendBusy(true);
    setSendError(null);
    try {
      if (dirty) {
        const saved = await handleSave();
        if (!saved) {
          setSendBusy(false);
          return;
        }
      }
      const scheduledAt = sendMode === 'schedule' ? manilaLocalToUtcIso(scheduleManila) : '';
      if (sendMode === 'schedule' && !scheduledAt) {
        setSendError('Choose a valid future Asia/Manila date and time.');
        setSendBusy(false);
        return;
      }
      const res = await adminApi.sendBroadcast(issue.id, {
        confirmText: confirmText.trim(),
        confirmSlug: confirmText.trim() === meta.slug ? meta.slug : undefined,
        scheduledAt: scheduledAt || undefined,
      });
      setSendDialogOpen(false);
      setSaveNotice(
        res.sendState === 'scheduled'
          ? `Broadcast scheduled for ${formatShortTimestamp(res.scheduledFor)}.`
          : `Broadcast sent (${res.broadcastId}).`,
      );
      const refreshed = await adminApi.getIssue(issue.id);
      applyIssuePayload(refreshed);
      onIssueUpdated();
    } catch (err) {
      if (err instanceof AdminApiError && err.preflight) {
        setSendPreflight(err.preflight);
      }
      setSendError(err instanceof Error ? err.message : 'Broadcast failed.');
      const refreshed = await adminApi.getIssue(issue.id).catch(() => null);
      if (refreshed) {
        applyIssuePayload(refreshed);
        onIssueUpdated();
      }
    } finally {
      setSendBusy(false);
    }
  };

  const handleReconcile = async () => {
    if (!issue) return;
    setReconciling(true);
    setReconcileNotice(null);
    setSaveError(null);
    try {
      const res = await adminApi.reconcileBroadcast(issue.id);
      setReconcileNotice(
        res.cleared
          ? `Resend reported "${res.remoteStatus}". Cleared broadcast lock; safe to send again.`
          : `Reconciled: state is now ${res.sendState} (remote: ${res.remoteStatus}).`,
      );
      const refreshed = await adminApi.getIssue(issue.id);
      applyIssuePayload(refreshed);
      onIssueUpdated();
    } catch (err) {
      setSaveError(err instanceof Error ? err.message : 'Reconciliation failed.');
    } finally {
      setReconciling(false);
    }
  };

  useEffect(() => {
    if (!testDialogOpen && !sendDialogOpen && blocker.status !== 'blocked') return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return;
      if (testDialogOpen) setTestDialogOpen(false);
      if (sendDialogOpen) setSendDialogOpen(false);
      if (blocker.status === 'blocked') blocker.reset();
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [testDialogOpen, sendDialogOpen, blocker]);

  const webDoc: IssueDocument = useMemo(
    () => ({ version: 1, blocks }),
    [blocks],
  );

  const effectiveMedia = useMemo(() => {
    const unsavedRefs = new Set(
      blocks
        .filter((b): b is Extract<IssueBlock, { type: 'image' }> => b.type === 'image')
        .map((b) => b.mediaFile.trim())
        .filter(Boolean),
    );
    return (issue?.media || []).map((m) => ({
      ...m,
      inUse: m.inUse || unsavedRefs.has(m.filename),
    }));
  }, [issue?.media, blocks]);

  const previewProjects = useMemo(() => {
    if (!issue) return [];
    return featuredIds
      .map((pid) => issue.availableProjects.find((p) => p.id === pid))
      .filter((p): p is NonNullable<typeof p> => Boolean(p));
  }, [issue, featuredIds]);

  const expectedSendPhrase = meta ? `SEND #${String(Number(meta.issueNumber) || 0).padStart(2, '0')}` : 'SEND #00';
  const confirmMatches =
    Boolean(meta) &&
    (confirmText.trim() === meta!.slug ||
      confirmText.trim().toUpperCase() === expectedSendPhrase.toUpperCase() ||
      confirmText.trim().toUpperCase() === `SEND #${Number(meta!.issueNumber) || 0}`);

  const blockers = sendPreflight?.blockers || [];
  const warnings = sendPreflight?.warnings || [];
  const htmlBytes = preview?.htmlBytes || 0;
  const nearClip = htmlBytes > GMAIL_WARN_BYTES && htmlBytes < GMAIL_CLIP_BYTES;
  const overClip = htmlBytes >= GMAIL_CLIP_BYTES;

  if (loading) {
    return <p className="text-[0.92rem] text-[var(--ink-muted)]">Loading issue editor…</p>;
  }
  if (loadError || !issue || !meta) {
    return (
      <div className="grid gap-3">
        <button type="button" className={`${BTN_SECONDARY} w-fit`} onClick={onBack}>
          <ArrowLeft size={15} />
          Back to issues
        </button>
        <div role="alert" className="text-[var(--danger)] text-[0.9rem]">
          {loadError || 'Issue not found.'}
        </div>
      </div>
    );
  }

  return (
    <div className="grid grid-cols-1 gap-4 min-w-0">
      {/* Editor header action bar */}
      <div className="flex flex-wrap items-center justify-between gap-3 pb-3 border-b border-[var(--border)]">
        <div className="flex flex-wrap items-center gap-2.5 min-w-0">
          <button type="button" className={BTN_SECONDARY} onClick={onBack}>
            <ArrowLeft size={14} />
            Issues
          </button>
          <span className="font-bold text-[1.05rem] tabular-nums">
            #{String(Number(meta.issueNumber) || 0).padStart(2, '0')}
          </span>
          <StatusPill tone={meta.status === 'published' ? 'good' : 'neutral'}>
            {meta.status}
          </StatusPill>
          {issue.sendState === 'sent' ? (
            <StatusPill tone="good">sent</StatusPill>
          ) : issue.sendState === 'scheduled' ? (
            <StatusPill tone="warn">scheduled</StatusPill>
          ) : issue.sendState === 'needs_reconciliation' ? (
            <StatusPill tone="danger">needs reconciliation</StatusPill>
          ) : null}
          {meta.isSample ? <StatusPill tone="warn">Sample</StatusPill> : null}
          <span className="text-[0.8rem] text-[var(--ink-muted)] tabular-nums" role="status">
            {saving
              ? 'Saving…'
              : dirty
                ? 'Unsaved changes'
                : lastSavedAt
                  ? `Saved ${lastSavedAt.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })}`
                  : saveNotice || ''}
          </span>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {meta.status === 'published' ? (
            <>
              <button
                type="button"
                className={BTN_SECONDARY}
                onClick={() => void handleCopyLiveLink()}
              >
                {copiedLink ? <Check size={14} /> : <Copy size={14} />}
                {copiedLink ? 'Copied' : 'Copy link'}
              </button>
              <a
                href={`/newsletter/${encodeURIComponent(meta.slug)}`}
                target="_blank"
                rel="noreferrer"
                className={`${BTN_SECONDARY} no-underline`}
              >
                <ExternalLink size={14} />
                View live
              </a>
            </>
          ) : null}

          <button
            type="button"
            className={BTN_SECONDARY}
            disabled={saving || !dirty}
            onClick={() => void handleSave()}
          >
            <Save size={14} />
            {saving
              ? 'Saving…'
              : issue.sendState === 'sent' || issue.sendState === 'scheduled'
                ? 'Save web changes'
                : meta.status === 'published'
                  ? 'Save changes'
                  : 'Save draft'}
          </button>

          <button
            type="button"
            className={BTN_SECONDARY}
            onClick={() => {
              setTestNotice(null);
              setTestError(null);
              setTestDialogOpen(true);
            }}
          >
            <Mail size={14} />
            Send test
          </button>

          {issue.sendState === 'needs_reconciliation' ? (
            <button
              type="button"
              className={BTN_DANGER}
              disabled={reconciling}
              onClick={() => void handleReconcile()}
            >
              <RefreshCw size={14} />
              {reconciling ? 'Reconciling…' : 'Reconcile'}
            </button>
          ) : (
            <button
              type="button"
              className={BTN_PRIMARY}
              disabled={issue.sendState === 'sent' || issue.sendState === 'scheduled'}
              onClick={() => void openSendDialog()}
            >
              <Send size={14} />
              Preflight &amp; send
            </button>
          )}
        </div>
      </div>

      {issue.sendState === 'scheduled' ? (
        <div
          role="status"
          className="rounded-[0.6rem] border border-[var(--gold-warm)] bg-[var(--secondary)] px-3.5 py-2.5 text-[0.86rem] text-[var(--ink)] flex flex-wrap items-center justify-between gap-2"
        >
          <span>
            <strong>Scheduled broadcast:</strong> queued for{' '}
            <span className="tabular-nums font-semibold">
              {formatShortTimestamp(issue.scheduledFor)} PHT
            </span>
            {issue.scheduledFor ? (
              <span className="text-[var(--ink-muted)] tabular-nums">
                {' '}
                ({new Date(issue.scheduledFor).toISOString().replace('T', ' ').slice(0, 16)} UTC)
              </span>
            ) : null}
            . Sending is locked while this broadcast is scheduled; edits here only update the web archive.
          </span>
        </div>
      ) : issue.sendState === 'sent' ? (
        <div
          role="status"
          className="rounded-[0.6rem] border border-[var(--border)] bg-[var(--secondary)] px-3.5 py-2.5 text-[0.86rem] text-[var(--ink-muted)]"
        >
          <strong className="text-[var(--ink)]">Already sent</strong>
          {issue.sentAt ? (
            <>
              {' '}
              on{' '}
              <span className="tabular-nums font-medium text-[var(--ink)]">
                {formatShortTimestamp(issue.sentAt)} PHT
              </span>
            </>
          ) : null}
          . Saving edits updates the web archive only and does not modify the delivered email.
        </div>
      ) : null}

      {saveError ? (
        <div
          role="alert"
          className="rounded-[0.5rem] border border-[var(--danger)] px-3.5 py-2 text-[0.86rem] text-[var(--danger)]"
        >
          {saveError}
        </div>
      ) : null}

      {reconcileNotice ? (
        <div
          role="status"
          className="rounded-[0.5rem] border border-[var(--accent-strong)]/40 bg-[var(--secondary)] px-3.5 py-2 text-[0.86rem]"
        >
          {reconcileNotice}
        </div>
      ) : null}

      {saveNotice && !dirty ? (
        <div
          role="status"
          className="rounded-[0.5rem] border border-[var(--accent-strong)]/40 bg-[var(--secondary)] px-3.5 py-2 text-[0.86rem]"
        >
          {saveNotice}
        </div>
      ) : null}

      {/* Narrow-screen Edit / Preview switcher */}
      <div className="flex min-[1100px]:hidden gap-2" role="tablist" aria-label="Editor view">
        {(['edit', 'preview'] as const).map((pane) => (
          <button
            key={pane}
            type="button"
            role="tab"
            aria-selected={narrowPane === pane}
            onClick={() => setNarrowPane(pane)}
            className={`px-3.5 py-1.5 rounded-[0.5rem] border text-[0.86rem] font-semibold capitalize cursor-pointer ${
              narrowPane === pane
                ? 'bg-[var(--secondary)] border-[var(--accent-strong)] text-[var(--accent-strong)]'
                : 'bg-[var(--surface)] border-[var(--border)] text-[var(--ink-muted)]'
            }`}
          >
            {pane}
          </button>
        ))}
      </div>

      {/* Split-pane workspace */}
      <div className="grid grid-cols-1 gap-6 min-[1100px]:grid-cols-[minmax(0,1.05fr)_minmax(0,0.95fr)] items-start min-w-0">
        {/* LEFT PANE: Editor */}
        <div className={`grid grid-cols-1 gap-6 min-w-0 ${narrowPane === 'preview' ? 'hidden min-[1100px]:grid' : ''}`}>
          {/* Collapsible Metadata */}
          <section className="rounded-[0.75rem] border border-[var(--border)] bg-[var(--surface)] overflow-hidden">
            <button
              type="button"
              onClick={() => setMetaOpen((o) => !o)}
              aria-expanded={metaOpen}
              className="w-full flex items-center justify-between gap-2 px-4 py-3 bg-[var(--secondary)] border-0 cursor-pointer text-left"
            >
              <span className="font-bold text-[0.98rem] text-[var(--ink)] flex items-center gap-1.5">
                {metaOpen ? <ChevronDown size={16} /> : <ChevronRight size={16} />}
                Metadata
              </span>
              <span className="text-[0.82rem] text-[var(--ink-muted)] truncate max-w-[60%]">
                {meta.title}
              </span>
            </button>

            {metaOpen ? (
              <div className="p-4 grid gap-3 border-t border-[var(--border)]">
                <div>
                  <label className={LABEL_CLS} htmlFor="meta-title">
                    Title
                  </label>
                  <input
                    id="meta-title"
                    type="text"
                    className={INPUT_CLS}
                    value={meta.title}
                    onChange={(e) => {
                      setMeta({ ...meta, title: e.target.value });
                      markDirty();
                    }}
                  />
                </div>

                <div className="grid sm:grid-cols-[110px_1fr_140px] gap-3">
                  <div>
                    <label className={LABEL_CLS} htmlFor="meta-num">
                      Issue #
                    </label>
                    <input
                      id="meta-num"
                      type="number"
                      min={1}
                      className={`${INPUT_CLS} tabular-nums`}
                      value={meta.issueNumber}
                      onChange={(e) => {
                        setMeta({ ...meta, issueNumber: e.target.value });
                        markDirty();
                      }}
                    />
                  </div>
                  <div>
                    <label className={LABEL_CLS} htmlFor="meta-slug">
                      Slug
                    </label>
                    <input
                      id="meta-slug"
                      type="text"
                      className={INPUT_CLS}
                      value={meta.slug}
                      onChange={(e) => {
                        setMeta({ ...meta, slug: e.target.value });
                        markDirty();
                      }}
                    />
                  </div>
                  <div>
                    <label className={LABEL_CLS} htmlFor="meta-status">
                      Status
                    </label>
                    <select
                      id="meta-status"
                      className={`${SELECT_CLS} w-full`}
                      value={meta.status}
                      onChange={(e) => {
                        setMeta({
                          ...meta,
                          status: e.target.value as 'draft' | 'published',
                        });
                        markDirty();
                      }}
                    >
                      <option value="draft">Draft</option>
                      <option value="published">Published</option>
                    </select>
                  </div>
                </div>

                <div>
                  <label className={LABEL_CLS} htmlFor="meta-summary">
                    Summary / email preheader
                  </label>
                  <textarea
                    id="meta-summary"
                    rows={2}
                    className={TEXTAREA_CLS}
                    value={meta.summary}
                    onChange={(e) => {
                      setMeta({ ...meta, summary: e.target.value });
                      markDirty();
                    }}
                  />
                </div>

                <div className="grid sm:grid-cols-2 gap-3">
                  <div>
                    <label className={LABEL_CLS} htmlFor="meta-subj">
                      Email subject override (optional)
                    </label>
                    <input
                      id="meta-subj"
                      type="text"
                      className={INPUT_CLS}
                      maxLength={160}
                      placeholder={`webDavao Newsletter #${String(Number(meta.issueNumber) || 0).padStart(2, '0')}: ${meta.title}`}
                      value={meta.emailSubject}
                      onChange={(e) => {
                        setMeta({ ...meta, emailSubject: e.target.value });
                        markDirty();
                      }}
                    />
                  </div>
                  <div>
                    <label className={LABEL_CLS} htmlFor="meta-pub">
                      Published at (RFC3339 or YYYY-MM-DD)
                    </label>
                    <input
                      id="meta-pub"
                      type="text"
                      className={`${INPUT_CLS} tabular-nums`}
                      placeholder="2026-12-31T08:00:00Z"
                      value={meta.publishedAt}
                      onChange={(e) => {
                        setMeta({ ...meta, publishedAt: e.target.value });
                        markDirty();
                      }}
                    />
                  </div>
                </div>

                <label className="inline-flex items-center gap-2 text-[0.86rem] font-semibold text-[var(--ink)] cursor-pointer pt-1">
                  <input
                    id="meta-sample"
                    type="checkbox"
                    checked={meta.isSample}
                    onChange={(e) => {
                      setMeta({ ...meta, isSample: e.target.checked });
                      markDirty();
                    }}
                  />
                  Mark as Sample (blocks broadcast sends and excludes from sitemap/welcome email)
                </label>
              </div>
            ) : null}
          </section>

          {/* Editorial Blocks */}
          <section className="grid gap-3">
            <h2 className="m-0 text-[1.15rem] font-bold">Editorial blocks</h2>
            <BlockEditor
              blocks={blocks}
              media={effectiveMedia}
              onChange={(next) => {
                setBlocks(next);
                markDirty();
              }}
              onUploadMedia={handleUploadMedia}
              onDeleteMedia={handleDeleteMedia}
            />
          </section>

          {/* Tech Events section */}
          <section
            id="issue-events-section"
            className="grid grid-cols-1 gap-3 pt-4 border-t border-[var(--border)] min-w-0"
          >
            <h2 className="m-0 text-[1.15rem] font-bold">Tech events</h2>

            {/* Import from OpenAjang */}
            <div className="rounded-[0.65rem] border border-[var(--border)] bg-[var(--secondary)] p-3 grid gap-2.5">
              <label className={LABEL_CLS} htmlFor="openajang-import-url">
                Import from OpenAjang
              </label>
              <div className="flex flex-wrap sm:flex-nowrap gap-2">
                <input
                  id="openajang-import-url"
                  type="url"
                  className={INPUT_CLS}
                  placeholder="Paste an event page URL, event.openajang.json, or events.atom feed"
                  value={openAjangInput}
                  onChange={(e) => {
                    setOpenAjangInput(e.target.value);
                    if (importError) setImportError(null);
                    if (importWarnings.length > 0) setImportWarnings([]);
                    if (importedNotice) setImportedNotice(null);
                    if (discoveredFeed) setDiscoveredFeed(null);
                    if (discoveredFeedLinks.length > 0) setDiscoveredFeedLinks([]);
                  }}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' && !importingOA && importingFeedUrl === null) {
                      e.preventDefault();
                      void handleImportOpenAjang();
                    }
                  }}
                />
                {importingOA || importingFeedUrl !== null ? (
                  <button
                    type="button"
                    className={`${BTN_SECONDARY} whitespace-nowrap`}
                    onClick={cancelOpenAjangImport}
                  >
                    <X size={14} />
                    Cancel
                  </button>
                ) : (
                  <button
                    type="button"
                    className={`${BTN_SECONDARY} whitespace-nowrap`}
                    disabled={!openAjangInput.trim()}
                    onClick={() => void handleImportOpenAjang()}
                  >
                    <Download size={14} />
                    Import
                  </button>
                )}
              </div>

              {importError ? (
                <p role="alert" className="m-0 text-[0.82rem] text-[var(--danger)]">
                  {importError}
                </p>
              ) : null}

              {importedNotice ? (
                <div
                  role="status"
                  className="flex flex-wrap items-center gap-2 text-[0.82rem] text-[var(--ink)]"
                >
                  <span>
                    Added <strong>{importedNotice.title}</strong>
                  </span>
                  {importedNotice.status === 'cancelled' ? (
                    <StatusPill tone="danger">Cancelled</StatusPill>
                  ) : importedNotice.status === 'postponed' ? (
                    <StatusPill tone="warn">Postponed</StatusPill>
                  ) : importedNotice.status === 'rescheduled' ? (
                    <StatusPill tone="warn">Rescheduled</StatusPill>
                  ) : importedNotice.status === 'moved_online' ? (
                    <StatusPill tone="warn">Moved online</StatusPill>
                  ) : null}
                  {importedNotice.registrationUrl ? (
                    <a
                      href={importedNotice.registrationUrl}
                      target="_blank"
                      rel="noreferrer"
                      className="inline-flex items-center gap-1 text-[0.78rem] text-[var(--accent-strong)]"
                    >
                      Registration link
                      <ExternalLink size={11} />
                    </a>
                  ) : null}
                </div>
              ) : null}

              {importWarnings.length > 0 ? (
                <ul className="m-0 p-2.5 pl-6 rounded-[0.45rem] border border-[var(--gold-warm)] bg-[var(--surface)] text-[0.8rem] text-[var(--ink)] grid gap-1">
                  {importWarnings.map((warning, i) => (
                    <li key={`${warning}-${i}`}>{warning}</li>
                  ))}
                </ul>
              ) : null}

              {discoveredFeed && discoveredFeed.entries.length > 0 ? (
                <div className="rounded-[0.5rem] border border-[var(--border)] bg-[var(--surface)] overflow-hidden">
                  <div className="px-3 py-2 border-b border-[var(--border)] flex items-center justify-between gap-2">
                    <span className="text-[0.8rem] font-semibold text-[var(--ink)] truncate">
                      {discoveredFeed.title || 'Discovered Atom feed'} ({discoveredFeed.entries.length})
                    </span>
                    <button
                      type="button"
                      className={BTN_ICON}
                      aria-label="Close discovered feed list"
                      onClick={() => {
                        setDiscoveredFeed(null);
                        setDiscoveredFeedLinks([]);
                      }}
                    >
                      <X size={13} />
                    </button>
                  </div>
                  <div className="divide-y divide-[var(--border)] max-h-[260px] overflow-y-auto">
                    {discoveredFeed.entries.map((entry, idx) => {
                      const targetUrl = entry.documentUrl || entry.eventUrl || '';
                      const isBusy = importingFeedUrl === targetUrl && Boolean(targetUrl);
                      return (
                        <button
                          key={entry.id || `${entry.title}-${idx}`}
                          type="button"
                          disabled={!targetUrl || importingFeedUrl !== null}
                          onClick={() => void importOpenAjangUrl(targetUrl, true)}
                          className="w-full text-left px-3 py-2.5 bg-transparent border-0 cursor-pointer hover:bg-[var(--secondary)] disabled:opacity-50 disabled:cursor-not-allowed grid gap-0.5 transition-colors"
                        >
                          <div className="flex items-center justify-between gap-2">
                            <span className="text-[0.86rem] font-semibold text-[var(--ink)] truncate">
                              {entry.title}
                            </span>
                            <span className="text-[0.72rem] text-[var(--ink-muted)] tabular-nums shrink-0">
                              {isBusy
                                ? 'Importing…'
                                : entry.updatedAt
                                  ? formatShortTimestamp(entry.updatedAt)
                                  : entry.documentUrl
                                    ? 'OpenAjang'
                                    : 'Page'}
                            </span>
                          </div>
                          {entry.summary ? (
                            <span className="text-[0.78rem] text-[var(--ink-muted)] line-clamp-2">
                              {entry.summary}
                            </span>
                          ) : null}
                        </button>
                      );
                    })}
                  </div>
                </div>
              ) : !discoveredFeed && discoveredFeedLinks.length > 0 ? (
                <div className="rounded-[0.5rem] border border-[var(--border)] bg-[var(--surface)] overflow-hidden">
                  <div className="px-3 py-2 border-b border-[var(--border)] flex items-center justify-between gap-2">
                    <span className="text-[0.8rem] font-semibold text-[var(--ink)]">
                      Discovered feeds ({discoveredFeedLinks.length})
                    </span>
                    <button
                      type="button"
                      className={BTN_ICON}
                      aria-label="Close discovered feeds"
                      onClick={() => setDiscoveredFeedLinks([])}
                    >
                      <X size={13} />
                    </button>
                  </div>
                  <div className="divide-y divide-[var(--border)]">
                    {discoveredFeedLinks.map((fl) => (
                      <button
                        key={fl.url}
                        type="button"
                        disabled={importingFeedUrl !== null}
                        onClick={() => void importOpenAjangUrl(fl.url, false)}
                        className="w-full text-left px-3 py-2 bg-transparent border-0 cursor-pointer hover:bg-[var(--secondary)] disabled:opacity-50 text-[0.82rem] truncate transition-colors"
                      >
                        {fl.title || fl.url}
                      </button>
                    ))}
                  </div>
                </div>
              ) : null}
            </div>

            {/* Attach existing published event or add external */}
            <div className="flex flex-wrap gap-2 min-w-0">
              <select
                className={`${SELECT_CLS} flex-1 min-w-0 w-full sm:w-auto sm:min-w-[200px]`}
                aria-label="Select published event"
                value={selectedLocalEventId}
                onChange={(e) => setSelectedLocalEventId(e.target.value)}
              >
                <option value="">Link an existing published event…</option>
                {issue.availableEvents.map((ev) => (
                  <option key={ev.id} value={ev.id}>
                    {ev.title}
                  </option>
                ))}
              </select>
              <button
                type="button"
                className={BTN_SECONDARY}
                disabled={!selectedLocalEventId}
                onClick={handleAddLocalEvent}
              >
                <Plus size={14} />
                Link event
              </button>
              <button
                type="button"
                className={BTN_SECONDARY}
                onClick={handleAddExternalEvent}
              >
                <Plus size={14} />
                Add external
              </button>
            </div>

            {events.length > 0 ? (
              <div className="grid gap-2.5">
                {events.map((ev, idx) => (
                  <div
                    key={ev.id || `ev-draft-${idx}`}
                    className="rounded-[0.65rem] border border-[var(--border)] bg-[var(--surface)] p-3 grid gap-2"
                  >
                    <div className="flex items-center justify-between gap-2">
                      <div className="flex items-center gap-2">
                        <StatusPill tone={ev.scope === 'davao' ? 'good' : 'neutral'}>
                          {scopeLabel(ev.scope)}
                        </StatusPill>
                        {ev.eventId ? (
                          <span className="text-[0.76rem] text-[var(--ink-muted)]">
                            Linked local event
                          </span>
                        ) : null}
                      </div>
                      <div className="flex items-center gap-1">
                        <button
                          type="button"
                          className={BTN_ICON}
                          disabled={idx === 0}
                          aria-label={`Move event ${idx + 1} up`}
                          onClick={() => moveEvent(idx, idx - 1)}
                        >
                          <ArrowUp size={13} />
                        </button>
                        <button
                          type="button"
                          className={BTN_ICON}
                          disabled={idx === events.length - 1}
                          aria-label={`Move event ${idx + 1} down`}
                          onClick={() => moveEvent(idx, idx + 1)}
                        >
                          <ArrowDown size={13} />
                        </button>
                        <button
                          type="button"
                          className={`${BTN_ICON} hover:text-[var(--danger)] hover:border-[var(--danger)]`}
                          aria-label={`Remove event ${idx + 1}`}
                          onClick={() => {
                            setEvents((prev) => prev.filter((_, i) => i !== idx));
                            markDirty();
                          }}
                        >
                          <Trash2 size={13} />
                        </button>
                      </div>
                    </div>

                    <div className="grid sm:grid-cols-[1fr_110px] gap-2">
                      <input
                        type="text"
                        className={INPUT_CLS}
                        aria-label="Event title"
                        placeholder="Event title"
                        value={ev.title}
                        onChange={(e) => {
                          const next = [...events];
                          next[idx] = { ...ev, title: e.target.value };
                          setEvents(next);
                          markDirty();
                        }}
                      />
                      <select
                        className={`${SELECT_CLS} w-full`}
                        aria-label="Event scope"
                        value={ev.scope}
                        onChange={(e) => {
                          const next = [...events];
                          next[idx] = {
                            ...ev,
                            scope: e.target.value as 'davao' | 'ph' | 'online',
                          };
                          setEvents(next);
                          markDirty();
                        }}
                      >
                        <option value="davao">Davao</option>
                        <option value="ph">PH</option>
                        <option value="online">Online</option>
                      </select>
                    </div>

                    <div className="grid sm:grid-cols-2 gap-2">
                      <input
                        type="text"
                        className={INPUT_CLS}
                        aria-label="Event date and time"
                        placeholder="When (e.g. Sat, Dec 19 · 6:00 PM)"
                        value={ev.whenLabel}
                        onChange={(e) => {
                          const next = [...events];
                          next[idx] = { ...ev, whenLabel: e.target.value };
                          setEvents(next);
                          markDirty();
                        }}
                      />
                      <input
                        type="text"
                        className={INPUT_CLS}
                        aria-label="Event location"
                        placeholder="Location"
                        value={ev.locationLabel}
                        onChange={(e) => {
                          const next = [...events];
                          next[idx] = { ...ev, locationLabel: e.target.value };
                          setEvents(next);
                          markDirty();
                        }}
                      />
                    </div>

                    <div className="grid sm:grid-cols-2 gap-2">
                      <input
                        type="url"
                        className={INPUT_CLS}
                        aria-label="Event URL"
                        placeholder="https://..."
                        value={ev.url}
                        onChange={(e) => {
                          const next = [...events];
                          next[idx] = { ...ev, url: e.target.value };
                          setEvents(next);
                          markDirty();
                        }}
                      />
                      <input
                        type="text"
                        className={INPUT_CLS}
                        aria-label="Event organizer"
                        placeholder="Organizer"
                        value={ev.organizer}
                        onChange={(e) => {
                          const next = [...events];
                          next[idx] = { ...ev, organizer: e.target.value };
                          setEvents(next);
                          markDirty();
                        }}
                      />
                    </div>

                    <input
                      type="text"
                      className={INPUT_CLS}
                      aria-label="Event note"
                      placeholder="Short note (optional)"
                      value={ev.note}
                      onChange={(e) => {
                        const next = [...events];
                        next[idx] = { ...ev, note: e.target.value };
                        setEvents(next);
                        markDirty();
                      }}
                    />
                  </div>
                ))}
              </div>
            ) : null}
          </section>

          {/* Built in Davao section */}
          <section
            id="issue-projects-section"
            className="grid grid-cols-1 gap-3 pt-4 border-t border-[var(--border)] min-w-0"
          >
            <h2 className="m-0 text-[1.15rem] font-bold">Built in Davao</h2>

            <div className="flex flex-wrap gap-2 min-w-0">
              <select
                className={`${SELECT_CLS} flex-1 min-w-0 w-full sm:w-auto sm:min-w-[200px]`}
                aria-label="Select featured project"
                value={selectedProjectId}
                onChange={(e) => setSelectedProjectId(e.target.value)}
              >
                <option value="">Attach a featured project…</option>
                {issue.availableProjects
                  .filter((p) => !featuredIds.includes(p.id))
                  .map((p) => (
                    <option key={p.id} value={p.id}>
                      {p.name}
                      {p.isSample && !/\(sample\)/i.test(p.name) ? ' (Sample)' : ''}
                    </option>
                  ))}
              </select>
              <button
                type="button"
                className={BTN_SECONDARY}
                disabled={!selectedProjectId}
                onClick={handleAttachProject}
              >
                <Plus size={14} />
                Attach
              </button>
            </div>

            {featuredIds.length > 0 ? (
              <div className="rounded-[0.65rem] border border-[var(--border)] bg-[var(--surface)] divide-y divide-[var(--border)] min-w-0 overflow-hidden">
                {featuredIds.map((pid, idx) => {
                  const proj = issue.availableProjects.find((p) => p.id === pid);
                  return (
                    <div key={pid} className="p-3 flex items-center justify-between gap-2 min-w-0">
                      <div className="min-w-0">
                        <p className="m-0 font-semibold text-[0.92rem] truncate">
                          {proj?.name || pid}
                        </p>
                        {proj?.builder ? (
                          <p className="m-0 text-[0.78rem] text-[var(--ink-muted)] truncate">
                            Built by {proj.builder}
                          </p>
                        ) : null}
                      </div>
                      <div className="flex items-center gap-1 shrink-0">
                        <button
                          type="button"
                          className={BTN_ICON}
                          disabled={idx === 0}
                          aria-label="Move project up"
                          onClick={() => moveProject(idx, idx - 1)}
                        >
                          <ArrowUp size={13} />
                        </button>
                        <button
                          type="button"
                          className={BTN_ICON}
                          disabled={idx === featuredIds.length - 1}
                          aria-label="Move project down"
                          onClick={() => moveProject(idx, idx + 1)}
                        >
                          <ArrowDown size={13} />
                        </button>
                        <button
                          type="button"
                          className={`${BTN_ICON} hover:text-[var(--danger)] hover:border-[var(--danger)]`}
                          aria-label="Detach project"
                          onClick={() => {
                            setFeaturedIds((prev) => prev.filter((id) => id !== pid));
                            markDirty();
                          }}
                        >
                          <Trash2 size={13} />
                        </button>
                      </div>
                    </div>
                  );
                })}
              </div>
            ) : null}
          </section>
        </div>

        {/* RIGHT PANE: Sticky Preview */}
        <aside
          className={`min-[1100px]:sticky min-[1100px]:top-4 grid gap-3 min-w-0 ${
            narrowPane === 'edit' ? 'hidden min-[1100px]:grid' : ''
          }`}
        >
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div
              className="inline-flex rounded-[0.5rem] border border-[var(--border)] bg-[var(--secondary)] p-0.5"
              role="tablist"
              aria-label="Preview format"
            >
              {(
                [
                  { id: 'web', label: 'Web' },
                  { id: 'desktop', label: 'Email desktop' },
                  { id: 'mobile', label: 'Email mobile' },
                  { id: 'text', label: 'Plain text' },
                ] as const
              ).map((tab) => (
                <button
                  key={tab.id}
                  type="button"
                  role="tab"
                  aria-selected={previewMode === tab.id}
                  onClick={() => setPreviewMode(tab.id)}
                  className={`px-2.5 py-1 rounded-[0.38rem] text-[0.8rem] font-semibold border-0 cursor-pointer transition-colors ${
                    previewMode === tab.id
                      ? 'bg-[var(--surface)] text-[var(--accent-strong)]'
                      : 'bg-transparent text-[var(--ink-muted)] hover:text-[var(--ink)]'
                  }`}
                >
                  {tab.label}
                </button>
              ))}
            </div>

            <span
              className={`text-[0.78rem] font-semibold tabular-nums ${
                overClip
                  ? 'text-[var(--danger)]'
                  : nearClip
                    ? 'text-[var(--ink)] underline decoration-[var(--gold-warm)]'
                    : 'text-[var(--ink-muted)]'
              }`}
              title="Gmail clips email HTML above roughly 102 KB"
            >
              {previewLoading ? 'Rendering…' : `${formatBytesKB(htmlBytes)} / 102 KB`}
            </span>
          </div>

          {preview?.subject ? (
            <div className="px-3 py-2 rounded-[0.5rem] border border-[var(--border)] bg-[var(--surface)] text-[0.82rem]">
              <span className="text-[var(--ink-muted)] font-semibold">Subject: </span>
              <span className="text-[var(--ink)]">{preview.subject}</span>
            </div>
          ) : null}

          {previewError ? (
            <div
              role="alert"
              className="rounded-[0.65rem] border border-[var(--danger)] px-3.5 py-2.5 text-[0.86rem] text-[var(--danger)]"
            >
              {previewError}
            </div>
          ) : null}

          <div className="rounded-[0.75rem] border border-[var(--border)] bg-[var(--surface)] overflow-hidden min-h-[520px]">
            {previewMode === 'web' ? (
              <div className="p-5 grid gap-4 bg-[var(--bg)]">
                <header className="grid gap-1.5">
                  <p className="m-0 text-[0.85rem] font-semibold text-[var(--accent-strong)] tabular-nums">
                    Issue #{String(Number(meta.issueNumber) || 0).padStart(2, '0')}
                    {meta.isSample ? ' · Sample' : ''}
                  </p>
                  <h2 className="m-0 text-[1.55rem] font-bold leading-[1.2]">{meta.title}</h2>
                  {meta.summary ? (
                    <p className="m-0 text-[0.95rem] text-[var(--ink-muted)]">{meta.summary}</p>
                  ) : null}
                </header>
                <IssueBlocks document={webDoc} mediaUrls={issue.mediaUrls} />
                {events.length > 0 ? (
                  <div className="pt-3 border-t border-[var(--border)] grid gap-2">
                    <h3 className="m-0 text-[1.1rem] font-bold">Tech events</h3>
                    {events.map((ev, i) => (
                      <div
                        key={ev.id || i}
                        className="rounded-[0.6rem] border border-[var(--border)] bg-[var(--surface)] p-3 text-[0.88rem]"
                      >
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="font-bold">{ev.title || 'Untitled event'}</span>
                          <StatusPill>{scopeLabel(ev.scope)}</StatusPill>
                        </div>
                        <p className="m-0 mt-1 text-[var(--ink-muted)]">
                          {[ev.whenLabel, ev.locationLabel].filter(Boolean).join(' · ')}
                        </p>
                      </div>
                    ))}
                  </div>
                ) : null}
                {previewProjects.length > 0 ? (
                  <div className="pt-3 border-t border-[var(--border)] grid gap-2">
                    <h3 className="m-0 text-[1.1rem] font-bold">Built in Davao</h3>
                    {previewProjects.map((project) => (
                      <div
                        key={project.id}
                        className="rounded-[0.6rem] border border-[var(--border)] bg-[var(--surface)] p-3 text-[0.88rem] grid gap-1"
                      >
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <span className="font-bold">{project.name}</span>
                          {project.isSample ? <StatusPill tone="warn">Sample</StatusPill> : null}
                        </div>
                        {project.builder ? (
                          <p className="m-0 text-[0.8rem] text-[var(--ink-muted)]">
                            Built by {project.builder}
                          </p>
                        ) : null}
                        {project.summary ? (
                          <p className="m-0 text-[var(--ink)]">{project.summary}</p>
                        ) : null}
                      </div>
                    ))}
                  </div>
                ) : null}
              </div>
            ) : null}

            {previewMode === 'desktop' || previewMode === 'mobile' ? (
              <div className="bg-[var(--secondary)] flex justify-center p-2">
                <iframe
                  title={`Email ${previewMode} preview`}
                  sandbox="allow-same-origin"
                  srcDoc={preview?.html || '<p style="font-family:sans-serif;padding:16px">Loading preview…</p>'}
                  className="border border-[var(--border)] bg-[#F0FFEF] rounded-[0.5rem] h-[640px]"
                  style={{ width: previewMode === 'mobile' ? '375px' : '100%' }}
                />
              </div>
            ) : null}

            {previewMode === 'text' ? (
              <pre className="m-0 p-4 text-[0.82rem] leading-[1.55] font-mono whitespace-pre-wrap break-words text-[var(--ink)] bg-[var(--bg)] max-h-[640px] overflow-auto">
                {preview?.text || ''}
              </pre>
            ) : null}
          </div>

          <div className="flex items-center justify-between text-[0.78rem] text-[var(--ink-muted)]">
            <span>
              {blockers.length > 0 ? (
                <span className="text-[var(--danger)] font-semibold">
                  {blockers.length} preflight blocker{blockers.length === 1 ? '' : 's'}
                </span>
              ) : (
                <span className="text-[var(--accent-strong)] font-semibold">
                  No preflight blockers
                </span>
              )}
              {warnings.length > 0 ? ` · ${warnings.length} warning${warnings.length === 1 ? '' : 's'}` : ''}
            </span>
            {meta.status === 'published' ? (
              <a
                href={`/newsletter/${encodeURIComponent(meta.slug)}`}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1"
              >
                Open public page
                <ExternalLink size={12} />
              </a>
            ) : null}
          </div>
        </aside>
      </div>

      {/* Send Test Email dialog */}
      {testDialogOpen ? (
        <div
          role="dialog"
          aria-modal="true"
          aria-labelledby="test-email-title"
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4 overflow-y-auto"
          onClick={(e) => {
            if (e.target === e.currentTarget) setTestDialogOpen(false);
          }}
        >
          <form
            onSubmit={handleSendTest}
            className="w-full max-w-[28rem] rounded-[0.85rem] border border-[var(--border)] bg-[var(--bg)] p-5 grid gap-4"
          >
            <div className="flex items-start justify-between gap-2">
              <h2 id="test-email-title" className="m-0 text-[1.2rem] font-bold">
                Send test email
              </h2>
              <button
                type="button"
                className={BTN_ICON}
                aria-label="Close test email dialog"
                onClick={() => setTestDialogOpen(false)}
              >
                <X size={15} />
              </button>
            </div>

            {!resendConfigured ? (
              <p className="m-0 text-[0.85rem] text-[var(--danger)]">
                RESEND_API_KEY is not configured on this server.
              </p>
            ) : null}

            <div>
              <label className={LABEL_CLS} htmlFor="test-email-to">
                Recipient email
              </label>
              <input
                id="test-email-to"
                type="email"
                required
                className={INPUT_CLS}
                value={testEmailTo}
                placeholder="editor@webdavao.org"
                onChange={(e) => setTestEmailTo(e.target.value)}
              />
            </div>

            {testNotice ? (
              <p role="status" className="m-0 text-[0.86rem] text-[var(--accent-strong)]">
                {testNotice}
              </p>
            ) : null}
            {testError ? (
              <p role="alert" className="m-0 text-[0.86rem] text-[var(--danger)]">
                {testError}
              </p>
            ) : null}

            <div className="flex justify-end gap-2 pt-2 border-t border-[var(--border)]">
              <button
                type="button"
                className={BTN_SECONDARY}
                onClick={() => setTestDialogOpen(false)}
              >
                Close
              </button>
              <button
                type="submit"
                className={BTN_PRIMARY}
                disabled={testBusy || !resendConfigured}
              >
                <Mail size={14} />
                {testBusy ? 'Sending…' : 'Send test'}
              </button>
            </div>
          </form>
        </div>
      ) : null}

      {/* Preflight & Send Broadcast dialog */}
      {sendDialogOpen ? (
        <div
          role="dialog"
          aria-modal="true"
          aria-labelledby="preflight-send-title"
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4 overflow-y-auto"
          onClick={(e) => {
            if (e.target === e.currentTarget) setSendDialogOpen(false);
          }}
        >
          <form
            onSubmit={handleBroadcast}
            className="w-full max-w-[34rem] rounded-[0.85rem] border border-[var(--border)] bg-[var(--bg)] p-5 grid gap-4 my-auto"
          >
            <div className="flex items-start justify-between gap-2">
              <div className="grid gap-0.5">
                <h2 id="preflight-send-title" className="m-0 text-[1.25rem] font-bold">
                  Preflight &amp; send broadcast
                </h2>
                <p className="m-0 text-[0.84rem] text-[var(--ink-muted)] tabular-nums">
                  {formatBytesKB(htmlBytes)} HTML · {meta.slug}
                </p>
              </div>
              <button
                type="button"
                className={BTN_ICON}
                aria-label="Close send dialog"
                onClick={() => setSendDialogOpen(false)}
              >
                <X size={15} />
              </button>
            </div>

            <div className="rounded-[0.55rem] border border-[var(--border)] bg-[var(--secondary)] px-3 py-2 text-[0.84rem]">
              <span className="font-semibold text-[var(--ink)]">Subject: </span>
              <span className="text-[var(--ink)]">
                {preview?.subject ||
                  meta.emailSubject.trim() ||
                  `webDavao Newsletter #${String(Number(meta.issueNumber) || 0).padStart(2, '0')}: ${meta.title}`}
              </span>
              {!meta.emailSubject.trim() ? (
                <span className="text-[var(--ink-muted)]"> (default)</span>
              ) : null}
            </div>

            {!resendConfigured || !audienceConfigured ? (
              <div className="rounded-[0.55rem] border border-[var(--danger)] px-3 py-2 text-[0.84rem] text-[var(--danger)]">
                RESEND_API_KEY and RESEND_AUDIENCE_ID must both be configured before broadcasting.
              </div>
            ) : null}

            {/* Blockers */}
            {blockers.length > 0 ? (
              <div className="rounded-[0.6rem] border border-[var(--danger)] p-3 grid gap-1.5">
                <p className="m-0 text-[0.86rem] font-bold text-[var(--danger)] flex items-center gap-1.5">
                  <AlertTriangle size={15} />
                  Blockers ({blockers.length}) — must fix before sending
                </p>
                <ul className="m-0 pl-5 text-[0.84rem] text-[var(--danger)] grid gap-1">
                  {blockers.map((b, i) => {
                    const jumpable =
                      b.code === 'empty_title' ||
                      b.code === 'empty_summary' ||
                      b.code === 'not_published' ||
                      b.code === 'sample_issue' ||
                      b.code === 'invalid_event_url' ||
                      b.code === 'invalid_project_url' ||
                      ((b.code === 'missing_image_alt' || b.code === 'invalid_block_url') &&
                        Boolean(b.blockId));
                    return (
                      <li key={`${b.code}-${i}`}>
                        {jumpable ? (
                          <button
                            type="button"
                            onClick={() => jumpToBlocker(b.code, b.blockId)}
                            className="bg-transparent border-0 p-0 text-left text-[var(--danger)] underline underline-offset-[3px] cursor-pointer font-medium"
                          >
                            {b.message}
                          </button>
                        ) : (
                          b.message
                        )}
                      </li>
                    );
                  })}
                </ul>
              </div>
            ) : (
              <div className="rounded-[0.6rem] border border-[var(--accent-strong)]/40 bg-[var(--secondary)] px-3 py-2 text-[0.86rem] text-[var(--accent-strong)] font-semibold flex items-center gap-1.5">
                <CheckCircle2 size={15} />
                All hard preflight checks passed.
              </div>
            )}

            {/* Warnings */}
            {warnings.length > 0 ? (
              <div className="rounded-[0.6rem] border border-[var(--gold-warm)] p-3 grid gap-2">
                <p className="m-0 text-[0.86rem] font-bold text-[var(--ink)]">
                  Warnings ({warnings.length})
                </p>
                <ul className="m-0 pl-5 text-[0.84rem] text-[var(--ink-muted)] grid gap-1">
                  {warnings.map((w, i) => (
                    <li key={`${w.code}-${i}`}>{w.message}</li>
                  ))}
                </ul>
                <label className="inline-flex items-center gap-2 text-[0.84rem] font-semibold text-[var(--ink)] cursor-pointer pt-1">
                  <input
                    type="checkbox"
                    checked={warnAck}
                    onChange={(e) => setWarnAck(e.target.checked)}
                  />
                  I reviewed these warnings and want to proceed.
                </label>
              </div>
            ) : null}

            {/* Schedule vs Now */}
            <fieldset className="border-0 p-0 m-0 grid gap-2">
              <legend className={LABEL_CLS}>Delivery timing</legend>
              <div className="flex flex-wrap gap-3">
                <label className="inline-flex items-center gap-2 text-[0.88rem] cursor-pointer">
                  <input
                    type="radio"
                    name="sendMode"
                    checked={sendMode === 'now'}
                    onChange={() => setSendMode('now')}
                  />
                  Send now
                </label>
                <label className="inline-flex items-center gap-2 text-[0.88rem] cursor-pointer">
                  <input
                    type="radio"
                    name="sendMode"
                    checked={sendMode === 'schedule'}
                    onChange={() => setSendMode('schedule')}
                  />
                  Schedule for later (Asia/Manila)
                </label>
              </div>
              {sendMode === 'schedule' ? (
                <div className="grid gap-1.5">
                  <input
                    type="datetime-local"
                    required
                    aria-label="Scheduled date and time in Asia/Manila"
                    className={`${INPUT_CLS} tabular-nums`}
                    value={scheduleManila}
                    onChange={(e) => setScheduleManila(e.target.value)}
                  />
                  {(() => {
                    const utcIso = manilaLocalToUtcIso(scheduleManila);
                    if (!scheduleManila) {
                      return (
                        <p className="m-0 text-[0.78rem] text-[var(--ink-muted)]">
                          Entered in Asia/Manila (UTC+8). Resend requires a time at least 1 minute in the future.
                        </p>
                      );
                    }
                    if (!utcIso) {
                      return (
                        <p className="m-0 text-[0.78rem] text-[var(--danger)]">
                          Enter a valid date and time.
                        </p>
                      );
                    }
                    const tooSoon = new Date(utcIso).getTime() <= Date.now() + 60_000;
                    return (
                      <p
                        className={`m-0 text-[0.78rem] tabular-nums ${
                          tooSoon ? 'text-[var(--danger)]' : 'text-[var(--ink-muted)]'
                        }`}
                      >
                        {formatShortTimestamp(utcIso)} PHT →{' '}
                        {utcIso.replace('T', ' ').slice(0, 16)} UTC
                        {tooSoon ? ' · must be at least 1 minute in the future.' : ' · ready.'}
                      </p>
                    );
                  })()}
                </div>
              ) : null}
            </fieldset>

            {/* Explicit confirmation */}
            <div>
              <label className={LABEL_CLS} htmlFor="confirm-send-input">
                Type <code>{meta.slug}</code> or <code>{expectedSendPhrase}</code> to confirm
              </label>
              <input
                id="confirm-send-input"
                type="text"
                className={INPUT_CLS}
                placeholder={meta.slug}
                value={confirmText}
                onChange={(e) => setConfirmText(e.target.value)}
              />
            </div>

            {sendError ? (
              <p role="alert" className="m-0 text-[0.86rem] text-[var(--danger)]">
                {sendError}
              </p>
            ) : null}

            <div className="flex justify-end gap-2 pt-2 border-t border-[var(--border)]">
              <button
                type="button"
                className={BTN_SECONDARY}
                onClick={() => setSendDialogOpen(false)}
              >
                Cancel
              </button>
              <button
                type="submit"
                className={BTN_PRIMARY}
                disabled={
                  sendBusy ||
                  !resendConfigured ||
                  !audienceConfigured ||
                  blockers.length > 0 ||
                  (warnings.length > 0 && !warnAck) ||
                  !confirmMatches
                }
              >
                <Send size={14} />
                {sendBusy
                  ? 'Sending…'
                  : sendMode === 'schedule'
                    ? 'Schedule broadcast'
                    : 'Send broadcast'}
              </button>
            </div>
          </form>
        </div>
      ) : null}

      {/* Unsaved changes navigation confirmation dialog */}
      {blocker.status === 'blocked' ? (
        <div
          role="dialog"
          aria-modal="true"
          aria-labelledby="unsaved-changes-title"
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4 overflow-y-auto"
          onClick={(e) => {
            if (e.target === e.currentTarget) blocker.reset();
          }}
        >
          <div className="w-full max-w-[28rem] rounded-[0.85rem] border border-[var(--border)] bg-[var(--bg)] p-5 grid gap-4">
            <div className="grid gap-1">
              <h2 id="unsaved-changes-title" className="m-0 text-[1.2rem] font-bold">
                Unsaved changes
              </h2>
              <p className="m-0 text-[0.88rem] text-[var(--ink-muted)]">
                You have unsaved edits in this issue. Save them before leaving, discard them, or stay on this page.
              </p>
            </div>

            {saveError ? (
              <p role="alert" className="m-0 text-[0.84rem] text-[var(--danger)]">
                {saveError}
              </p>
            ) : null}

            <div className="flex flex-wrap items-center justify-end gap-2 pt-2 border-t border-[var(--border)]">
              <button
                type="button"
                className={BTN_SECONDARY}
                disabled={leavingSaveBusy}
                onClick={() => blocker.reset()}
              >
                Stay
              </button>
              <button
                type="button"
                className={BTN_DANGER}
                disabled={leavingSaveBusy}
                onClick={() => {
                  bypassBlockerRef.current = true;
                  dirtyRef.current = false;
                  setDirty(false);
                  blocker.proceed();
                }}
              >
                Discard changes
              </button>
              <button
                type="button"
                className={BTN_PRIMARY}
                disabled={leavingSaveBusy}
                onClick={async () => {
                  setLeavingSaveBusy(true);
                  const saved = await handleSave();
                  setLeavingSaveBusy(false);
                  if (saved) {
                    bypassBlockerRef.current = true;
                    dirtyRef.current = false;
                    blocker.proceed();
                  }
                }}
              >
                <Save size={14} />
                {leavingSaveBusy ? 'Saving…' : 'Save & leave'}
              </button>
            </div>
          </div>
        </div>
      ) : null}
    </div>
  );
}
