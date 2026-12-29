# webDavao site

This repository powers [webdavao.org](https://webdavao.org), the web community site and weekly newsletter platform for Davao City.

The site includes:
- The organization homepage and State of Davao Web survey link
- The weekly `webDavao Newsletter`, with web issues and email broadcasts rendered from the same PocketBase records
- An OpenAjang-compliant `/events` directory with Atom and iCalendar exports
- A `/submit` form for local web projects, tech events, and workshop or talk ideas
- A deterministic pipe pattern generator at `/tools/patterns` with SVG and 2x PNG export

The stack uses Go 1.27, PocketBase, `@nedpals/pbssr`, React 19, TanStack Router and Query, Tailwind CSS v4, React Email, and Resend.

## Repository layout

| Path | Purpose |
| --- | --- |
| `server/` | Go and PocketBase backend, SSR host, API routes, migrations, and seed/send-issue CLI commands |
| `server/internal/catalog/` | Queries and view models for events, newsletter issues, picks, and featured projects |
| `server/internal/mail/` | Email renderer adapter (`pbssr/email`) and Resend HTTP client |
| `server/internal/newsletter/` | Subscriptions, community submissions, previews, test sends, and broadcasts |
| `server/internal/openajang/` | Stdlib-only OpenAjang JSON, Atom, and iCalendar serializer |
| `server/internal/siteconfig/` | Runtime environment configuration and canonical URL helpers |
| `web/` | React 19 frontend, TanStack Router routes, pipe generator, and React Email templates |
| `assets/` | Freshcoat templates and scripts for share cards, email masthead, and site icons |

## Run locally

Install Go 1.27 or newer, Node.js 22.18 or newer, and pnpm 10.28. Run these commands from the repository root.

```sh
pnpm --dir web install --frozen-lockfile
make build

export PUBLIC_ORIGIN=http://127.0.0.1:8090
./bin/webdavao-site migrate up --dir ./server/pb_data
./bin/webdavao-site seed --dir ./server/pb_data
./bin/webdavao-site serve --http 127.0.0.1:8090 \
  --dir ./server/pb_data --publicDir ./server/pb_public
```

The `seed` command is optional and inserts sample records marked `Sample`. Use it only with a local test database.

Open `http://127.0.0.1:8090/` for the site and `http://127.0.0.1:8090/_/` for PocketBase Admin. On a fresh database, use the one-time superuser setup URL printed by PocketBase in the terminal.

For frontend development after running migrations, start the backend and Vite dev server in separate terminals:

```sh
make dev-server
make dev-web
```

Vite proxies API requests to port 8090. Run `make test` for the Go test suite and `pnpm --dir web test` for the frontend and email template tests.

Configuration comes from process environment variables. See [.env.example](.env.example) for every available setting. Leave the Resend variables unset for local development and dry runs.

## Verify production bundles and dev hydration

After building the web app, run the Goja SSR, email bundle, and browser checks from the repository root:

```sh
pnpm --dir web exec playwright install chromium
(cd server && PBSSR_REQUIRE_FIXTURES=1 WEBDAVAO_VERIFY_BROWSER=1 go test -race -count=1 ./...)
```

Those tests run against a temporary PocketBase database with fake mail delivery. The browser check starts a local HTTP server, verifies a seeded newsletter issue without JavaScript, and then checks hydration, the theme toggle, and client-side navigation.

To verify dev-mode SSR assets, fallback shell branding, and hydration against a live Vite dev setup, run:

```sh
pnpm --dir web run verify:dev
```

## Deploy with Docker, Railway, or self-hosting

The `Dockerfile` builds the frontend bundle and a static Go binary into a minimal Alpine image. On startup, `docker-entrypoint.sh` applies pending migrations and starts PocketBase on `0.0.0.0:${PORT:-8090}` with static files served from `/app/pb_public`.

When deploying on Railway or any container host:
- Mount a persistent volume at `/pb_data` (or the directory set in `PB_DATA_DIR`) so the SQLite database and uploaded event posters survive restarts.
- Point the platform health check at `/api/health`.
- Configure `PUBLIC_ORIGIN` to the exact HTTPS origin serving the site.
- If you run Railway IaC from `.railway/`, supply your own project link and keep credentials in the platform's variables panel.

### Environment variables

| Variable | Description |
| --- | --- |
| `PUBLIC_ORIGIN` | Public site origin used in canonical URLs, feeds, sitemaps, emails, and OpenAjang IDs. Defaults to `https://webdavao.org`. |
| `CONTACT_EMAIL` | Public contact inbox shown on the homepage. Defaults to `hello@webdavao.org`. |
| `FACEBOOK_URL` | Community Facebook page URL. |
| `STATE_OF_WEB_URL` | Link to the State of Davao Web survey. |
| `PWA_PILIPINAS_URL` | Link to PWAPilipinas in the shared footer. |
| `RESEND_API_KEY` | Dedicated Resend API key with permission to manage contacts, create and send broadcasts, and send transactional email. |
| `RESEND_AUDIENCE_ID` | ID of the newsletter audience or segment in Resend. |
| `RESEND_FROM` | Sender on a verified Resend domain, such as `webDavao Newsletter <newsletter@webdavao.org>`. |
| `ADMIN_NOTIFY_EMAIL` | Inbox receiving submission alerts. Defaults to `CONTACT_EMAIL`. |
| `PB_DATA_DIR` | PocketBase data directory inside the container. Defaults to `/pb_data`. |
| `PB_SUPERUSER_EMAIL` | Optional superuser email used with `PB_SUPERUSER_PASSWORD` to create or update an admin account on startup. |
| `PB_SUPERUSER_PASSWORD` | Optional superuser password paired with `PB_SUPERUSER_EMAIL`. |

## Operate the newsletter

Web issues and email broadcasts read from the same PocketBase collections, so editing a record updates both previews and the published page.

### Connect Resend

1. Add your sending domain in Resend and publish the DNS records shown in the dashboard. Wait for verification before setting `RESEND_FROM`. See [Resend domain setup](https://resend.com/docs/dashboard/domains/introduction).
2. Create or identify the audience/segment for newsletter opt-ins and copy its ID into `RESEND_AUDIENCE_ID`. The server uses Resend's audience contacts API, so confirm the connection with a test signup before sending a real issue. See [Resend's Contacts and Segments overview](https://resend.com/blog/new-contacts-experience).
3. Set `RESEND_API_KEY`, `RESEND_AUDIENCE_ID`, and `RESEND_FROM` in the host environment and redeploy.
4. Subscribe with an inbox you control. Confirm that the `subscribers` record becomes `active` in PocketBase and that the contact appears in Resend. Records left as `pending_sync` failed to sync and need manual verification before broadcasting.

### Prepare an issue

1. In PocketBase Admin, create a record in `newsletter_issues` with `status` set to `draft`. Fill in a unique `issue_number`, URL `slug`, `title`, short `summary`, and `intro`. Leave `is_sample` unchecked for real issues, and leave `sent_at` and `resend_broadcast_id` empty.
2. Add `issue_picks` records linked to the issue. Pick a `kind`, enter the title and URL, and add a short `note` explaining why readers might care. Add longer paragraphs in `content` when needed. Lower `sort` values appear first.
3. Add `issue_events` records linked to the issue. For a webDavao-hosted event, link its published `events` record. For an external event, fill in the title, URL, date and time label, location label, and scope (`davao`, `ph`, or `online`). Lower `sort` values appear first.
4. To feature a local project, create or reuse a `featured_projects` record with the URL, short summary, and builder name when known, then attach it to the issue's `featured_projects` field.

The issue summary is also the email preview text. The first linked published event with a PNG, JPEG, or GIF poster supplies the optional event poster in both the web issue and email.

The `events` collection drives the public `/events` archive and feeds. Community entries sent through `/submit` land in `submissions` for review.

### Preview, test, publish, and send

Publishing makes an issue visible on the site and in `/newsletter.atom`. Sending the email broadcast is a separate step.

1. Preview the draft with `--dry-run` to inspect the subject, HTML size, and plain-text body. Use the authenticated admin preview endpoint for rendered HTML.
2. Send a test email to an inbox you control and check formatting and links on phone and desktop. The **Read on the web** link works once the issue is published. Preview and test emails use the `/newsletter` URL as the unsubscribe placeholder; Resend injects the real unsubscribe link on broadcast.
3. Publish the issue in PocketBase by setting `published_at` to an ISO 8601 timestamp (for example `2026-12-10T09:00:00+08:00`) and switching `status` to `published`. Open `/newsletter/<slug>` and confirm the archive listing matches what you tested.
4. Verify that `sent_at` and `resend_broadcast_id` are empty and confirm the recipient count in Resend. Run the send command once, then confirm the broadcast in Resend and verify that PocketBase recorded both `resend_broadcast_id` and `sent_at`.

### `send-issue` CLI commands

Inside a running production container (for example via `railway ssh` or `docker exec`), replace `issue-01` and the test address with your target values:

```sh
# Preview without sending
/app/webdavao-site send-issue issue-01 --dry-run \
  --dir /pb_data --publicDir /app/pb_public

# Send one test email
/app/webdavao-site send-issue issue-01 --test you@example.com \
  --dir /pb_data --publicDir /app/pb_public

# Broadcast the published issue to the configured audience
/app/webdavao-site send-issue issue-01 \
  --dir /pb_data --publicDir /app/pb_public
```

For a local no-mail rehearsal after building and seeding, run from the repository root:

```sh
PUBLIC_ORIGIN=http://127.0.0.1:8090 ./bin/webdavao-site send-issue issue-01-sample --dry-run \
  --dir ./server/pb_data --publicDir ./server/pb_public
```

### Admin API reference

Each endpoint requires a PocketBase superuser token in the `Authorization` header.

| Method and path | Behavior |
| --- | --- |
| `GET /api/admin/newsletter/<slug>/preview-email` | Renders a draft or published issue as HTML. Add `?format=json` to receive subject, HTML, and plain text. |
| `POST /api/admin/newsletter/<slug>/test-email` | Sends one test email to the `to` address in the JSON body. |
| `POST /api/admin/newsletter/<slug>/send` | Broadcasts a published, unsent issue to the configured Resend audience. |

### Troubleshooting

| Symptom | What to check |
| --- | --- |
| Web issue returns 404 | Confirm the slug and check that `status` is `published` in the target database. |
| Preview fails to render | Confirm the compiled email bundle exists at `<publicDir>/server/email/entry-email.cjs`. Run `make build` if missing. |
| Test email fails | Check that `RESEND_FROM` uses a verified domain, verify `RESEND_API_KEY`, and inspect the error returned by Resend. |
| Signups stay in `pending_sync` | Check `RESEND_API_KEY`, `RESEND_AUDIENCE_ID`, and server logs for sync errors. Signups sync inline with no background retry queue. |
| Send times out, returns 409, or saves an ID without `sent_at` | Look up the broadcast in Resend by ID or name `webdavao-issue-<slug>`. The ID is persisted before the send call, so a missing `sent_at` does not prove no mail was sent. Resolve that broadcast before retrying. |

## Public feeds and calendar exports

Hosted events and published newsletter issues are served with strict MIME types and `Access-Control-Allow-Origin: *`:

- `GET /events/{slug}/event.openajang.json` (`application/vnd.openajang+json`)
- `GET /events/{slug}/event.ics` (`text/calendar`)
- `GET /events.atom` (`application/atom+xml`)
- `GET /events.ics` (`text/calendar`)
- `GET /newsletter.atom` (`application/atom+xml`)

Every HTML page advertises `/events.atom` with `<link rel="alternate" type="application/atom+xml">` in the server-rendered head so indexers such as Tapok can discover the feed from any page. Event detail pages also advertise their OpenAjang JSON document and iCalendar export when eligible. The events Atom feed includes up to 500 entries ordered by most recent update.

In PocketBase `events` records:
- `cover_image` attaches one event poster image (up to 5 MiB) for event cards, detail pages, and share tags.
- `source_url` adds a **View original event** link on the event detail page.
- `source_published_at` records the original listing's publication timestamp independently of local record timestamps.

## Share cards and icons

Freshcoat renders the Open Graph share cards and newsletter email masthead from editable JSON templates in `assets/templates/`. From the repository root (Node.js 22.18 or newer):

```sh
npm ci --prefix assets
node assets/render-share-cards.mjs
node assets/render-site-icons.mjs
```

`render-share-cards.mjs` outputs `web/public/share/homepage.png`, `newsletter.png`, `event-fallback.png`, and `web/public/brand/newsletter-header.png`. Events with an uploaded `cover_image` use their poster as the share image; events without one fall back to `event-fallback.png`. `render-site-icons.mjs` regenerates the favicon, Apple touch icon, and web manifest icons from the square webDavao mark.

## License and brand assets

Source code in this repository is licensed under the [MIT License](LICENSE).

The `webDavao` name, durian-globe mark (`web/public/brand/webdavao.svg`, `assets/webdavao-mark.svg`), and related community brand assets remain the property of webDavao and are not granted under the MIT License.
