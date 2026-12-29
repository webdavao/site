---
name: webDavao
description: Calm single-column hub, weekly dispatch, and event archive for Davao City's web community.
colors:
  mint-paper: "#FBFFF8"
  fresh-mint: "#F0FFEF"
  pure-white: "#FFFFFF"
  soft-tint: "#F4FBF3"
  secondary-mint: "#EDF9EE"
  deep-pine: "#16321D"
  muted-pine: "#4A6650"
  leaf-green: "#44955B"
  deep-forest: "#2E6F42"
  durian-gold: "#F9C75C"
  warm-amber: "#F2B059"
  grow-amber: "#b87414"
  border-mint: "#D4E6D6"
  input-mint: "#B8D3BC"
  hero-mint: "#CDE6CF"
  danger-red: "oklch(0.55 0.2 27.5)"
  dark-ground: "#0E1D13"
  dark-cover: "#112418"
  dark-surface: "#152B1D"
  dark-tint: "#13261A"
  dark-secondary: "#183020"
  dark-ink: "#F2FAF3"
  dark-muted: "#A9C2AE"
  dark-accent: "#6CC484"
  dark-accent-strong: "#87D69C"
  dark-hero-pipe: "#58B473"
  dark-gold-ink: "#132518"
  dark-border: "#233E2B"
  dark-hero-border: "#23422E"
  dark-danger: "oklch(0.68 0.19 27.5)"
typography:
  display:
    fontFamily: "'Alan Sans Variable', 'Alan Sans', ui-sans-serif, system-ui, sans-serif"
    fontSize: "2.3rem"
    fontWeight: 700
    lineHeight: 1.18
    letterSpacing: "-0.025em"
  headline:
    fontFamily: "'Alan Sans Variable', 'Alan Sans', ui-sans-serif, system-ui, sans-serif"
    fontSize: "2.15rem"
    fontWeight: 700
    lineHeight: 1.2
    letterSpacing: "-0.025em"
  title:
    fontFamily: "'Alan Sans Variable', 'Alan Sans', ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 700
    lineHeight: 1.3
    letterSpacing: "-0.025em"
  body:
    fontFamily: "'Vend Sans Variable', 'Vend Sans', ui-sans-serif, system-ui, sans-serif"
    fontSize: "16px"
    fontWeight: 400
    lineHeight: 1.65
    letterSpacing: "0em"
  label:
    fontFamily: "'Vend Sans Variable', 'Vend Sans', ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 600
    lineHeight: 1.35
    letterSpacing: "0em"
rounded:
  sm: "0.45rem"
  md: "0.5rem"
  lg: "0.85rem"
  full: "9999px"
spacing:
  cell: "48px"
  column: "44rem"
  gutter: "1.25rem"
  section: "2rem"
components:
  primary-button:
    backgroundColor: "{colors.durian-gold}"
    textColor: "{colors.deep-pine}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    height: "2.6rem"
    padding: "0 1.15rem"
  subscribe-button:
    backgroundColor: "{colors.deep-forest}"
    textColor: "{colors.mint-paper}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    height: "2.65rem"
    padding: "0 1rem"
  card:
    backgroundColor: "{colors.pure-white}"
    textColor: "{colors.deep-pine}"
    rounded: "{rounded.lg}"
    padding: "1.25rem"
  subscribe-well:
    backgroundColor: "{colors.secondary-mint}"
    textColor: "{colors.deep-pine}"
    rounded: "0.8rem"
    padding: "1.25rem"
  input:
    backgroundColor: "{colors.pure-white}"
    textColor: "{colors.deep-pine}"
    rounded: "{rounded.md}"
    height: "2.65rem"
    padding: "0 0.875rem"
  badge:
    backgroundColor: "{colors.secondary-mint}"
    textColor: "{colors.muted-pine}"
    rounded: "{rounded.full}"
    padding: "0.125rem 0.5rem"
  email-card:
    backgroundColor: "{colors.mint-paper}"
    textColor: "{colors.deep-pine}"
    rounded: "12px"
    padding: "28px"
    width: "580px"
---

## Overview

**Creative North Star: "The Quiet Community Dispatch"**

webDavao's interface reads like a well-kept local publication. The site keeps content inside a narrow `44rem` reading column on warm mint-ivory paper, pairing plain typography with hairline borders and generous vertical air so links, dates, and meetup details stay easy to scan on a phone or laptop.

Only the homepage header and hero step outside that quiet rhythm. A unified light-mint (`#F0FFEF`) or deep-forest (`#112418`) band carries the brand mark, primary links, and headline, flanked on the left and right by deterministic modular pipework snapped to `48px` square cells. Every secondary page drops the hero and pipe panels in favor of a compact single-column navigation bar.

This visual language connects `webdavao.org`, `state.webdavao.org`, the weekly `webDavao Newsletter` emails, and the `/tools/patterns` generator using the same palette, typography, and 13-tile pipe system.

**Key Characteristics:**
- Single `44rem` reading column across desktop and mobile
- Flattened tonal layering with `1px` hairline borders and zero drop shadows
- Snapped-to-grid `48px` pipe panels framing only the homepage hero band above `820px`
- 1:1 parity between web newsletter issues and rendered email templates
- Straight English copy with explicit `Sample` labels on seeded preview records

## Colors

The palette runs on cool-tinted mint paper and deep pine ink in light mode, inverting to low-glare forest greens in dark mode (`html.dark`). Durian gold is reserved for primary calls to action, small brand accents, and pipe hub terminals.

### Primary

- **Leaf Green** (`#44955B` light, `#6CC484` dark, `--accent`): Brand accent, focus outline, homepage hero highlight, and pipe stroke. The homepage pipe panels shift slightly brighter in dark mode (`#58B473`, `--hero-pipe`).
- **Deep Forest** (`#2E6F42` light, `#87D69C` dark, `--accent-strong`): Accessible text links, calendar tile month headers, and the light-mode subscribe button fill.
- **Durian Gold** (`#F9C75C` both modes, `--gold`): Primary call-to-action button fill, the custom apostrophe in the homepage headline, the role-cycler underline, the diamond triad divider, and the dark-mode subscribe button fill.

### Secondary

- **Warm Amber** (`#F2B059` both modes, `--gold-warm`): Pipe hub terminal rings, email diamond dividers, and the dark-mode footer `Grow` word.
- **Grow Amber** (`#b87414` light mode): Darkened amber used for the `Grow` word on light backgrounds in the footer and emails so text meets contrast requirements.
- **Danger Red** (`oklch(0.55 0.2 27.5)` light, `oklch(0.68 0.19 27.5)` dark, `--danger`): Inline form validation and submission error announcements.

### Neutral

- **Mint Paper** (`#FBFFF8` light, `#0E1D13` dark, `--bg`): Main page ground and email card background.
- **Fresh Mint** (`#F0FFEF` light, `#112418` dark, `--cover-bg`): Homepage unified header and hero band ground, plus the email outer canvas.
- **Pure White** (`#FFFFFF` light, `#152B1D` dark, `--surface`): Event cards, issue cards, form inputs, and pattern tool panels.
- **Soft Tint** (`#F4FBF3` light, `#13261A` dark, `--surface-tint`): Subtle intermediate surface token defined in `style.css`.
- **Secondary Mint** (`#EDF9EE` light, `#183020` dark, `--secondary`): Subscribe wells, confirmation callouts, calendar tile headers, and neutral badges.
- **Deep Pine** (`#16321D` light, `#F2FAF3` dark, `--ink`): Primary headings and body copy. Button labels on Durian Gold use Deep Pine in light mode and Dark Gold Ink (`#132518`, `--gold-ink`) in dark mode.
- **Muted Pine** (`#4A6650` light, `#A9C2AE` dark, `--ink-muted`): Dates, summaries, helper text, and footer links.
- **Border Mint** (`#D4E6D6` light, `#233E2B` dark, `--border`): Hairline dividers and card outlines. Inputs step slightly stronger with Input Mint (`#B8D3BC` light, `rgba(236, 250, 238, 0.26)` dark, `--input-border`), and the homepage hero band uses Hero Mint (`#CDE6CF` light, `#23422E` dark, `--hero-border`).

**The Logo Surface Rule.** The `webdavao.svg` mark (`#44955B` green and `#F9C75C` gold) sits only on light mint or paper (`#F0FFEF`, `#FBFFF8`) or near-black forest dark surfaces (`#112418`, `#0E1D13`). Never place it on mid-tone or bright green fills.

## Typography

Two variable typefaces handle the whole site, bundled locally with `@fontsource-variable`. Email templates fall back to the platform sans-serif stack for client compatibility.

- **Headings and display (`Alan Sans Variable`)**: Used for `h1` to `h3`, card titles, calendar tile day numerals, navigation brand moments, and the footer triad. Set at weight `700` with `-0.025em` tracking and `text-wrap: balance`. The homepage hero `h1` scales fluidly between `1.7rem` and `2.3rem` at `1.18` line height; secondary page `h1` titles scale between `1.65rem` and `2.15rem` at `1.2` line height.
- **Body and UI (`Vend Sans Variable`)**: Used for prose, form controls, navigation links, and metadata. Base size is `16px` with `1.65` line height and antialiased rendering. Secondary metadata sits around `0.84rem` to `0.9rem`.
- **Links**: Underlined by default with `3px` offset and a muted `38%` tint of `--accent-strong` that deepens to solid `currentColor` on hover. Text selection uses `42%` opacity Durian Gold.
- **Tabular numerals**: Apply `tabular-nums` to calendar date tiles, event dates, newsletter issue numbers, publication dates, seed inputs, and pattern pixel dimensions so stacked figures align cleanly.

**The No-Eyebrows Rule.** Headings lead their sections directly without small uppercase kicker labels above them. Section hierarchy relies on spacing, `1px` horizontal borders, and the size gap between headings and body text.

## Layout

All primary reading views stay within a centered `44rem` column with `1.25rem` horizontal padding on narrow screens and `1.5rem` from `640px` upward.

- **Homepage hero shell**: Uses a three-column CSS grid (`1fr minmax(0, 44rem) 1fr`) stretching edge to edge inside `.hero-band`. The center track holds the header bar, hero headline, lede, and calls to action. The outer tracks hold left and right `PipeSidePanel` SVG grids snapped to `48px` square cells with a minimum height of `288px`, clipped cleanly with vertical `1px` hairline borders and zero gradient fade. Below `820px`, the grid collapses to one column and hides the side panels.
- **Homepage content sections**: Next event, `webDavao Newsletter`, State of Davao Web, and Contact stack inside `main`, separated by `2rem` padding and margin above a `1px` top border.
- **Secondary route header**: `/newsletter`, `/newsletter/$slug`, `/events`, `/events/$slug`, `/submit`, `/tools/patterns`, and the not-found page skip `.hero-band` and render `SecondaryHeader`, a quiet single-column top bar capped at `44rem` with the logo, three primary links (`Newsletter`, `Events`, `Submit`), and the light/dark theme toggle.
- **Responsive event cards**: When an event has a poster image, desktop layouts split into a text track and a `7.75rem` square poster (`13rem` on event detail pages). On mobile, the poster moves above the text. Events without a poster collapse cleanly to a single text column with no placeholder graphic.

## Elevation & Depth

The interface is strictly flat. No box shadows, blurred glass panels, or layered floating cards appear anywhere on the site or in email templates.

Depth comes from three quiet signals:
- Tonal paper shifts: Mint Paper (`--bg`) ground, Fresh Mint (`--cover-bg`) hero zone, Secondary Mint (`--secondary`) subscribe wells and callouts, and Pure White (`--surface`) event and tool cards.
- Hairline dividers: `1px` solid borders in Border Mint (`--border`), Hero Mint (`--hero-border`), or Input Mint (`--input-border`).
- Open spacing: Generous vertical padding between sections separates content without heavy containers.

**The Flat Hairline Rule.** Separate surfaces with a tonal step and a `1px` border. Do not add drop shadows or blur effects to cards, buttons, headers, or modals.

## Shapes

Geometry balances rounded, approachable controls with a strict square illustration grid.

- **Small controls (`0.45rem`)**: Calendar date tiles, location-pin icon squares, the header theme toggle, and compact controls inside `/tools/patterns`.
- **Buttons and inputs (`0.5rem`)**: Primary CTAs, subscribe form controls, text fields, textareas, and submission-kind radio chips.
- **Cards and wells (`0.75rem` to `0.85rem`)**: Event cards and confirmation wells use `0.85rem`; the subscribe well uses `0.8rem`; newsletter issue event/project boxes use `0.75rem`; email cards use `12px`.
- **Pills (`9999px`)**: Event status tags (`Rescheduled`, `Cancelled`, `Postponed`, `Moved online`), `Sample` labels, and newsletter event scope badges (`Davao`, `PH`, `Online`).
- **Modular pipe cells (`48px` square default)**: Every pipe tile occupies a square grid cell with stroke width scaled to `11.4%` of the cell size and crisp `butt` line caps.
- **Event posters (`1:1` square)**: Event cover images crop cleanly inside square `aspect-square` frames (`0.65rem` radius in cards, `0.75rem` on detail pages).
- **Triad divider (`5px` rotated square)**: A `5px` by `5px` Durian Gold square rotated `45deg` with a `1px` radius separates `Connect ◆ Learn ◆ Grow` in the footer and email footer.

## Components

### Buttons
Primary calls to action (hero `Get the newsletter`, events page `Share an event`, event registration, form submission, and pattern PNG export) use a Durian Gold fill with Deep Pine text (`--gold-ink`), subtle `14%` dark hairline border, `0.5rem` radius, and `2.6rem` to `2.7rem` height. The `SubscribeWell` button uses Deep Forest with Mint Paper text in light mode and switches to Durian Gold with Dark Gold Ink in dark mode. Secondary buttons (such as `Randomize` and `Download SVG`) use a surface or secondary tint fill with a `1px` border.

### Cards and event rows
`EventCard` presents the event title, optional status and `Sample` pills, a compact calendar-date tile (`DEC / 19`), a matching location-pin or video icon badge, the summary, and utility links (`Event details`, `Add to calendar`, `OpenAjang JSON`). If `coverImageUrl` is present, a linked square poster sits on the right on desktop and on top on mobile. Newsletter archive items use hairline-divided list rows instead of boxed cards, while issue pages group linked events and featured projects inside bordered surface cards.

### Inputs and subscribe well
Form fields use `1px` `--input-border` outlines, surface fills, `0.5rem` radii, and visible `2px` `--accent` focus rings. `SubscribeWell` places an email input and submit button inside a bordered `--secondary` container with a hidden honeypot field, inline success (`role="status"`) or error (`role="alert"`) text, and a direct link to `/newsletter.atom`. On `/submit`, users switch between `Web project`, `Tech event`, and `Workshop or talk idea` via accessible radio chips; drafts stay separated per kind so switching tabs does not wipe entered text.

### Navigation
`SiteNavBar` contains the `webdavao.svg` home link, three concise text links (`Newsletter`, `Events`, `Submit`), and a square icon toggle switching between `Moon` and `Sun` glyphs (`lucide-react`). Active route links shift to `--accent-strong` and pick up an underline. `SiteFooter` displays `webDavao · A PWAPilipinas Community`, the `Connect ◆ Learn ◆ Grow` triad, site links (including `Pattern tool`, `State of Davao Web`, and `Facebook`), and public feed links (`Newsletter feed`, `Event feed`, `Event calendar`).

### Modular pipe system and `/tools/patterns`
`web/src/lib/pipes.ts` generates deterministic connected-port grids using seeded 2D value noise across 13 modular pipe tiles: Truchet arcs, dual curves, crosses, tees, circuit elbows, straight runs, and green or gold hub-ring terminals. It powers both the homepage `PipeSidePanel` flanks (seeds `2026` left, `8000` right, `8x7` cells at `48px`) and the interactive generator at `/tools/patterns`. The tool exposes presets (`1:1 Event poster`, `16:9 Cover`, `Social card`, `3:1 Banner`), four palettes (`Cover Mint`, `Deep Pine`, `Warm Paper`, `Gold Accent`), tile family filters, grid toggle, and SVG or `2x` PNG downloads.

### Email templates
Templates in `web/src/emails/` render in-process through `@nedpals/pbssr/email` (`react-email` with Tailwind `pixelBasedPreset`), sharing the `#F0FFEF` canvas, `#FBFFF8` card, `#D4E6D6` borders, `#16321D` ink, and `#2E6F42` links. Emails force `color-scheme: light only` for predictable client rendering.
- `issue`: Mirrors `/newsletter/$slug` with the `newsletter-header.png` masthead, `Read on the web` link, picks, events, featured projects, and the verbatim `{{{RESEND_UNSUBSCRIBE_URL}}}` footer.
- `welcome`: Plain-English subscription confirmation linking to the latest published issue, events, and submission form.
- `submissionAlert`: Operator intake summary linking directly to PocketBase Admin (`/_/`).

## Do's and Don'ts

### Do
- Keep body and heading contrast at WCAG AA or higher across both light and dark modes (including using `#b87414` for `Grow` on light backgrounds).
- Preserve `2px` `--accent` `focus-visible` outlines on every link, button, input, textarea, and select control.
- Respect `prefers-reduced-motion: reduce` on the homepage role cycler, removing transitions and automatic rotation when reduced motion is active.
- Use semantic landmarks (`header`, `nav`, `main`, `article`, `footer`) and explicit `role="status"` / `role="alert"` regions for form feedback.
- Label seeded preview records explicitly as `Sample` and add `noindex` meta tags to sample event and issue pages.
- Keep `webDavao` standalone in the hero lede, and place `webDavao · A PWAPilipinas Community` and `Connect ◆ Learn ◆ Grow` inside the shared footer and email footer.
- Use straight English, sentence case headings, specific facts, and real links.

### Don't
- Do not place `webdavao.svg` on mid-tone or bright green backgrounds.
- Do not add gradient fades to the homepage pipe side panels or display them below `820px`.
- Do not put tiny uppercase eyebrow kickers above section headings.
- Do not add box shadows, placeholder images for events without posters, or fabricated metrics and testimonials.
- Do not use inconsistent newsletter capitalization; always write `webDavao` and `webDavao Newsletter`.
