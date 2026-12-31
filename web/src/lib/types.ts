import type { IssueDocument } from './blocks';

export interface SiteInfo {
  origin: string;
  contactEmail: string;
  facebookUrl: string;
  stateOfWebUrl: string;
  pwaPilipinasUrl: string;
  cadenceAdjective: string;
  scheduleSentence: string;
  senderLocation: string;
  noticeVersion: string;
}

export interface EventSummary {
  slug: string;
  openajangId: string;
  title: string;
  summary: string;
  status: string;
  statusNote: string;
  startsAt: string;
  endsAt: string;
  timeZone: string;
  previousStartsAt: string;
  locationType: string;
  venueName: string;
  venueAddress: string;
  venueLocality: string;
  venueRegion: string;
  venueCountry: string;
  venueStatus: string;
  onlinePlatform: string;
  registrationUrl: string;
  registrationLabel: string;
  organizerName: string;
  organizerUrl: string;
  coverImageUrl: string;
  tags: string[];
  isSample: boolean;
  openajangJsonUrl: string;
  icsUrl: string;
  pageUrl: string;
}

export interface EventDetail extends EventSummary {
  description: string;
  venueUrl: string;
  venueInstructions: string;
  onlineUrl: string;
  onlineInstructions: string;
  registrationInstructions: string;
  sourceUrl?: string;
  sourcePublishedAt?: string;
  updatedAt: string;
}

export interface IssueNav {
  slug: string;
  issueNumber: number;
  title: string;
}

export interface IssueSummary {
  slug: string;
  issueNumber: number;
  title: string;
  summary: string;
  publishedAt: string;
  isSample: boolean;
  picksCount: number;
  eventsCount: number;
  projectsCount: number;
}

export interface IssuePick {
  id: string;
  kind: 'demo' | 'article' | 'launch' | 'link';
  title: string;
  url: string;
  note: string;
  content: string;
  sort: number;
}

export interface IssueEvent {
  id: string;
  title: string;
  url: string;
  whenLabel: string;
  locationLabel: string;
  scope: 'davao' | 'ph' | 'online';
  organizer: string;
  note: string;
  localEventSlug: string;
  posterUrl?: string;
  openajangUrl?: string;
  icsUrl?: string;
  localEventOpenAjangUrl?: string;
  localEventIcsUrl?: string;
  sort: number;
}

export interface FeaturedProject {
  id: string;
  name: string;
  url: string;
  repoUrl: string;
  builder: string;
  summary: string;
  screenshotUrl: string;
  isSample: boolean;
  sort: number;
}

export interface IssueDetail extends IssueSummary {
  intro: string;
  document?: IssueDocument;
  mediaUrls?: Record<string, string>;
  emailSubject?: string;
  scheduledFor?: string;
  sendState?: string;
  picks: IssuePick[];
  events: IssueEvent[];
  featuredProjects: FeaturedProject[];
}

export interface HomeResponse {
  site: SiteInfo;
  nextEvent: EventSummary | null;
  latestIssue: IssueSummary | null;
}

export interface IssuesListResponse {
  items: IssueSummary[];
}

export interface IssueDetailResponse {
  issue: IssueDetail;
  prev: IssueNav | null;
  next: IssueNav | null;
}

export interface EventsListResponse {
  items: EventSummary[];
}

export interface EventDetailResponse {
  event: EventDetail;
}

export interface SubscribePayload {
  email: string;
  website?: string;
  source?: string;
  consentSource?: string;
}

export interface SubscribeResponse {
  ok: true;
  message: string;
}

export interface ConfirmLatestIssue {
  issueNumber?: number;
  slug: string;
  title: string;
  url: string;
}

export interface ConfirmSubscriptionResponse {
  ok: true;
  status: string;
  latestIssue: ConfirmLatestIssue | null;
}

export type SubmissionKind = 'project' | 'event' | 'idea';

export interface SubmitPayload {
  kind: SubmissionKind;
  title: string;
  url?: string;
  locationLabel?: string;
  whenLabel?: string;
  description: string;
  submitterName?: string;
  submitterEmail?: string;
  website?: string;
}

export interface SubmitResponse {
  ok: true;
  id: string;
  message: string;
}
