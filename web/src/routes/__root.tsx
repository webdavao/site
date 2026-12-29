import { type ReactNode } from 'react';
import {
  HeadContent,
  Link,
  Outlet,
  Scripts,
  createRootRouteWithContext,
  useRouter,
} from '@tanstack/react-router';
import type { QueryClient } from '@tanstack/react-query';
import { DocumentBodyAssets, DocumentHeadAssets, type TemplateAssets } from '@nedpals/pbssr/react';
import { SecondaryHeader } from '@/components/SiteHeader';
import { SiteFooter } from '@/components/SiteFooter';
import { siteInfoQueryOptions } from '@/lib/api';

export interface RouterRuntime {
  assets: TemplateAssets;
}

export interface RouterContext {
  queryClient: QueryClient;
  runtime: RouterRuntime;
}

const THEME_INIT_SCRIPT = `try{var t=localStorage.getItem('webdavao-theme');if(t==='dark'||(!t&&window.matchMedia('(prefers-color-scheme: dark)').matches)){document.documentElement.classList.add('dark');}}catch(e){}`;

export function SiteDocument({
  assets,
  children,
}: {
  assets: TemplateAssets;
  children?: ReactNode;
}) {
  return (
    <html lang="en" suppressHydrationWarning>
      <head>
        <meta charSet="UTF-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <link rel="icon" href="/favicon.ico" sizes="16x16 32x32 48x48" />
        <link rel="icon" type="image/svg+xml" href="/favicon.svg" sizes="any" />
        <link rel="apple-touch-icon" href="/icons/apple-touch-icon.png" />
        <link rel="manifest" href="/site-manifest.json" />
        <link
          rel="alternate"
          type="application/atom+xml"
          href="/events.atom"
          title="webDavao Events Atom Feed"
        />
        <script dangerouslySetInnerHTML={{ __html: THEME_INIT_SCRIPT }} />
        <DocumentHeadAssets assets={assets} />
        <HeadContent />
      </head>
      <body>
        <div id="root">{children}</div>
        <DocumentBodyAssets assets={assets} />
      </body>
    </html>
  );
}

function RootShell({ children }: { children: ReactNode }) {
  const { runtime } = useRouter().options.context;
  return (
    <SiteDocument assets={runtime.assets}>
      {children}
      <Scripts />
    </SiteDocument>
  );
}

function NotFoundPage() {
  return (
    <>
      <SecondaryHeader />
      <main className="max-w-[44rem] mx-auto px-5 sm:px-6 py-16 grid gap-4">
        <h1 className="text-[1.75rem] font-bold">Page not found</h1>
        <p className="text-[var(--ink-muted)]">
          We couldn’t find that page. The link may be out of date.
        </p>
        <div>
          <Link to="/" className="font-semibold">
            Back to webDavao home
          </Link>
        </div>
      </main>
      <SiteFooter />
    </>
  );
}

export const Route = createRootRouteWithContext<RouterContext>()({
  beforeLoad: async ({ context }) => ({
    site: await context.queryClient.ensureQueryData(siteInfoQueryOptions),
  }),
  head: () => ({
    meta: [
      { title: 'webDavao · Davao web community' },
      {
        name: 'description',
        content:
          'Community for developers, designers, QAs, students, and web enthusiasts in Davao City and the wider region.',
      },
      { property: 'og:site_name', content: 'webDavao' },
      { property: 'og:type', content: 'website' },
    ],
  }),
  shellComponent: RootShell,
  component: () => <Outlet />,
  notFoundComponent: NotFoundPage,
});
