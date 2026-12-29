import { Heading, Link, Section, Text } from 'react-email';
import type { EmailComponent } from '@nedpals/pbssr/email';
import type { SubmissionKind } from '../lib/types';
import { DEFAULT_ORIGIN } from '../lib/format';
import { EmailLayout } from './EmailLayout';

export interface SubmissionAlertEmailProps {
  origin?: string;
  kind: SubmissionKind;
  title: string;
  url?: string;
  locationLabel?: string;
  whenLabel?: string;
  description: string;
  submitterName?: string;
  submitterEmail?: string;
  adminUrl: string;
}

const submissionLabels: Record<SubmissionKind, string> = {
  project: 'Local web project',
  event: 'Tech event',
  idea: 'Workshop or talk idea',
};

export const SubmissionAlertEmail: EmailComponent<SubmissionAlertEmailProps> = ({
  origin = DEFAULT_ORIGIN,
  kind,
  title,
  url,
  locationLabel,
  whenLabel,
  description,
  submitterName,
  submitterEmail,
  adminUrl,
}) => {
  const kindLabel = submissionLabels[kind];

  return (
    <EmailLayout
      origin={origin}
      title={`New ${kind} submission: ${title}`}
      preview={`New ${kind} submission on webDavao: ${title}`}
    >
      <Heading as="h1" className="m-0 mb-[6px] text-[21px] leading-[27px] font-bold text-[#16321D]">
        {title}
      </Heading>
      <Text className="m-0 mb-[14px] text-[13px] font-semibold text-[#2E6F42]">
        {kindLabel}
      </Text>

      <Section className="mb-[16px] rounded-[8px] border border-solid border-[#D4E6D6] bg-[#FFFFFF] px-[16px] py-[14px]">
        {url ? (
          <Text className="m-0 mb-[6px] text-[14px] leading-[21px]">
            <strong>URL:</strong>{' '}
            <Link href={url} className="text-[#2E6F42] underline">
              {url}
            </Link>
          </Text>
        ) : null}
        {whenLabel ? (
          <Text className="m-0 mb-[6px] text-[14px] leading-[21px]">
            <strong>When:</strong> {whenLabel}
          </Text>
        ) : null}
        {locationLabel ? (
          <Text className="m-0 mb-[6px] text-[14px] leading-[21px]">
            <strong>Location:</strong> {locationLabel}
          </Text>
        ) : null}
        <Text className="m-0 text-[14px] leading-[21px] text-[#16321D]">
          <strong>Description:</strong> {description}
        </Text>
      </Section>

      {(submitterName || submitterEmail) ? (
        <Text className="m-0 mb-[16px] text-[13px] leading-[20px] text-[#4A6650]">
          Submitted by {[submitterName, submitterEmail].filter(Boolean).join(' · ')}
        </Text>
      ) : null}

      <Text className="m-0 text-[14px] leading-[21px]">
        <Link href={adminUrl} className="font-semibold text-[#2E6F42] underline">
          Review in PocketBase Admin
        </Link>
      </Text>
    </EmailLayout>
  );
}

SubmissionAlertEmail.subject = (props: SubmissionAlertEmailProps) =>
  `[webDavao] New ${props.kind} submission: ${props.title}`;

SubmissionAlertEmail.PreviewProps = {
  origin: 'https://webdavao.org',
  kind: 'event',
  title: 'Davao Frontend Meetup #4',
  url: 'https://events.example.org/davao-frontend-4',
  locationLabel: 'Matina, Davao City',
  whenLabel: 'Jan 16, 2027 · 6:00 PM PHT',
  description: 'Monthly meetup for frontend engineers and UI designers in Davao.',
  submitterName: 'Alex Reyes',
  submitterEmail: 'alex@example.com',
  adminUrl: 'https://webdavao.org/_/',
};
