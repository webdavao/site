import type { ReactNode } from 'react';
import {
  Body,
  Container,
  Head,
  Hr,
  Html,
  Img,
  Link,
  Preview,
  Section,
  Tailwind,
  Text,
  pixelBasedPreset,
} from 'react-email';
import { DEFAULT_ORIGIN } from '../lib/format';

export interface EmailLayoutProps {
  origin?: string;
  preview: string;
  title?: string;
  senderLocation?: string;
  unsubscribeUrl?: string;
  mastheadImageUrl?: string;
  children: ReactNode;
}

const fontSans =
  "-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif";

export function EmailLayout({
  origin = DEFAULT_ORIGIN,
  preview,
  title = 'webDavao',
  senderLocation,
  unsubscribeUrl,
  mastheadImageUrl,
  children,
}: EmailLayoutProps) {
  return (
    <Html lang="en">
      <Tailwind config={{ presets: [pixelBasedPreset] }}>
        <Head>
          <meta name="color-scheme" content="light only" />
          <meta name="supported-color-schemes" content="light only" />
          <title>{title}</title>
        </Head>
        <Preview>{preview}</Preview>
        <Body
          className="m-0 p-0 bg-[#F0FFEF] text-[#16321D]"
          style={{ fontFamily: fontSans, WebkitTextSizeAdjust: '100%' }}
        >
          <Section className="bg-[#F0FFEF] px-[16px] py-[36px]">
            <Container className="mx-auto max-w-[580px]">
              <Section className="px-[4px] pb-[16px]">
                {mastheadImageUrl ? (
                  <Link href={origin} className="text-[#16321D] no-underline">
                    <Img
                      src={mastheadImageUrl}
                      alt="webDavao"
                      width="572"
                      className="block h-auto w-full max-w-[572px] border-0 text-[#16321D] text-[20px] font-bold"
                    />
                  </Link>
                ) : (
                  <Text className="m-0 text-[18px] font-bold tracking-[-0.02em] text-[#16321D]">
                    <Link href={origin} className="text-[#16321D] no-underline">
                      web<span className="text-[#2E6F42]">Davao</span>
                    </Link>
                  </Text>
                )}
              </Section>

              <Section className="rounded-[12px] border border-solid border-[#D4E6D6] bg-[#FBFFF8] px-[28px] py-[28px] text-[15px] leading-[24px] text-[#16321D]">
                {children}
              </Section>

              <Section className="px-[4px] pt-[20px]">
                <Text className="m-0 text-[13px] leading-[20px] font-semibold text-[#16321D]">
                  <span className="text-[#44955B]">Connect</span>{' '}
                  <span className="text-[#F2B059]">◆</span>{' '}
                  <span>Learn</span>{' '}
                  <span className="text-[#F2B059]">◆</span>{' '}
                  <span className="text-[#b87414]">Grow</span>
                </Text>

                <Text className="m-0 mt-[6px] text-[12px] leading-[18px] text-[#4A6650]">
                  <Link href={origin} className="text-[#2E6F42] underline">
                    webDavao
                  </Link>{' '}
                  · A{' '}
                  <Link href="https://pwapilipinas.org" className="text-[#2E6F42] underline">
                    PWAPilipinas
                  </Link>{' '}
                  Community
                  {senderLocation?.trim() ? ` · ${senderLocation.trim()}` : ''}
                </Text>

                {unsubscribeUrl ? (
                  <>
                    <Hr className="my-[12px] border-[#D4E6D6]" />
                    <Text className="m-0 text-[12px] leading-[18px] text-[#4A6650]">
                      You are receiving this because you subscribed to webDavao Newsletter.{' '}
                      <Link href={unsubscribeUrl} className="text-[#2E6F42] underline">
                        Unsubscribe
                      </Link>
                      .
                    </Text>
                  </>
                ) : null}
              </Section>
            </Container>
          </Section>
        </Body>
      </Tailwind>
    </Html>
  );
}
