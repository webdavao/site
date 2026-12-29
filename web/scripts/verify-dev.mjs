import assert from 'node:assert/strict';
import { execFileSync, spawn } from 'node:child_process';
import fs from 'node:fs';
import net from 'node:net';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { eventId, MEDIA_TYPE, parseEvent } from '@openajang/core';
import { discoverAtomFeeds } from '@openajang/feeds';
import { ATOM_MEDIA_TYPE, parseAtomFeed } from '@openajang/feeds/pure';
import { chromium } from 'playwright';

const webDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const serverDir = path.resolve(webDir, '../server');

function freePort() {
  return new Promise((resolve, reject) => {
    const server = net.createServer();
    server.unref();
    server.on('error', reject);
    server.listen(0, '127.0.0.1', () => {
      const address = server.address();
      if (!address || typeof address === 'string') {
        server.close(() => reject(new Error('failed to resolve ephemeral port')));
        return;
      }
      const { port } = address;
      server.close((err) => (err ? reject(err) : resolve(port)));
    });
  });
}

function capture(child, logs, label) {
  const append = (chunk) => logs.push(`[${label}] ${chunk.toString()}`);
  child.stdout?.on('data', append);
  child.stderr?.on('data', append);
}

async function waitForURL(url, child, logs) {
  const deadline = Date.now() + 120_000;
  let lastError;
  while (Date.now() < deadline) {
    if (child.exitCode !== null) {
      throw new Error(`process exited with ${child.exitCode} while waiting for ${url}\n${logs.join('')}`);
    }
    try {
      const response = await fetch(url, { headers: { Accept: '*/*' } });
      if (response.ok) return;
      lastError = new Error(`${url} returned HTTP ${response.status}`);
    } catch (err) {
      lastError = err;
    }
    await new Promise((resolve) => setTimeout(resolve, 100));
  }
  throw new Error(`timed out waiting for ${url}: ${lastError?.message ?? 'unknown error'}\n${logs.join('')}`);
}

async function stop(child) {
  if (!child || child.exitCode !== null) return;
  child.kill('SIGTERM');
  const exited = await Promise.race([
    new Promise((resolve) => child.once('exit', () => resolve(true))),
    new Promise((resolve) => setTimeout(() => resolve(false), 3_000)),
  ]);
  if (!exited && child.exitCode === null) {
    child.kill('SIGKILL');
    await new Promise((resolve) => child.once('exit', resolve));
  }
}

async function verifyOpenAjang(homeHTML, siteURL) {
  const feedURL = `${siteURL}/events.atom`;
  assert.ok(discoverAtomFeeds(homeHTML, siteURL).some(({ url }) => url === feedURL), 'home page advertises the events feed');

  const response = await fetch(feedURL);
  assert.equal(response.status, 200);
  assert.equal(response.headers.get('content-type')?.split(';')[0], ATOM_MEDIA_TYPE);
  const feed = parseAtomFeed(await response.text(), { feedUrl: feedURL, allowPrivateIps: true });
  assert.equal(feed.selfUrl, feedURL);
  assert.equal(feed.inferredRole, 'publisher');
  assert.deepEqual(feed.issues, []);
  assert.equal(feed.entries.length, 2, 'both seeded events appear in the feed');

  for (const entry of feed.entries) {
    // Vite's loopback origin uses HTTP, so the parser warns about the HTML link.
    assert.deepEqual(entry.issues.filter(({ code }) => code !== 'insecure_event_link'), []);
    assert.equal(entry.idStatus, 'origin-matched');
    assert.ok(entry.usable && entry.documentUrl);
    const documentURL = new URL(entry.documentUrl);
    assert.equal(documentURL.origin, siteURL);
    const documentResponse = await fetch(documentURL);
    assert.equal(documentResponse.status, 200);
    assert.equal(documentResponse.headers.get('content-type')?.split(';')[0], MEDIA_TYPE);
    const parsed = parseEvent(await documentResponse.text());
    assert.ok(parsed.valid, JSON.stringify(parsed.errors));
    assert.equal(eventId(parsed.event), entry.id);
    assert.equal(parsed.event.url, entry.eventUrl);

    const calendarResponse = await fetch(new URL('event.ics', documentURL));
    assert.equal(calendarResponse.status, 200);
    assert.equal(calendarResponse.headers.get('content-type')?.split(';')[0], 'text/calendar');
    assert.match(await calendarResponse.text(), /^BEGIN:VCALENDAR\r\n/);
  }

  console.log('PASS: OpenAjang SDK discovered the Atom feed and validated both event documents');
}

async function main() {
  const tempDir = fs.mkdtempSync(path.join(os.tmpdir(), 'webdavao-dev-'));
  const dataDir = path.join(tempDir, 'pb_data');
  const publicDir = path.join(tempDir, 'public');
  fs.mkdirSync(dataDir);
  fs.mkdirSync(publicDir);

  const logs = [];
  let backend;
  let vite;
  let browser;

  try {
    const backendPort = await freePort();
    const vitePort = await freePort();
    const backendURL = `http://127.0.0.1:${backendPort}`;
    const viteURL = `http://127.0.0.1:${vitePort}`;
    const env = {
      ...process.env,
      PUBLIC_ORIGIN: viteURL,
      PBSSR_DEV_API_TARGET: backendURL,
      RESEND_API_KEY: '',
    };

    const binary = path.join(tempDir, 'webdavao-server');
    execFileSync('go', ['build', '-o', binary, '.'], {
      cwd: serverDir,
      env,
      stdio: 'pipe',
    });
    execFileSync(binary, ['migrate', 'up', '--dir', dataDir], { cwd: serverDir, env, stdio: 'pipe' });
    execFileSync(binary, ['seed', '--dir', dataDir], { cwd: serverDir, env, stdio: 'pipe' });

    backend = spawn(binary, [
      'serve',
      '--http', `127.0.0.1:${backendPort}`,
      '--dir', dataDir,
      '--publicDir', publicDir,
    ], { cwd: serverDir, env, stdio: ['ignore', 'pipe', 'pipe'] });
    capture(backend, logs, 'server');

    vite = spawn(path.join(webDir, 'node_modules/.bin/vite'), [
      '--host', '127.0.0.1',
      '--port', String(vitePort),
      '--strictPort',
    ], { cwd: webDir, env, stdio: ['ignore', 'pipe', 'pipe'] });
    capture(vite, logs, 'vite');

    await waitForURL(`${backendURL}/api/health`, backend, logs);
    await waitForURL(`${viteURL}/@vite/client`, vite, logs);

    // 1. Dev SSR HTML carries Vite dev assets, server-rendered webDavao content, and branding.
    const devResponse = await fetch(`${viteURL}/`, { headers: { Accept: 'text/html' } });
    const devHTML = await devResponse.text();
    assert.equal(devResponse.status, 200, 'dev SSR / status');
    assert.match(devHTML, /\/@vite\/client/, 'dev SSR HTML missing Vite client');
    assert.match(devHTML, /\/src\/main\.tsx/, 'dev SSR HTML missing app entry');
    assert.match(devHTML, /<title>webDavao · Web community in Davao City<\/title>/);
    assert.match(devHTML, /\/brand\/webdavao\.svg/);
    assert.match(devHTML, /webdavao-theme/);
    assert.match(devHTML, /about-heading/);
    assert.match(devHTML, /A hub for/);
    assert.match(devHTML, /Get the newsletter/);
    assert.doesNotMatch(devHTML, /\/assets\/index-[A-Za-z0-9_-]+\.js/, 'dev SSR HTML referenced a production asset');
    await verifyOpenAjang(devHTML, viteURL);

    // 2. The fallback shell keeps webDavao branding and dev assets without SSR markup.
    const shellResponse = await fetch(`${viteURL}/index.html`, { headers: { Accept: 'text/html' } });
    const shellHTML = await shellResponse.text();
    assert.equal(shellResponse.status, 200, 'dev /index.html status');
    assert.match(shellHTML, /<title>webDavao<\/title>/);
    assert.match(shellHTML, /<div id="root"><\/div>/);
    assert.match(shellHTML, /\/site-manifest\.json/);
    assert.match(shellHTML, /\/favicon\.svg/);
    assert.match(shellHTML, /\/@vite\/client/);
    assert.match(shellHTML, /\/src\/main\.tsx/);
    assert.doesNotMatch(shellHTML, /A hub for/);
    assert.doesNotMatch(shellHTML, /\$_TSR/);

    // 3. Browser hydration loads dev modules, keeps webDavao branding, and navigates client-side.
    browser = await chromium.launch({ headless: true });
    const context = await browser.newContext({ serviceWorkers: 'block' });
    const origin = new URL(viteURL).origin;
    await context.route('**/*', (route) => {
      if (new URL(route.request().url()).origin === origin) return route.continue();
      return route.abort();
    });
    const page = await context.newPage();
    const hydrationErrors = [];
    const documentRequests = [];
    const loadedDevAssets = new Set();
    page.on('pageerror', (error) => hydrationErrors.push(error.message));
    page.on('console', (message) => {
      if (message.type() === 'error' && /hydrat|Minified React error/i.test(message.text())) {
        hydrationErrors.push(message.text());
      }
    });
    page.on('request', (request) => {
      if (request.isNavigationRequest() && request.frame() === page.mainFrame()) {
        documentRequests.push(request.url());
      }
    });
    page.on('response', (response) => {
      const url = new URL(response.url());
      if (response.status() === 200 && (url.pathname === '/@vite/client' || url.pathname === '/src/main.tsx')) {
        loadedDevAssets.add(url.pathname);
      }
    });

    const issuePath = '/newsletter/issue-01-sample';
    const issueTitle = 'Local-first demos at the Davao Web Meetup (Sample)';
    const navResponse = await page.goto(`${viteURL}${issuePath}`, { waitUntil: 'networkidle' });
    assert.equal(navResponse?.status(), 200);
    assert.match(await page.title(), /webDavao Newsletter/);
    assert.equal(await page.getByRole('heading', { name: issueTitle, exact: true }).isVisible(), true);
    assert.equal(await page.getByRole('img', { name: 'webDavao' }).first().isVisible(), true);

    await page.getByRole('button', { name: 'Switch to dark mode' }).click();
    await page.getByRole('button', { name: 'Switch to light mode' }).waitFor();
    assert.equal(await page.evaluate(() => document.documentElement.classList.contains('dark')), true);

    await page.getByRole('link', { name: 'All issues' }).click();
    await page.waitForURL((url) => url.pathname.replace(/\/$/, '') === '/newsletter');
    await page.locator(`a[href="${issuePath}"]`).filter({ hasText: issueTitle }).waitFor();
    assert.deepEqual(hydrationErrors, [], 'browser hydration errors in dev');
    assert.equal(documentRequests.length, 1, 'client navigation triggered a full document request');
    assert.deepEqual([...loadedDevAssets].sort(), ['/@vite/client', '/src/main.tsx']);

    console.log('PASS: webDavao dev SSR assets, fallback shell branding, and browser hydration');
  } finally {
    await browser?.close();
    await stop(vite);
    await stop(backend);
    fs.rmSync(tempDir, { recursive: true, force: true });
  }
}

await main();
