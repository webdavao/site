import { useSuspenseQuery } from '@tanstack/react-query';
import { Link, createFileRoute } from '@tanstack/react-router';
import { ArrowLeft, Calendar, ExternalLink, MapPin } from 'lucide-react';
import { IssueBlocks } from '@/components/IssueBlocks';
import { SecondaryHeader } from '@/components/SiteHeader';
import { SiteFooter } from '@/components/SiteFooter';
import { SubscribeWell } from '@/components/SubscribeWell';
import { issueDetailQueryOptions, siteInfoQueryOptions } from '@/lib/api';
import { isSafeHref, isSafeHttpUrl, normalizeIssueDocument } from '@/lib/blocks';
import { formatIssueDate } from '@/lib/dates';
import { scopeLabel } from '@/lib/format';
import { pageHead } from '@/lib/seo';

export const Route = createFileRoute('/newsletter/$slug')({
  loader: ({ context, params }) =>
    context.queryClient.ensureQueryData(issueDetailQueryOptions(params.slug)),
  head: ({ loaderData, match }) => {
    const issue = loaderData?.issue;
    if (!issue) {
      return {};
    }
    const { meta, links } = pageHead(
      match.context.site.origin,
      `/newsletter/${encodeURIComponent(issue.slug)}`,
      `${issue.title} · webDavao Newsletter`,
      issue.summary || 'Tech links, Davao events, and local web projects from webDavao.',
      'newsletter',
    );
    return {
      meta: [
        ...meta,
        { property: 'og:type', content: 'article' },
        ...(issue.isSample ? [{ name: 'robots', content: 'noindex' }] : []),
      ],
      links,
    };
  },
  component: NewsletterIssuePage,
});

function NewsletterIssuePage() {
  const { slug } = Route.useParams();
  const { data } = useSuspenseQuery(issueDetailQueryOptions(slug));
  const { data: site } = useSuspenseQuery(siteInfoQueryOptions);
  const { issue, prev, next } = data;
  const doc = normalizeIssueDocument(issue.document, issue.intro, issue.picks);

  return (
    <>
      <SecondaryHeader />

      <main className="max-w-[44rem] mx-auto px-5 sm:px-6 pt-8 pb-14 grid gap-9">
        <div>
          <Link
            to="/newsletter"
            className="inline-flex items-center gap-1.5 text-[0.875rem] font-medium"
          >
            <ArrowLeft size={14} strokeWidth={1.75} aria-hidden="true" />
            All issues
          </Link>
        </div>

        <article className="grid gap-9">
          <header className="grid gap-3 pb-6 border-b border-[var(--border)]">
            <h1 className="text-[clamp(1.65rem,3.5vw,2.15rem)] leading-[1.2] font-bold">
              {issue.title}
            </h1>

            <div className="flex flex-wrap items-center gap-2 text-[0.875rem] text-[var(--ink-muted)] tabular-nums">
              <span className="font-semibold text-[var(--accent-strong)]">
                Issue #{String(issue.issueNumber).padStart(2, '0')}
              </span>
              <span aria-hidden="true">·</span>
              <span>{formatIssueDate(issue.publishedAt)}</span>
              {issue.isSample ? (
                <span className="inline-flex items-center px-2 py-0.5 rounded-full text-[0.75rem] font-semibold bg-[var(--secondary)] text-[var(--ink-muted)] border border-[var(--border)]">
                  Sample
                </span>
              ) : null}
            </div>
          </header>

          {doc.blocks.length > 0 ? (
            <section className="grid gap-4">
              <IssueBlocks document={doc} mediaUrls={issue.mediaUrls} />
            </section>
          ) : null}

          {issue.events.length > 0 ? (
            <section
              aria-labelledby="issue-events-heading"
              className="grid gap-4 pt-6 border-t border-[var(--border)]"
            >
              <h2 id="issue-events-heading" className="text-[1.25rem] font-bold">
                Tech events
              </h2>

              <ul className="list-none p-0 m-0 grid gap-4">
                {issue.events.map((ev) => (
                  <li
                    key={ev.id}
                    className="bg-[var(--surface)] border border-[var(--border)] rounded-[0.75rem] p-4 grid gap-1.5"
                  >
                    <div className="flex flex-wrap items-center gap-2">
                      {ev.localEventSlug ? (
                        <Link
                          to="/events/$slug"
                          params={{ slug: ev.localEventSlug }}
                          className="font-bold text-[1.02rem] text-[var(--ink)] hover:text-[var(--accent-strong)]"
                        >
                          {ev.title}
                        </Link>
                      ) : isSafeHref(ev.url) ? (
                        <a
                          href={ev.url}
                          target="_blank"
                          rel="noreferrer"
                          className="font-bold text-[1.02rem] text-[var(--ink)] hover:text-[var(--accent-strong)] inline-flex items-center gap-1"
                        >
                          {ev.title}
                          <ExternalLink size={13} strokeWidth={1.75} aria-hidden="true" />
                        </a>
                      ) : (
                        <span className="font-bold text-[1.02rem] text-[var(--ink)]">
                          {ev.title}
                        </span>
                      )}

                      <span className="inline-flex items-center px-2 py-0.5 rounded-full text-[0.72rem] font-semibold bg-[var(--secondary)] text-[var(--accent-strong)] border border-[var(--border)]">
                        {scopeLabel(ev.scope)}
                      </span>
                    </div>

                    <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-[0.84rem] text-[var(--ink-muted)]">
                      {ev.whenLabel ? (
                        <span className="inline-flex items-center gap-1">
                          <Calendar size={13} strokeWidth={1.75} aria-hidden="true" />
                          {ev.whenLabel}
                        </span>
                      ) : null}
                      {ev.locationLabel ? (
                        <span className="inline-flex items-center gap-1">
                          <MapPin size={13} strokeWidth={1.75} aria-hidden="true" />
                          {ev.locationLabel}
                        </span>
                      ) : null}
                      {ev.organizer ? <span>by {ev.organizer}</span> : null}
                    </div>

                    {ev.note ? (
                      <p className="text-[0.9rem] text-[var(--ink-muted)] m-0">{ev.note}</p>
                    ) : null}
                    {(() => {
                      const icsHref = ev.localEventSlug
                        ? ev.localEventIcsUrl || ''
                        : isSafeHttpUrl(ev.icsUrl)
                          ? ev.icsUrl!
                          : '';
                      const openAjangHref = ev.localEventSlug
                        ? ev.localEventOpenAjangUrl || ''
                        : isSafeHttpUrl(ev.openajangUrl)
                          ? ev.openajangUrl!
                          : '';
                      if (!icsHref && !openAjangHref) return null;
                      return (
                        <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-[0.82rem] pt-0.5">
                          {icsHref ? (
                            <a
                              href={icsHref}
                              target={ev.localEventSlug ? undefined : '_blank'}
                              rel={ev.localEventSlug ? undefined : 'noreferrer'}
                              className="text-[var(--accent-strong)] underline hover:text-[var(--ink)]"
                            >
                              Add to calendar
                            </a>
                          ) : null}
                          {openAjangHref ? (
                            <a
                              href={openAjangHref}
                              target="_blank"
                              rel="noreferrer"
                              className="text-[var(--accent-strong)] underline hover:text-[var(--ink)]"
                            >
                              OpenAjang JSON
                            </a>
                          ) : null}
                        </div>
                      );
                    })()}
                    {ev.posterUrl ? (
                      <img
                        src={ev.posterUrl}
                        alt={`Poster for ${ev.title}`}
                        loading="lazy"
                        className="mt-2 h-auto w-full max-w-60 rounded-md"
                      />
                    ) : null}
                  </li>
                ))}
              </ul>
            </section>
          ) : null}

          {issue.featuredProjects.length > 0 ? (
            <section
              aria-labelledby="projects-heading"
              className="grid gap-4 pt-6 border-t border-[var(--border)]"
            >
              <h2 id="projects-heading" className="text-[1.25rem] font-bold">
                Built in Davao
              </h2>

              <div className="grid gap-4">
                {issue.featuredProjects.map((project) => (
                  <div
                    key={project.id}
                    className="bg-[var(--surface)] border border-[var(--border)] rounded-[0.75rem] p-4 grid gap-2"
                  >
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      {isSafeHref(project.url) ? (
                        <a
                          href={project.url}
                          target="_blank"
                          rel="noreferrer"
                          className="font-bold text-[1.04rem] text-[var(--ink)] hover:text-[var(--accent-strong)] inline-flex items-center gap-1"
                        >
                          {project.name}
                          <ExternalLink size={14} strokeWidth={1.75} aria-hidden="true" />
                        </a>
                      ) : (
                        <span className="font-bold text-[1.04rem] text-[var(--ink)]">
                          {project.name}
                        </span>
                      )}
                      {project.isSample ? (
                        <span className="inline-flex items-center px-2 py-0.5 rounded-full text-[0.72rem] font-semibold bg-[var(--secondary)] text-[var(--ink-muted)] border border-[var(--border)]">
                          Sample
                        </span>
                      ) : null}
                    </div>

                    {project.builder ? (
                      <p className="text-[0.84rem] text-[var(--ink-muted)] m-0">
                        Built by {project.builder}
                      </p>
                    ) : null}

                    {project.summary ? (
                      <p className="text-[0.92rem] text-[var(--ink)] m-0">{project.summary}</p>
                    ) : null}

                    <div className="flex flex-wrap gap-4 text-[0.85rem]">
                      {isSafeHref(project.url) ? (
                        <a href={project.url} target="_blank" rel="noreferrer">
                          Visit project
                        </a>
                      ) : null}
                      {isSafeHref(project.repoUrl) ? (
                        <a href={project.repoUrl} target="_blank" rel="noreferrer">
                          Source code
                        </a>
                      ) : null}
                    </div>
                  </div>
                ))}
              </div>
            </section>
          ) : null}
        </article>

        {(prev || next) ? (
          <nav
            aria-label="Issue navigation"
            className="flex flex-wrap items-center justify-between gap-4 pt-6 border-t border-[var(--border)] text-[0.9rem]"
          >
            <div>
              {prev ? (
                <Link to="/newsletter/$slug" params={{ slug: prev.slug }}>
                  Previous issue · #{String(prev.issueNumber).padStart(2, '0')} {prev.title}
                </Link>
              ) : null}
            </div>
            <div>
              {next ? (
                <Link to="/newsletter/$slug" params={{ slug: next.slug }}>
                  Next issue · #{String(next.issueNumber).padStart(2, '0')} {next.title}
                </Link>
              ) : null}
            </div>
          </nav>
        ) : null}

        <section className="grid gap-3 pt-2">
          <h2 className="text-[1.1rem] font-bold">Subscribe to the newsletter</h2>
          <p className="m-0 text-[0.94rem] text-[var(--ink-muted)]">
            A {site.cadenceAdjective} roundup of web picks, Davao tech events, and projects built
            here.
          </p>
          <SubscribeWell
            buttonLabel="Get the next issue"
            scheduleSentence={site.scheduleSentence}
            source="web:issue"
            latestIssue={issue.isSample ? null : issue}
          />
        </section>
      </main>

      <SiteFooter />
    </>
  );
}
