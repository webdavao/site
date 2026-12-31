import { useSuspenseQuery } from '@tanstack/react-query';
import { Link, createFileRoute } from '@tanstack/react-router';
import { Rss } from 'lucide-react';
import { SecondaryHeader } from '@/components/SiteHeader';
import { SiteFooter } from '@/components/SiteFooter';
import { SubscribeWell } from '@/components/SubscribeWell';
import { issuesQueryOptions, siteInfoQueryOptions } from '@/lib/api';
import { formatIssueDate } from '@/lib/dates';
import { pageHead } from '@/lib/seo';

export const Route = createFileRoute('/newsletter/')({
  loader: ({ context }) => context.queryClient.ensureQueryData(issuesQueryOptions),
  head: ({ match }) => {
    const { meta, links } = pageHead(
      match.context.site.origin,
      '/newsletter',
      'webDavao Newsletter · Tech links, events, and local projects',
      'Browse past issues of webDavao Newsletter for web demos, projects built in Davao, and tech events around the Philippines.',
      'newsletter',
    );
    return {
      meta,
      links: [
        ...links,
        {
          rel: 'alternate',
          type: 'application/atom+xml',
          title: 'webDavao Newsletter Atom Feed',
          href: '/newsletter.atom',
        },
      ],
    };
  },
  component: NewsletterArchivePage,
});

function NewsletterArchivePage() {
  const { data } = useSuspenseQuery(issuesQueryOptions);
  const { data: site } = useSuspenseQuery(siteInfoQueryOptions);
  const latestNonSampleIssue = data.items.find((issue) => !issue.isSample) ?? null;

  return (
    <>
      <SecondaryHeader />

      <main className="max-w-[44rem] mx-auto px-5 sm:px-6 pt-9 pb-14 grid gap-8">
        <header className="grid gap-3">
          <h1 className="text-[clamp(1.65rem,3.5vw,2.15rem)] leading-[1.2] font-bold">
            webDavao Newsletter
          </h1>
          <p className="text-[var(--ink-muted)] max-w-[60ch]">
            Each issue includes links to web demos, articles, and new releases. We also share
            projects built in Davao and tech events across the Philippines.
          </p>
          <div>
            <a
              href="/newsletter.atom"
              className="inline-flex items-center gap-1.5 text-[0.875rem] font-medium"
            >
              <Rss size={14} strokeWidth={1.75} aria-hidden="true" />
              Follow in a feed reader
            </a>
          </div>
        </header>

        <SubscribeWell
          buttonLabel="Subscribe"
          scheduleSentence={site.scheduleSentence}
          source="web:newsletter"
          latestIssue={latestNonSampleIssue}
        />

        <section aria-labelledby="issues-heading" className="grid gap-4">
          <h2 id="issues-heading" className="text-[1.2rem] font-bold">
            Past issues
          </h2>

          {data.items.length === 0 ? (
            <p className="text-[var(--ink-muted)]">
              No issues yet.
            </p>
          ) : (
            <ul className="list-none p-0 m-0 divide-y divide-[var(--border)] border-t border-b border-[var(--border)]">
              {data.items.map((issue) => (
                <li key={issue.slug} className="py-4 grid gap-1.5">
                  <div className="flex flex-wrap items-baseline justify-between gap-2">
                    <Link
                      to="/newsletter/$slug"
                      params={{ slug: issue.slug }}
                      className="text-[1.08rem] font-bold text-[var(--ink)] hover:text-[var(--accent-strong)]"
                      style={{ fontFamily: "'Alan Sans Variable', 'Alan Sans', sans-serif" }}
                    >
                      Issue #{String(issue.issueNumber).padStart(2, '0')}: {issue.title}
                    </Link>
                    <div className="flex items-center gap-2 text-[0.84rem] text-[var(--ink-muted)] tabular-nums">
                      <span>{formatIssueDate(issue.publishedAt)}</span>
                      {issue.isSample ? (
                        <span className="inline-flex items-center px-2 py-0.5 rounded-full text-[0.72rem] font-semibold bg-[var(--secondary)] text-[var(--ink-muted)] border border-[var(--border)]">
                          Sample
                        </span>
                      ) : null}
                    </div>
                  </div>

                  {issue.summary ? (
                    <p className="text-[0.93rem] text-[var(--ink-muted)] m-0">{issue.summary}</p>
                  ) : null}

                  <p className="text-[0.82rem] text-[var(--ink-muted)] m-0">
                    {issue.picksCount} {issue.picksCount === 1 ? 'pick' : 'picks'} ·{' '}
                    {issue.eventsCount} {issue.eventsCount === 1 ? 'event' : 'events'}
                    {issue.projectsCount > 0
                      ? ` · ${issue.projectsCount} ${issue.projectsCount === 1 ? 'project' : 'projects'}`
                      : ''}
                  </p>
                </li>
              ))}
            </ul>
          )}
        </section>
      </main>

      <SiteFooter site={site} />
    </>
  );
}
