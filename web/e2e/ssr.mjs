import assert from 'node:assert/strict';
import { chromium } from 'playwright';

const origin = new URL(process.argv[2]).origin;
const issue = '/newsletter/issue-01-sample';
const issueTitle = 'Local-first demos at the Davao Web Meetup (Sample)';
const browser = await chromium.launch();

async function newContext(options = {}) {
  const context = await browser.newContext({ colorScheme: 'light', ...options });
  await context.route('**/*', (route) => {
    if (new URL(route.request().url()).origin === origin) return route.continue();
    return route.abort();
  });
  return context;
}

try {
  const noJS = await newContext({ javaScriptEnabled: false });
  const serverPage = await noJS.newPage();
  assert.equal((await serverPage.goto(origin + issue))?.status(), 200);
  await serverPage.getByRole('heading', { name: issueTitle, exact: true }).waitFor();
  assert.match(await serverPage.title(), /webDavao Newsletter/);
  await noJS.close();

  const context = await newContext();
  const page = await context.newPage();
  const browserErrors = [];
  let documentRequests = 0;
  let issueRequests = 0;
  page.on('pageerror', (error) => browserErrors.push(error.message));
  page.on('console', (message) => {
    if (message.type() === 'error' && /hydrat|Minified React error/i.test(message.text())) {
      browserErrors.push(message.text());
    }
  });
  page.on('request', (request) => {
    if (new URL(request.url()).pathname === '/api/site/issues/issue-01-sample') issueRequests++;
    if (request.isNavigationRequest() && request.frame() === page.mainFrame()) {
      documentRequests++;
    }
  });

  assert.equal((await page.goto(origin + issue))?.status(), 200);
  await page.getByRole('heading', { name: issueTitle, exact: true }).waitFor();

  // The server-rendered control should become interactive after hydration.
  await page.getByRole('button', { name: 'Switch to dark mode' }).click();
  await page.getByRole('button', { name: 'Switch to light mode' }).waitFor();
  assert.equal(await page.evaluate(() => document.documentElement.classList.contains('dark')), true);

  assert.equal(issueRequests, 0, 'hydration should use the server-loaded newsletter data');

  await page.getByRole('link', { name: 'All issues' }).click();
  await page.waitForURL((url) => url.pathname.replace(/\/$/, '') === '/newsletter');
  await page.locator(`a[href="${issue}"]`).filter({ hasText: issueTitle }).waitFor();
  assert.equal(documentRequests, 1, 'newsletter navigation should stay in the hydrated document');
  assert.deepEqual(browserErrors, []);
  await context.close();
  console.log('PASS: webDavao Goja SSR without JavaScript, hydration, theme toggle, and client navigation');
} finally {
  await browser.close();
}
