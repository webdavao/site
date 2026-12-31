import { Button, Heading, Link, Section, Text } from 'react-email';
import type { EmailComponent } from '@nedpals/pbssr/email';
import { DEFAULT_ORIGIN } from '../lib/format';
import { EmailLayout } from './EmailLayout';

export interface ConfirmSubscriptionEmailProps {
  siteName?: string;
  origin?: string;
  contactEmail?: string;
  email?: string;
  confirmUrl: string;
  scheduleSentence?: string;
  senderLocation?: string;
  expiresInHours?: number;
}

export const ConfirmSubscriptionEmail: EmailComponent<ConfirmSubscriptionEmailProps> = ({
  origin = DEFAULT_ORIGIN,
  email,
  confirmUrl,
  scheduleSentence = 'We send one email a week.',
  senderLocation,
  expiresInHours = 48,
}) => {
  const baseOrigin = origin.replace(/\/$/, '');

  return (
    <EmailLayout
      origin={baseOrigin}
      title="Confirm your subscription to webDavao Newsletter"
      preview="One click to confirm your webDavao Newsletter subscription. This link expires in 48 hours."
      senderLocation={senderLocation}
    >
      <Heading as="h1" className="m-0 mb-[12px] text-[22px] leading-[28px] font-bold text-[#16321D]">
        Confirm your subscription
      </Heading>

      <Text className="m-0 mb-[14px] text-[15px] leading-[24px] text-[#16321D]">
        {email ? (
          <>
            Someone requested to subscribe <strong>{email}</strong> to webDavao Newsletter.{' '}
          </>
        ) : (
          <>Someone requested to subscribe your email address to webDavao Newsletter. </>
        )}
        {scheduleSentence}
      </Text>

      <Section className="my-[20px]">
        <Button
          href={confirmUrl}
          className="inline-block rounded-[8px] border border-solid border-[#D4A23E] bg-[#F9C75C] px-[20px] py-[12px] text-[15px] leading-[20px] font-semibold text-[#16321D] no-underline"
        >
          Confirm my subscription
        </Button>
      </Section>

      <Text className="m-0 mb-[14px] text-[14px] leading-[22px] text-[#4A6650]">
        This link expires in {expiresInHours} hours. If the button does not open, copy and paste
        this link into your browser:
      </Text>

      <Text className="m-0 mb-[16px] break-all text-[13px] leading-[20px] text-[#2E6F42]">
        <Link href={confirmUrl} className="text-[#2E6F42] underline">
          {confirmUrl}
        </Link>
      </Text>

      <Text className="m-0 text-[13px] leading-[20px] text-[#4A6650]">
        If you did not request this, you can safely ignore this email. You will not be subscribed
        unless you confirm.
      </Text>
    </EmailLayout>
  );
};

ConfirmSubscriptionEmail.subject = () => 'Confirm your subscription to webDavao Newsletter';

ConfirmSubscriptionEmail.PreviewProps = {
  origin: 'https://webdavao.org',
  email: 'dev@davao.example',
  confirmUrl: 'https://webdavao.org/subscribe/confirm?token=sample-confirmation-token',
  scheduleSentence: 'We send one email a week.',
  senderLocation: 'Davao City, Philippines',
  expiresInHours: 48,
};
