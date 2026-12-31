import { Heading, Hr, Img, Link, Section, Text } from 'react-email';
import type { EmailComponent } from '@nedpals/pbssr/email';
import {
  DEFAULT_ORIGIN,
  pickKindLabel,
  scopeLabel,
  splitParagraphs,
} from '../lib/format';
import { EmailLayout } from './EmailLayout';

export interface NewsletterIssueEmailPick {
  id?: string;
  kind: string;
  title: string;
  url: string;
  note?: string;
  content?: string;
}

export interface NewsletterIssueEmailEvent {
  id?: string;
  title: string;
  url: string;
  whenLabel: string;
  locationLabel: string;
  scope: string;
  organizer?: string;
  note?: string;
  localEventSlug?: string;
  posterUrl?: string;
}

export interface NewsletterIssueEmailProject {
  id?: string;
  name: string;
  url: string;
  repoUrl?: string;
  builder?: string;
  summary: string;
}

export interface NewsletterIssueEmailProps {
  siteName?: string;
  origin?: string;
  contactEmail?: string;
  senderLocation?: string;
  issueNumber: number;
  slug?: string;
  title: string;
  summary?: string;
  publishedDateLabel?: string;
  publishedAt?: string;
  webUrl: string;
  intro: string;
  picks?: NewsletterIssueEmailPick[];
  events?: NewsletterIssueEmailEvent[];
  featuredProjects?: NewsletterIssueEmailProject[];
  unsubscribeUrl: string;
  isSample?: boolean;
}

export const NewsletterIssueEmail: EmailComponent<NewsletterIssueEmailProps> = ({
  origin = DEFAULT_ORIGIN,
  senderLocation,
  issueNumber,
  title,
  summary,
  publishedDateLabel,
  publishedAt,
  webUrl,
  intro,
  picks = [],
  events = [],
  featuredProjects = [],
  unsubscribeUrl,
  isSample,
}) => {
  const baseOrigin = origin.replace(/\/$/, '');
  const issueLabel = `Issue #${String(issueNumber).padStart(2, '0')}`;
  const dateLabel = publishedDateLabel || publishedAt || '';

  return (
    <EmailLayout
      origin={baseOrigin}
      title={`${issueLabel}: ${title}`}
      preview={summary?.trim() || splitParagraphs(intro)[0] || issueLabel}
      senderLocation={senderLocation}
      unsubscribeUrl={unsubscribeUrl}
      mastheadImageUrl={`${baseOrigin}/brand/newsletter-header.png`}
    >
      <Section>
        <Heading
          as="h1"
          className="m-0 mb-[8px] text-[24px] leading-[30px] font-bold text-[#16321D]"
        >
          {title}
        </Heading>

        <Text className="m-0 text-[13px] font-semibold text-[#2E6F42]">
          {issueLabel}
          {dateLabel ? ` · ${dateLabel}` : ''}
          {isSample ? ' · Sample' : ''}
        </Text>
        <Text className="m-0 mb-[14px] mt-[4px] text-[13px] font-semibold text-[#2E6F42]">
          <Link href={webUrl} className="text-[#2E6F42] underline">
            Read on the web
          </Link>
        </Text>

        {splitParagraphs(intro).map((para, i) => (
          <Text key={i} className="m-0 mb-[12px] text-[15px] leading-[24px] text-[#4A6650]">
            {para}
          </Text>
        ))}
      </Section>

      {picks.length > 0 ? (
        <Section className="mt-[20px]">
          <Hr className="my-[16px] border-[#D4E6D6]" />
          <Heading as="h2" className="m-0 mb-[12px] text-[18px] leading-[24px] font-bold text-[#16321D]">
            From the web
          </Heading>

          {picks.map((pick, idx) => (
            <Section key={pick.id || `${pick.url}-${idx}`} className="mb-[16px]">
              <Text className="m-0 text-[15px] leading-[22px] font-semibold text-[#16321D]">
                <span className="rounded-[4px] border border-solid border-[#D4E6D6] bg-[#EDF9EE] px-[6px] py-[2px] text-[11px] font-semibold text-[#2E6F42]">
                  {pickKindLabel(pick.kind)}
                </span>{' '}
                <Link href={pick.url} className="text-[#16321D] underline">
                  {pick.title}
                </Link>
              </Text>
              {pick.note ? (
                <Text className="m-0 mt-[4px] text-[14px] leading-[21px] text-[#16321D]">
                  {pick.note}
                </Text>
              ) : null}
              {pick.content
                ? splitParagraphs(pick.content).map((para, i) => (
                    <Text
                      key={i}
                      className="m-0 mt-[4px] text-[14px] leading-[21px] text-[#4A6650]"
                    >
                      {para}
                    </Text>
                  ))
                : null}
            </Section>
          ))}
        </Section>
      ) : null}

      {events.length > 0 ? (
        <Section className="mt-[20px]">
          <Hr className="my-[16px] border-[#D4E6D6]" />
          <Heading as="h2" className="m-0 mb-[12px] text-[18px] leading-[24px] font-bold text-[#16321D]">
            Tech events
          </Heading>

          {events.map((ev, idx) => {
            const eventHref = ev.localEventSlug
              ? `${baseOrigin}/events/${encodeURIComponent(ev.localEventSlug)}/`
              : ev.url;
            return (
              <Section
                key={ev.id || `${ev.title}-${idx}`}
                className="mb-[12px] rounded-[8px] border border-solid border-[#D4E6D6] bg-[#FFFFFF] px-[14px] py-[12px]"
              >
                <Text className="m-0 text-[15px] leading-[22px] font-bold text-[#16321D]">
                  {eventHref ? (
                    <Link href={eventHref} className="text-[#16321D] underline">
                      {ev.title}
                    </Link>
                  ) : (
                    ev.title
                  )}{' '}
                  <span className="rounded-[999px] border border-solid border-[#D4E6D6] bg-[#EDF9EE] px-[7px] py-[1px] text-[11px] font-semibold text-[#2E6F42]">
                    {scopeLabel(ev.scope)}
                  </span>
                </Text>
                <Text className="m-0 mt-[4px] text-[13px] leading-[19px] text-[#4A6650]">
                  {[ev.whenLabel, ev.locationLabel, ev.organizer ? `by ${ev.organizer}` : '']
                    .filter(Boolean)
                    .join(' · ')}
                </Text>
                {ev.note ? (
                  <Text className="m-0 mt-[4px] text-[14px] leading-[20px] text-[#4A6650]">
                    {ev.note}
                  </Text>
                ) : null}
                {ev.posterUrl ? (
                  <Img
                    src={ev.posterUrl}
                    alt={`Poster for ${ev.title}`}
                    width="240"
                    className="mt-[12px] block w-full max-w-[240px] h-auto rounded-[6px]"
                  />
                ) : null}
              </Section>
            );
          })}
        </Section>
      ) : null}

      {featuredProjects.length > 0 ? (
        <Section className="mt-[20px]">
          <Hr className="my-[16px] border-[#D4E6D6]" />
          <Heading as="h2" className="m-0 mb-[12px] text-[18px] leading-[24px] font-bold text-[#16321D]">
            Built in Davao
          </Heading>

          {featuredProjects.map((project, idx) => (
            <Section
              key={project.id || `${project.name}-${idx}`}
              className="mb-[12px] rounded-[8px] border border-solid border-[#D4E6D6] bg-[#FFFFFF] px-[14px] py-[12px]"
            >
              <Text className="m-0 text-[15px] leading-[22px] font-bold text-[#16321D]">
                <Link href={project.url} className="text-[#16321D] underline">
                  {project.name}
                </Link>
              </Text>
              {project.builder ? (
                <Text className="m-0 mt-[2px] text-[13px] leading-[19px] text-[#4A6650]">
                  Built by {project.builder}
                </Text>
              ) : null}
              {project.summary ? (
                <Text className="m-0 mt-[6px] text-[14px] leading-[21px] text-[#16321D]">
                  {project.summary}
                </Text>
              ) : null}
              <Text className="m-0 mt-[6px] text-[13px] leading-[19px]">
                <Link href={project.url} className="text-[#2E6F42] underline">
                  Visit project
                </Link>
                {project.repoUrl ? (
                  <>
                    {' · '}
                    <Link href={project.repoUrl} className="text-[#2E6F42] underline">
                      Source code
                    </Link>
                  </>
                ) : null}
              </Text>
            </Section>
          ))}
        </Section>
      ) : null}
    </EmailLayout>
  );
}

NewsletterIssueEmail.subject = (props: NewsletterIssueEmailProps) =>
  `webDavao Newsletter #${String(props.issueNumber).padStart(2, '0')}: ${props.title}`;

NewsletterIssueEmail.PreviewProps = {
  origin: 'https://webdavao.org',
  issueNumber: 1,
  title: 'Local-first SQLite in the browser, CSS anchor positioning, and December meetups',
  publishedDateLabel: 'Dec 9, 2026',
  webUrl: 'https://webdavao.org/newsletter/issue-01',
  intro:
    "Here are this week's web engineering links, upcoming meetups in Davao, and a local project worth a look.",
  picks: [
    {
      id: 'pick-1',
      kind: 'demo',
      title: 'SQLite WASM with OPFS persistence',
      url: 'https://sqlite.org/wasm',
      note: 'A practical look at running real SQL queries offline inside a browser worker.',
      content: '',
    },
  ],
  events: [
    {
      id: 'ev-1',
      title: 'webDavao Build Night: Lightning Demos',
      url: 'https://webdavao.org/events/build-night-dec-2026/',
      whenLabel: 'Dec 19, 6:00 PM PHT',
      locationLabel: 'Matina Town Square, Davao City',
      scope: 'davao',
      organizer: 'webDavao',
      note: 'Five-minute live demos of local web projects.',
      localEventSlug: 'build-night-dec-2026',
    },
  ],
  featuredProjects: [
    {
      id: 'proj-1',
      name: 'State of Davao Web',
      url: 'https://state.webdavao.org',
      repoUrl: '',
      builder: 'webDavao',
      summary: 'Annual survey of developers, designers, and web builders in Davao.',
    },
  ],
  unsubscribeUrl: '{{{RESEND_UNSUBSCRIBE_URL}}}',
  isSample: true,
};
