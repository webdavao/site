import type { IssueDocument } from './blocks';
import type { FeaturedProject, IssueEvent } from './types';

export interface AdminUser {
  id: string;
  email: string;
}

export interface AdminAuthState {
  ok: true;
  user: AdminUser;
  resendConfigured: boolean;
  audienceConfigured: boolean;
  replyTo: string;
  origin?: string;
}

export interface AdminIssueListItem {
  id: string;
  slug: string;
  issueNumber: number;
  title: string;
  summary: string;
  status: 'draft' | 'published';
  sendState: 'unsent' | 'scheduled' | 'sent' | 'needs_reconciliation';
  publishedAt: string;
  scheduledFor?: string;
  sentAt?: string;
  resendBroadcastId?: string;
  isSample: boolean;
  picksCount: number;
  eventsCount: number;
  projectsCount: number;
  blocksCount: number;
  mediaCount: number;
  updatedAt: string;
}

export interface AdminIssuesResponse {
  items: AdminIssueListItem[];
  counts: {
    total: number;
    draft: number;
    published: number;
    scheduled: number;
    sent: number;
    needs_reconciliation: number;
  };
}

export interface AdminMediaItem {
  filename: string;
  url: string;
  emailUrl: string;
  inUse: boolean;
}

export interface AdminIssueEventItem {
  id?: string;
  eventId?: string;
  title: string;
  url: string;
  whenLabel: string;
  locationLabel: string;
  scope: 'davao' | 'ph' | 'online';
  organizer: string;
  note: string;
  openajangUrl?: string;
  icsUrl?: string;
  localEventSlug?: string;
  posterUrl?: string;
  localEventOpenAjangUrl?: string;
  localEventIcsUrl?: string;
  sort?: number;
}

export interface AdminEventOption {
  id: string;
  slug: string;
  title: string;
  whenLabel: string;
  locationLabel: string;
  organizer: string;
  published: boolean;
}

export interface AdminProjectOption {
  id: string;
  name: string;
  url: string;
  repoUrl: string;
  builder: string;
  summary: string;
  featured: boolean;
  isSample: boolean;
}

export interface AdminIssuePayload {
  id: string;
  slug: string;
  issueNumber: number;
  title: string;
  summary: string;
  intro: string;
  emailSubject: string;
  status: 'draft' | 'published';
  sendState: 'unsent' | 'scheduled' | 'sent' | 'needs_reconciliation';
  publishedAt: string;
  scheduledFor: string;
  sentAt: string;
  resendBroadcastId: string;
  isSample: boolean;
  document: IssueDocument;
  media: AdminMediaItem[];
  mediaUrls: Record<string, string>;
  events: AdminIssueEventItem[];
  featuredProjectIds: string[];
  featuredProjects: FeaturedProject[];
  availableEvents: AdminEventOption[];
  availableProjects: AdminProjectOption[];
  updatedAt: string;
}

export interface AdminIssuePatch {
  title?: string;
  issueNumber?: number;
  slug?: string;
  summary?: string;
  intro?: string;
  emailSubject?: string;
  status?: 'draft' | 'published';
  publishedAt?: string;
  isSample?: boolean;
  document?: IssueDocument;
  events?: Array<{
    id?: string;
    eventId?: string;
    title: string;
    url: string;
    whenLabel: string;
    locationLabel: string;
    scope: 'davao' | 'ph' | 'online';
    organizer: string;
    note: string;
    openajangUrl?: string;
    icsUrl?: string;
  }>;
  featuredProjectIds?: string[];
}

export interface PreflightIssue {
  code: string;
  severity: 'blocker' | 'warning';
  message: string;
  blockId?: string;
}

export interface PreflightReport {
  ok: boolean;
  blockers: PreflightIssue[] | null;
  warnings: PreflightIssue[] | null;
  issues: PreflightIssue[];
  htmlBytes: number;
}

export interface AdminPreviewResponse {
  web: {
    issueNumber: number;
    slug: string;
    title: string;
    summary: string;
    publishedAt: string;
    isSample: boolean;
    document: IssueDocument;
    mediaUrls?: Record<string, string>;
    events: IssueEvent[];
    featuredProjects: FeaturedProject[];
  };
  subject: string;
  html: string;
  text: string;
  htmlBytes: number;
  preflight: PreflightReport;
}

export interface AdminSubmission {
  id: string;
  kind: 'link' | 'project' | 'event' | 'idea';
  source: 'community' | 'editor';
  title: string;
  url: string;
  locationLabel: string;
  whenLabel: string;
  description: string;
  submitterName: string;
  submitterEmail: string;
  status: 'new' | 'reviewed' | 'featured' | 'archived';
  promotedRef: string;
  createdAt: string;
}

export interface AdminSyncHealthResponse {
  counts: {
    active: number;
    pending_confirm: number;
    pending_sync: number;
    sync_failed: number;
    unsubscribed: number;
    total: number;
  };
  rows: Array<{
    id: string;
    email: string;
    status: 'pending_sync' | 'sync_failed';
    syncAttempts: number;
    nextSyncAt: string;
    lastSyncError: string;
    confirmedAt: string;
  }>;
}

export interface AdminSubscriberRow {
  id: string;
  email: string;
  status: 'active' | 'pending_confirm' | 'pending_sync' | 'sync_failed' | 'unsubscribed';
  source: string;
  syncAttempts: number;
  nextSyncAt: string;
  lastSyncError: string;
  confirmedAt: string;
  createdAt: string;
}

export interface AdminSubscribersResponse {
  items: AdminSubscriberRow[];
  total: number;
  counts: AdminSyncHealthResponse['counts'];
}

export interface AdminSettings {
  cadenceAdjective: string;
  scheduleSentence: string;
  senderLocation: string;
  replyToEmail: string;
  noticeVersion: string;
}

export interface OpenAjangDraftEvent {
  title: string;
  url: string;
  whenLabel: string;
  locationLabel: string;
  scope: 'davao' | 'ph' | 'online';
  organizer: string;
  note: string;
  openajangUrl: string;
  icsUrl?: string;
  status?: string;
  statusNote?: string;
  registrationUrl?: string;
  imageUrl?: string;
  tags?: string[];
}

export interface OpenAjangFeedEntry {
  id: string;
  title: string;
  eventUrl?: string;
  documentUrl?: string;
  updatedAt?: string;
  summary?: string;
}

export interface OpenAjangDiscoveredFeed {
  title: string;
  url: string;
  entries: OpenAjangFeedEntry[];
}

export interface OpenAjangFeedLink {
  title?: string;
  url: string;
}

export interface OpenAjangProvenance {
  suppliedUrl: string;
  finalUrl: string;
  documentUrl?: string;
  sourceHost: string;
  redirectChain?: string[];
}

export interface OpenAjangResolveResult {
  kind: 'event' | 'feed';
  event?: OpenAjangDraftEvent;
  feed?: OpenAjangDiscoveredFeed;
  discoveredFeeds?: OpenAjangFeedLink[];
  warnings?: string[];
  provenance: OpenAjangProvenance;
}

export class AdminApiError extends Error {
  status: number;
  preflight?: PreflightReport;

  constructor(message: string, status: number, preflight?: PreflightReport) {
    super(message);
    this.name = 'AdminApiError';
    this.status = status;
    this.preflight = preflight;
  }
}

function isMutatingMethod(method: string): boolean {
  return method === 'POST' || method === 'PATCH' || method === 'PUT' || method === 'DELETE';
}

async function adminFetch<T>(path: string, init: RequestInit = {}): Promise<T> {
  const method = (init.method || 'GET').toUpperCase();
  const headers = new Headers(init.headers);
  headers.set('Accept', 'application/json');
  if (isMutatingMethod(method)) {
    headers.set('X-WebDavao-Admin', '1');
  }
  if (init.body && !(init.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }

  const res = await fetch(path, {
    ...init,
    method,
    headers,
    credentials: 'same-origin',
  });

  const text = await res.text();
  let data: unknown = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = null;
    }
  }

  if (!res.ok) {
    const obj = data && typeof data === 'object' ? (data as { error?: string; preflight?: PreflightReport }) : {};
    throw new AdminApiError(
      obj.error || `Request failed with status ${res.status}.`,
      res.status,
      obj.preflight,
    );
  }
  return data as T;
}

export const adminApi = {
  me: () => adminFetch<AdminAuthState>('/api/admin/auth/me'),
  login: (email: string, password: string) =>
    adminFetch<AdminAuthState>('/api/admin/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }),
  logout: () =>
    adminFetch<{ ok: true }>('/api/admin/auth/logout', { method: 'POST' }),

  listIssues: () => adminFetch<AdminIssuesResponse>('/api/admin/newsletter/issues'),
  createIssue: (payload: { title?: string; issueNumber?: number; slug?: string } = {}) =>
    adminFetch<AdminIssuePayload>('/api/admin/newsletter/issues', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  getIssue: (id: string) =>
    adminFetch<AdminIssuePayload>(`/api/admin/newsletter/issues/${encodeURIComponent(id)}`),
  patchIssue: (id: string, patch: AdminIssuePatch) =>
    adminFetch<AdminIssuePayload>(`/api/admin/newsletter/issues/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: JSON.stringify(patch),
    }),
  uploadMedia: (id: string, file: File) => {
    const form = new FormData();
    form.append('file', file);
    return adminFetch<{
      ok: true;
      filename: string;
      url: string;
      emailUrl: string;
      issue: AdminIssuePayload;
    }>(`/api/admin/newsletter/issues/${encodeURIComponent(id)}/media`, {
      method: 'POST',
      body: form,
    });
  },
  deleteMedia: (id: string, filename: string) =>
    adminFetch<{ ok: true; issue: AdminIssuePayload }>(
      `/api/admin/newsletter/issues/${encodeURIComponent(id)}/media/${encodeURIComponent(filename)}`,
      { method: 'DELETE' },
    ),
  previewIssue: (id: string, overrides?: AdminIssuePatch) =>
    adminFetch<AdminPreviewResponse>(
      `/api/admin/newsletter/issues/${encodeURIComponent(id)}/preview`,
      {
        method: 'POST',
        body: JSON.stringify(overrides || {}),
      },
    ),
  sendTestEmail: (id: string, to: string) =>
    adminFetch<{ ok: true; emailId: string; to: string }>(
      `/api/admin/newsletter/issues/${encodeURIComponent(id)}/test-email`,
      {
        method: 'POST',
        body: JSON.stringify({ to }),
      },
    ),
  sendBroadcast: (
    id: string,
    payload: { confirmSlug?: string; confirmText?: string; scheduledAt?: string },
  ) =>
    adminFetch<{
      ok: true;
      broadcastId: string;
      sendState: string;
      sentAt?: string;
      scheduledFor?: string;
      preflight: PreflightReport;
    }>(`/api/admin/newsletter/issues/${encodeURIComponent(id)}/send`, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  reconcileBroadcast: (id: string) =>
    adminFetch<{
      ok: true;
      broadcastId?: string;
      remoteStatus: string;
      sendState: string;
      sentAt?: string;
      scheduledFor?: string;
      cleared: boolean;
    }>(`/api/admin/newsletter/issues/${encodeURIComponent(id)}/reconcile`, {
      method: 'POST',
      body: JSON.stringify({}),
    }),

  listSubmissions: (params?: { kind?: string; status?: string; source?: string }) => {
    const q = new URLSearchParams();
    if (params?.kind && params.kind !== 'all') q.set('kind', params.kind);
    if (params?.status && params.status !== 'all') q.set('status', params.status);
    if (params?.source && params.source !== 'all') q.set('source', params.source);
    const qs = q.toString();
    return adminFetch<{ items: AdminSubmission[] }>(
      `/api/admin/newsletter/submissions${qs ? `?${qs}` : ''}`,
    );
  },
  createSavedLink: (payload: {
    url?: string;
    kind?: 'link' | 'project' | 'event' | 'idea';
    title?: string;
    description?: string;
    whenLabel?: string;
    locationLabel?: string;
  }) =>
    adminFetch<AdminSubmission>('/api/admin/newsletter/submissions', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  updateSubmission: (
    id: string,
    patch: {
      status?: 'new' | 'reviewed' | 'featured' | 'archived';
      title?: string;
      description?: string;
      whenLabel?: string;
      locationLabel?: string;
    },
  ) =>
    adminFetch<AdminSubmission>(`/api/admin/newsletter/submissions/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: JSON.stringify(patch),
    }),
  promoteSubmission: (
    id: string,
    payload: {
      target: 'linkCard' | 'callout' | 'event' | 'project';
      issueId: string;
      createDraftEvent?: boolean;
    },
  ) =>
    adminFetch<{
      ok: true;
      target: string;
      issueId: string;
      issueSlug: string;
      status: string;
      promotedRef: string;
    }>(`/api/admin/newsletter/submissions/${encodeURIComponent(id)}/promote`, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  getSyncHealth: () =>
    adminFetch<AdminSyncHealthResponse>('/api/admin/newsletter/subscribers/sync-health'),
  listSubscribers: (params?: { status?: string; q?: string }) => {
    const q = new URLSearchParams();
    if (params?.status) q.set('status', params.status);
    if (params?.q?.trim()) q.set('q', params.q.trim());
    const qs = q.toString();
    return adminFetch<AdminSubscribersResponse>(
      `/api/admin/newsletter/subscribers${qs ? `?${qs}` : ''}`,
    );
  },
  retrySync: (opts?: { force?: boolean; id?: string }) =>
    adminFetch<{
      processed: number;
      succeeded: number;
      rescheduled: number;
      failed: number;
      alerted: number;
      waitingOnBackoff: number;
    }>('/api/admin/newsletter/subscribers/retry-sync', {
      method: 'POST',
      body: JSON.stringify(opts || {}),
    }),

  getSettings: () => adminFetch<AdminSettings>('/api/admin/newsletter/settings'),
  patchSettings: (settings: AdminSettings) =>
    adminFetch<AdminSettings>('/api/admin/newsletter/settings', {
      method: 'PATCH',
      body: JSON.stringify(settings),
    }),

  importOpenAjang: (url: string, signal?: AbortSignal) =>
    adminFetch<OpenAjangResolveResult>(
      '/api/admin/newsletter/import-openajang',
      {
        method: 'POST',
        body: JSON.stringify({ url }),
        signal,
      },
    ),
};
