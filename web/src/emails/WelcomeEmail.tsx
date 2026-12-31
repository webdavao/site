import { Heading, Link, Section, Text } from 'react-email';
import type { EmailComponent } from '@nedpals/pbssr/email';
import { DEFAULT_ORIGIN } from '../lib/format';
import { EmailLayout } from './EmailLayout';

export interface WelcomeEmailProps {
  siteName?: string;
  origin?: string;
  contactEmail?: string;
  email: string;
  latestIssue?: {
    issueNumber?: number;
    title: string;
    url: string;
  } | null;
  cadenceAdjective?: string;
  scheduleSentence?: string;
  senderLocation?: string;
  eventsUrl?: string;
  submitUrl?: string;
}

export const WelcomeEmail: EmailComponent<WelcomeEmailProps> = ({
  origin = DEFAULT_ORIGIN,
  email,
  latestIssue,
  scheduleSentence = 'We send one email a week.',
  senderLocation,
  eventsUrl,
  submitUrl,
}) => {
  const baseOrigin = origin.replace(/\/$/, '');
  const resolvedEventsUrl = eventsUrl ?? `${baseOrigin}/events`;
  const resolvedSubmitUrl = submitUrl ?? `${baseOrigin}/submit`;
  const issueHref = latestIssue?.url || '';
  const issueHeading = latestIssue
    ? latestIssue.issueNumber && latestIssue.issueNumber > 0
      ? `Issue #${String(latestIssue.issueNumber).padStart(2, '0')}: ${latestIssue.title}`
      : latestIssue.title
    : '';

  return (
    <EmailLayout
      origin={baseOrigin}
      title="Welcome to webDavao Newsletter"
      preview="You are subscribed to webDavao Newsletter."
      senderLocation={senderLocation}
    >
      <Heading as="h1" className="m-0 mb-[12px] text-[22px] leading-[28px] font-bold text-[#16321D]">
        Welcome to webDavao Newsletter
      </Heading>

      <Text className="m-0 mb-[14px] text-[15px] leading-[24px] text-[#16321D]">
        You are subscribed with <strong>{email}</strong>. {scheduleSentence} We share links to web
        demos, articles, and launches, plus Davao and Philippine tech events and local web projects.
      </Text>

      {issueHref && issueHeading ? (
        <Section className="mb-[16px] rounded-[8px] border border-solid border-[#D4E6D6] bg-[#EDF9EE] px-[16px] py-[14px]">
          <Text className="m-0 text-[13px] font-semibold text-[#2E6F42]">Latest issue</Text>
          <Text className="m-0 mt-[4px] text-[15px] leading-[22px] font-bold text-[#16321D]">
            <Link href={issueHref} className="text-[#16321D] underline">
              {issueHeading}
            </Link>
          </Text>
        </Section>
      ) : null}

      <Text className="m-0 text-[14px] leading-[22px] text-[#4A6650]">
        You can also browse{' '}
        <Link href={resolvedEventsUrl} className="text-[#2E6F42] underline">
          upcoming webDavao events
        </Link>{' '}
        or{' '}
        <Link href={resolvedSubmitUrl} className="text-[#2E6F42] underline">
          submit a local web project or event tip
        </Link>{' '}
        for a future issue.
      </Text>
    </EmailLayout>
  );
}

WelcomeEmail.subject = () => 'Welcome to webDavao Newsletter';

WelcomeEmail.PreviewProps = {
  origin: 'https://webdavao.org',
  email: 'dev@davao.example',
  latestIssue: {
    issueNumber: 1,
    title: 'Local-first SQLite in the browser, CSS anchor positioning, and December meetups',
    url: 'https://webdavao.org/newsletter/issue-01',
  },
  cadenceAdjective: 'weekly',
  scheduleSentence: 'We send one email a week.',
  senderLocation: 'Davao City, Philippines',
  eventsUrl: 'https://webdavao.org/events',
  submitUrl: 'https://webdavao.org/submit',
};
