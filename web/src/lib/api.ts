import { queryOptions } from '@tanstack/react-query';
import { notFound } from '@tanstack/react-router';
import { DEFAULT_ORIGIN } from './format';
import type {
  ConfirmSubscriptionResponse,
  EventDetailResponse,
  EventsListResponse,
  HomeResponse,
  IssueDetailResponse,
  IssuesListResponse,
  SiteInfo,
  SubmitPayload,
  SubmitResponse,
  SubscribePayload,
  SubscribeResponse,
} from './types';

export const DEFAULT_SITE_INFO: SiteInfo = {
  origin: DEFAULT_ORIGIN,
  contactEmail: 'hello@webdavao.org',
  facebookUrl: 'https://www.facebook.com/webdavao',
  stateOfWebUrl: 'https://state.webdavao.org',
  pwaPilipinasUrl: 'https://pwapilipinas.org',
  cadenceAdjective: 'weekly',
  scheduleSentence: 'We send one email a week.',
  senderLocation: 'Davao City, Philippines',
  noticeVersion: '2026-12',
};

async function fetchJson<T>(url: string): Promise<T> {
  const response = await fetch(url, {
    headers: { Accept: 'application/json' },
  });
  if (response.status === 404) {
    throw notFound();
  }
  if (!response.ok) {
    throw new Error(`Request to ${url} failed with status ${response.status}`);
  }
  return response.json() as Promise<T>;
}

export const homeQueryOptions = queryOptions({
  queryKey: ['site', 'home'],
  queryFn: () => fetchJson<HomeResponse>('/api/site/home'),
});

export const siteInfoQueryOptions = queryOptions({
  queryKey: ['site', 'info'],
  queryFn: () => fetchJson<SiteInfo>('/api/site/info'),
});

export const issuesQueryOptions = queryOptions({
  queryKey: ['site', 'issues'],
  queryFn: () => fetchJson<IssuesListResponse>('/api/site/issues'),
});

export const issueDetailQueryOptions = (slug: string) =>
  queryOptions({
    queryKey: ['site', 'issues', slug],
    queryFn: () => fetchJson<IssueDetailResponse>(`/api/site/issues/${encodeURIComponent(slug)}`),
  });

export const eventsQueryOptions = queryOptions({
  queryKey: ['site', 'events'],
  queryFn: () => fetchJson<EventsListResponse>('/api/site/events'),
});

export const eventDetailQueryOptions = (slug: string) =>
  queryOptions({
    queryKey: ['site', 'events', slug],
    queryFn: () => fetchJson<EventDetailResponse>(`/api/site/events/${encodeURIComponent(slug)}`),
  });

export async function postSubscribe(payload: SubscribePayload): Promise<SubscribeResponse> {
  const response = await fetch('/api/subscribe', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify(payload),
  });
  const data = (await response.json()) as SubscribeResponse | { error?: string };
  if (!response.ok) {
    throw new Error(
      'error' in data && data.error ? data.error : 'We couldn’t subscribe you. Please try again.',
    );
  }
  return data as SubscribeResponse;
}

export async function postConfirmSubscription(
  token: string,
): Promise<ConfirmSubscriptionResponse> {
  const response = await fetch('/api/subscribe/confirm', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify({ token }),
  });
  const data = (await response.json()) as ConfirmSubscriptionResponse | { error?: string };
  if (!response.ok) {
    throw new Error(
      'error' in data && data.error
        ? data.error
        : 'This confirmation link is invalid or has expired.',
    );
  }
  return data as ConfirmSubscriptionResponse;
}

export async function postSubmit(payload: SubmitPayload): Promise<SubmitResponse> {
  const response = await fetch('/api/submit', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify(payload),
  });
  const data = (await response.json()) as SubmitResponse | { error?: string };
  if (!response.ok) {
    throw new Error(
      'error' in data && data.error ? data.error : 'We couldn’t send your submission. Please try again.',
    );
  }
  return data as SubmitResponse;
}
