---
name: Kombeweeg
description: Strava-fed campaigns and private goals for a close friend group, set as race-day bibs.
colors:
  tangerine: "#ff5c34"
  cool-blue: "#d7efff"
  paper: "#ffffff"
  black-cherry: "#351e28"
  muted-ink: "#5a4a52"
  line: "#908389"
  hairline: "#e9e2e6"
  tangerine-hover: "#ff7a59"
  cool-blue-soft: "#eef8ff"
  cool-blue-deep: "#c3e6ff"
typography:
  display:
    fontFamily: "Bungee, Impact, sans-serif"
    fontSize: "clamp(4.5rem, 24vw, 6.5rem)"
    fontWeight: 400
    lineHeight: 0.85
    fontFeature: "tnum"
  headline:
    fontFamily: "Bungee, Impact, sans-serif"
    fontSize: "clamp(1.625rem, 6.5vw, 2.5rem)"
    fontWeight: 400
    lineHeight: 1.05
  title:
    fontFamily: "Bungee, Impact, sans-serif"
    fontSize: "1.625rem"
    fontWeight: 400
    lineHeight: 1.1
    fontFeature: "tnum"
  label:
    fontFamily: "Bungee, Impact, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 400
    lineHeight: 1.3
  body:
    fontFamily: "Hanken Grotesk Variable, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.5
  body-strong:
    fontFamily: "Hanken Grotesk Variable, system-ui, sans-serif"
    fontSize: "0.9375rem"
    fontWeight: 700
  meta:
    fontFamily: "Hanken Grotesk Variable, system-ui, sans-serif"
    fontSize: "0.8125rem"
    fontWeight: 400
rounded:
  tag: "4px"
  chip: "6px"
  bib: "10px"
  pill: "999px"
spacing:
  gutter: "1rem"
  gutter-desktop: "1.5rem"
  bib-inset: "0.9rem"
  row: "0.7rem"
  stack-gap: "1.25rem"
  pane-gap: "3rem"
components:
  button-primary:
    backgroundColor: "{colors.tangerine}"
    textColor: "{colors.black-cherry}"
    typography: "{typography.body-strong}"
    rounded: "{rounded.pill}"
    padding: "0.5rem 1.1rem"
  button-pill:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.black-cherry}"
    rounded: "{rounded.pill}"
    padding: "0.35rem 0.9rem"
    height: "2.5rem"
  button-pill-hover:
    backgroundColor: "{colors.cool-blue}"
  bib-band:
    backgroundColor: "{colors.tangerine}"
    textColor: "{colors.black-cherry}"
    typography: "{typography.label}"
    padding: "0.3rem 0.75rem"
  bib-band-peek:
    backgroundColor: "{colors.cool-blue}"
    textColor: "{colors.black-cherry}"
    typography: "{typography.label}"
    padding: "0.3rem 0.75rem"
  bib-front:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.black-cherry}"
    rounded: "{rounded.bib}"
  tear-off-tab:
    backgroundColor: "{colors.cool-blue}"
    textColor: "{colors.black-cherry}"
    typography: "{typography.body-strong}"
    padding: "0.5rem 0.9rem"
  rank-chip:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.black-cherry}"
    rounded: "{rounded.chip}"
    height: "2rem"
  rank-chip-you:
    backgroundColor: "{colors.tangerine}"
    textColor: "{colors.black-cherry}"
  finisher-tag:
    backgroundColor: "{colors.cool-blue}"
    textColor: "{colors.black-cherry}"
    rounded: "{rounded.tag}"
    padding: "0.05rem 0.4rem"
  button-pill-primary:
    backgroundColor: "{colors.tangerine}"
    textColor: "{colors.black-cherry}"
    typography: "{typography.body-strong}"
    rounded: "{rounded.pill}"
    padding: "0.35rem 1.1rem"
    height: "2.5rem"
  button-pill-primary-hover:
    backgroundColor: "{colors.tangerine-hover}"
  input:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.black-cherry}"
    typography: "{typography.body}"
    rounded: "{rounded.chip}"
    padding: "0.5rem 0.75rem"
    height: "2.75rem"
  choice-card:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.black-cherry}"
    rounded: "{rounded.bib}"
    padding: "0.7rem 0.9rem"
  choice-card-hover:
    backgroundColor: "{colors.cool-blue-soft}"
  choice-card-checked:
    backgroundColor: "{colors.cool-blue}"
  choice-pill:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.black-cherry}"
    typography: "{typography.body-strong}"
    rounded: "{rounded.pill}"
    padding: "0.45rem 0.9rem 0.45rem 0.7rem"
  choice-pill-checked:
    backgroundColor: "{colors.cool-blue}"
  start-list-row-hover:
    backgroundColor: "{colors.cool-blue-soft}"
---

# Design System: Kombeweeg

## Overview

**Creative North Star: "The Race Bib"**

Kombeweeg looks like race day among friends: vibrant, social, eye-catching, yet legible at a glance. The signature is the bib: a Tangerine band across the top, a monumental Bungee rank numeral, and a dashed tear-off tab carrying the one fact that matters next ("8.2 km to catch Sam"). Standing reads in seconds, on a phone after a workout or on a desktop.

Energy comes from type scale, bold flat colour and 2px Soft Cherry outlines, never from texture or ornament. The ground is plain white so bibs, numerals and the two pops carry the screen. Black Cherry does the emphasis work a shadow or a heavier weight would do elsewhere. The theme is light only.

The Bib Stack (your bib in front, friends ahead and behind peeking) is the composition of the campaign detail surface; the Start List (one outlined sheet per race state, a fixed number / race / gap column grid, a tear-off footer) is the composition of the campaigns list. The bib anatomy, palette, type pairing and outline language are the global system. Campaign detail, the campaigns list, campaign create and join, goals, and login run on it; goals are flat bibs in a grid, and every goal form (join, "Add a goal", create's last step, the goals editor) is the same Goal Builder. Login and the auth callback share a bare shell (navbar-sized Bungee wordmark, one column (400px, 480px from 600px, 520px from 900px) that centres vertically at every size, lifted to the optical centre, "Powered by Strava") around a flat "Unclaimed" bib, over the one decorative ground in the system: an inline SVG pattern of interlocked dumbbells in flat Hairline grey, turned 45° into a full chain-link lattice. Running shoes (SVG Repo "sports-shoes-2", inlined), drawn bicycles and drawn kettlebells fill the large diamond gaps only, each type in its own vertical column and always upright (a three-column repeat on a 444px tile); the small gaps between dumbbell ends stay empty. It is aria-hidden, never Tangerine or Cool Blue. Its band is Cool Blue here, so Tangerine never competes with the official Connect with Strava button in its body; the title is the page's largest type, and the tear-off tab states what Kombeweeg reads and who sees it. Login errors are Cool Blue notices; callback errors sit in the bib.

**Key Characteristics:**
- White ground, Black Cherry ink, Soft Cherry outlines, Tangerine and Cool Blue as flat pops.
- Bib anatomy: band, monumental numeral, dashed tear-off tab; the start-list sheet reuses band and tear-off.
- Bungee capitals for numerals, titles and labels; Hanken Grotesk for names and reading.
- Flat surfaces defined by 2px Soft Cherry outlines; one hard offset under the bib in focus.
- Tabular figures everywhere a number appears.

## Colors

A white ground with one deep warm-brown ink and two saturated pops, each with one job.

### Primary
- **Tangerine** (#ff5c34): bib bands, the Racing start-list band, the primary button and primary pill, and the "you" marker: your rank chip, your timeline line (4px), and the 3px underline on the active nav link and active tab. Used as a fill or a heavy indicator stroke, never as text.
- **Tangerine Hover** (#ff7a59): hover fill on Tangerine buttons and primary pills. It lightens rather than darkens so Black Cherry text stays above 4.5:1 (about 6:1).

### Secondary
- **Cool Blue** (#d7efff): peek-bib bands, the "On the start line" and "Results" sheet bands, the tear-off tab and start-list tear-off footer, the FINISHER band and tag, notice panels (including the leave confirmation), checked choice cards and choice pills (metric, scope, comparator), the standings row of the bib in front, the rank chips of the top three scorers once a campaign has ended, hover fill on pills and the logout button, and text selection.
- **Cool Blue Soft** (#eef8ff): hover fill on peek bibs, linked bibs, start-list rows, unselected standings rows, and unchecked choice cards and choice pills (on hover-capable devices only).
- **Cool Blue Deep** (#c3e6ff): hover fill on the tear-off tab and the linked start-list footer.

### Neutral
- **Paper White** (#ffffff): page ground (the body background) and bib bodies.
- **Black Cherry** (#351e28): all primary text, rank numerals, focus rings, the drawn select chevron, and an invalid field's outline. The "brown for emphasis".
- **Soft Cherry** (#908389): Black Cherry at about 55% on Paper (3.6:1, so input edges still clear 3:1). Every outline and structural rule: bib, sheet, chip, pill, input and notice outlines, the dashed tear-off rule, the navbar and sticky-bar rules, the 2px rule under the open goal editor, and the front bib's offset. It sits between Black Cherry text and Hairline dividers so edges and rules read as one family, never as a second ink.
- **Muted Ink** (#5a4a52): secondary text, metadata, start-list column labels, the step count, back links at rest, inactive tabs and nav links, disabled pill text, input placeholders.
- **Hairline** (#e9e2e6): list, start-list and goal-builder clause row dividers (1px), the tab-bar baseline (2px), disabled pill borders, chart grid lines, the placeholder numeral while a standing loads. Structure only, never an outline on a bib.

### Named Rules
**The Tangerine Is a Fill Rule.** Tangerine never sets text on white (3.1:1 fails AA), and white never sits on Tangerine. Text on Tangerine is Black Cherry (5.0:1). Tangerine may appear as a fill or as a 3px-or-heavier indicator stroke (active underline, your chart line), never as type.

**The No Green Rule.** The palette carries no green in any role, including success and finished states. Finishing is shown in Cool Blue.

**The Strava Orange Is Strava's Rule.** `#fc4c02` appears only inside Strava's official "Connect with Strava" button and "Powered by Strava" mark. Tangerine stays visibly distinct from it.

## Typography

**Display Font:** Bungee 400 (with Impact, sans-serif), self-hosted via @fontsource
**Body Font:** Hanken Grotesk Variable (with system-ui, sans-serif), self-hosted via @fontsource-variable

**Character:** Bungee's upright sign-painter capitals bring loud, sporty legibility to numbers and titles. Hanken Grotesk is a calm grotesque for names and reading.

### Hierarchy
- **Display** (Bungee 400, clamp(4.5rem, 24vw, 6.5rem), 0.85): the rank numeral on the front bib. Drops to clamp(3rem, 15vw, 4rem) for two-digit ranks and percentages, and to 2.75rem on peek bibs. The flat bib (previews and goal bibs, where the numeral is the percentage done) uses clamp(4rem, 20vw, 5.5rem). Start-list numbers are 2.5rem (line-height 0.9), dropping to 1.5rem past two characters ("64%", "12D").
- **Headline** (Bungee 400, clamp(1.625rem, 6.5vw, 2.5rem), 1.05, uppercase, balanced wrap): campaign titles. The wordmark ("KOMBEWEEG") uses Bungee at 1.25rem and never wraps; in the navbar the signed-in name ellipsizes first to make room. The app icon is a lowercase serif "kb" on a gradient: purple for staging, orange for production. Each environment's icons and web app manifest live in `app/ui/public/icons/<staging|prod>/` and are picked at build time by `VITE_APP_ENV`, so new artwork is a file swap. The login and callback titles ("Get your bib", "Signing you in…", "Not signed in") use Bungee at clamp(2rem, 10vw, 3.25rem), line-height 1, uppercase, balanced, wrapping anywhere so long words never clip; their lead sentence is Hanken 1.0625rem at 1.45.
- **Title** (Bungee 400, 1.625rem, 1.1): the progress value on the front bib (1.125rem when longer than nine characters), "Get your bib" on a campaign's unclaimed bib and other in-page Bungee headings such as create's step titles and "Not racing yet" and the goals page's "No goals yet" (1.5rem). Bungee 1.625rem also sets the claim pair "No. —", values on preview bibs, and the target input. A goal-builder condition value is set in Bungee 1.25rem (line-height 1.1) in a 7.5rem input, its unit in Hanken 700 0.9375rem beside it.
- **Label** (Bungee 400, 0.75rem, 1.3, uppercase): bib and sheet band text ("AHEAD", "+8.2 KM", "START LIST · RACING") and start-list column labels (NO. / RACE / NEXT GAP, line-height 1.2, Muted Ink). The FINISHER tag uses 0.6875rem; rank chips use 0.9375rem; create's "n / 4" step count is 0.875rem in Muted Ink. Group labels over standings and charts ("Together", "All sports", "Run · Pace") are Bungee 0.875rem uppercase, line-height 1.3, in Black Cherry.
- **Body** (Hanken Grotesk 400, 1rem; 700 for names, values and controls at 0.875 to 1rem): names, activity lines, buttons, tabs, field labels, start-list race names and gap values, the tear-off tab and footer (700, 0.9375rem). Descriptions cap at 65ch.
- **Meta** (Hanken Grotesk 400, 0.8125 to 0.875rem, Muted Ink): last-active notes, "to go" lines, meta line. Attribution at 0.75rem.

### Named Rules
**The Names Stay Human Rule.** Bungee is capitals only, so people's names, activity titles and anything user-written are set in Hanken Grotesk. Campaign titles are the one user-written string set in Bungee, as headline and bib band text; in start-list rows the race name is Hanken Grotesk 700, clamped to two lines.

**The Tabular Rule.** Every number uses tabular figures (`font-variant-numeric: tabular-nums`) so values align down lists and across bibs.

## Layout

Phone-first, one column with 1rem side gutters inside a 1120px max container. The order is header, tabs, then the bib stack, then the panel; on phones the stack shows only under Standings. From 900px the body becomes two panes: a sticky stack column (minmax(340px, 400px)) on the left and tabs plus panel on the right, 3rem apart, with 1.5rem gutters. Lists are three-column grids (2.25rem rank chip, flexible name, right-aligned value) with 0.7rem row padding and 1px Hairline dividers, so numbers sit in a strict right-hand column. Everything holds at 320px: names and band text truncate with ellipsis rather than wrap.

The campaigns list stacks its sheets in one column, 1.25rem apart. A start-list row is a three-column grid (3.5rem number, flexible race, auto right-aligned gap), 0.75rem gap and inline padding, 0.7rem row padding over 1px Hairline dividers; the column-label row sits on a 2px Soft Cherry rule. From 900px the Racing sheet takes a left column (max 640px) and the other sheets a side column (280 to 400px), 2.5rem apart. Create and join pair a preview bib (340 to 400px, sticky on create) with the form (max 560px on create, 480px on join), 3rem apart from 900px; below 900px the preview sits above the form. Create runs four steps (name, window, group target, your goal). On phones create's Back / count / Next bar is sticky to the viewport bottom with a 2px Soft Cherry top rule and safe-area padding; from 900px it sits inline under the form.

The goals page is a grid of flat goal bibs (auto-fill columns of at least 340px, capped at 100% on phones, 1.25rem gap) under the page headline; with no goals it shows one flat "No goals yet" bib, capped at 560px so it stays a bib rather than a banner. Editing a goal replaces its bib in the same grid slot: the editor spans the full row, caps at 560px, and closes on a 2px Soft Cherry rule. On campaign detail, standings group by sport under a group label, 1.75rem between groups, and a sport splits further by goal kind when its goals differ in kind: totals (add up over the period) carry the plain sport label, single efforts and habits add "· Single efforts" / "· Habits" ("Run · Habits"), because their percentages mean different things (a share of the whole target, one activity's closeness, weeks hit so far) and ranking them together compares nothing; a pooled campaign opens with a Together group whose rows are each member's contribution (rank chip, name, amount with their share of the group), when the metric can be split. Standings rows carry 0.5rem of inline padding, offset by an equal negative margin, so the selected fill has room without moving the columns. While the front bib is not the Together bib, a one-line group summary (label left, "536 km of 1,000 km · 54%" right) sits between the switcher and the stack. The timeline repeats one chart per group and metric, 1.75rem apart. Above the bib stack, one row of three compact selects (group, period Week / Month / Campaign, view By goal / By person; 700 0.875rem, 2.5rem tall, 2.75rem on touch, 0.4rem apart, 1.25rem below) sets what the stack shows; each select only appears when it has a choice to offer.4rem gap, 1rem below) switches the group the stack shows.

## Elevation & Depth

Surfaces are flat. Bibs, chips, pills and notices are defined by 2px Soft Cherry outlines, not shadows. The single depth cue is a hard, unblurred Soft Cherry offset (`box-shadow: 0 6px 0 var(--line)`) under the front bib so it reads as on top of the stack.

**The One Lift Rule.** Only the bib in focus gets the hard offset. Nothing else casts a shadow: preview bibs, empty-state bibs and start-list sheets sit flat. The 1px inset that thickens an invalid input's outline is a stroke, not a shadow.

Motion: bringing a neighbour's bib to the front is one orchestrated swap, entering from the peek's side (translate and scale from 0.9, 380ms on `--ease-out-expo`, cubic-bezier(0.16, 1, 0.3, 1)) while the old bib fades in 140ms. Under reduced motion the swap is instant. Hover fills (pills, peeks, linked bibs, start-list rows, choice cards and pills) transition in 160ms on the same ease. Create's preview bib updates instantly as you type, with no swap.

## Shapes

Bibs, start-list sheets, notices, choice cards and the private-goal box have softly rounded corners (10px) with a 2px outline and clipped bands. Rank chips and text inputs are small rounded squares (6px); the FINISHER tag is tighter (4px). Every button is a pill (999px) with a 2px Soft Cherry border. The dashed 2px Soft Cherry rule is the tear-off motif: it separates the tear-off tab from the bib and the tear-off footer from a start-list sheet, outlines the private-goal box, and marks quiet pills ("Back to you", "Leave campaign", create's "Cancel"). Tabs are underline tabs, not pills. Short radio sets are choice pills (999px). Selects are 6px inputs with a drawn chevron. Goal-builder conditions are separated by 1px Hairline rules, not boxed. Icons are 1 to 1.1rem stroked SVG arrows and a padlock, 2px round strokes in currentColor.

## Components

### Buttons
Tactile, outlined, pill-shaped.
- **Shape:** full pill (999px), 2px Soft Cherry border.
- **Primary:** Tangerine fill, Black Cherry text, Hanken Grotesk 700 0.9375rem, 0.5rem 1.1rem. Used for "Join campaign" on the unclaimed bib in the stack. Disabled at 60% opacity.
- **Primary pill:** the shared form of the primary action elsewhere: pill metrics (min-height 2.5rem, 0.35rem 1.1rem) with a Tangerine fill, 700 0.9375rem, Tangerine Hover on hover; disabled keeps the Soft Cherry border and Black Cherry text at 60% opacity. "New campaign", "Next", "Create campaign", "Join campaign" on the join page, and the confirming "Leave". One per view region.
- **Pill (secondary):** Paper fill, Black Cherry text, 700 0.875rem, min-height 2.5rem. Hover fills Cool Blue on hover-capable devices only (every hover fill in the system is gated this way, so a tapped control never stays lit on a phone). Disabled drops the border to Hairline and text to Muted Ink. The quiet variant uses a dashed border.
- **Focus:** 3px solid Black Cherry outline, 2px offset, on every interactive element (a global `:focus-visible` rule is the fallback).
- **Back link:** a Muted Ink 600 0.875rem text link with a leading arrow, 2.5rem tall, that darkens to Black Cherry on hover; one shared `.back` rule in `style.css`, used above create, join and campaign detail.
- **Two-step destructive action:** "Leave campaign" is a quiet pill; pressing it swaps in a Cool Blue notice naming the consequence with "Stay" (pill) and "Leave" (primary pill). Deleting a goal does the same inside its tear-off tab: the quiet "Delete" pill swaps the tab to "Delete this goal?" with "Keep" (pill) and "Delete" (primary pill). Deleting a logged activity swaps its row's quiet "Delete" for "Delete this activity?" with the same pair. Admin's custom sports and metrics use the same swap. Focus moves to "Keep" when the confirmation opens, back to "Delete" when it is kept, and after a delete to the next row's "Delete" (else the list heading).
- **Touch:** on coarse pointers, pills, choice pills, the inline nav links and logout, back links, the wordmark and every tab reach a 2.75rem (44px) minimum height (tabs also a 2.75rem minimum width).
- **Add pill:** a secondary pill with a leading 1rem stroked plus ("Add condition", "Add a goal").

### Chips
- **Rank chip:** 2rem tall, 6px radius, 2px Soft Cherry outline, Bungee 0.9375rem tabular numeral. Your row's chip fills Tangerine; once a campaign has ended, the chips of the top three ranks that scored fill Cool Blue (podium).
- **FINISHER tag:** Cool Blue fill, Black Cherry Bungee 0.6875rem capitals, 4px radius.

### Guild pages
"My guilds", "New guild" and the guild page are one 40rem column (`.guild-page` in `style.css`): Bungee headings, a 2px bordered list of rows (name over a Muted Ink line), and focus sports picked as checkbox choice pills.

### Cards / Containers
- **Corner Style:** 10px.
- **Background:** Paper; notices fill Cool Blue.
- **Shadow Strategy:** none, except the front bib (see Elevation & Depth).
- **Border:** 2px Soft Cherry, solid; dashed for the private-goal box.
- **Internal Padding:** 0.6 to 0.9rem.

### Inputs / Fields
- **Style:** Paper fill, 2px Soft Cherry outline, 6px radius, min-height 2.75rem, Hanken Grotesk 400 1rem with tabular figures, 0.5rem 0.75rem padding; Muted Ink placeholder. Number spinners are hidden. Selects drop the platform arrow for a drawn Black Cherry chevron (1.1rem, 0.65rem from the right edge, 2.25rem right padding). A target field sets its value in Bungee 1.625rem, max 12rem wide.
- **Field:** label or legend in Hanken 700 0.9375rem above the control, 0.35rem gap, 1.25rem below; hints in Meta.
- **Focus:** the standard 3px Black Cherry ring at 2px offset.
- **Error:** the outline turns full Black Cherry and thickens by a 1px inset (reads as 3px without shifting layout) and a Black Cherry 700 0.875rem message sits under the field. No red: errors are carried by weight and wording.
- **Choice cards:** radio options as 2px-outlined 10px cards (0.7rem 0.9rem) with a bold title and Meta explanation; checked fills Cool Blue, hover fills Cool Blue Soft only where hover exists; the native radio is tinted Black Cherry; focus rings the whole card.
- **Choice pills:** short radio sets (metric, Total / One activity scope, comparators) as outlined pills, 700 0.9375rem, 0.45rem 0.9rem 0.45rem 0.7rem, with the same checked and hover fills. They are global, not per-surface.

### Navigation
A Paper bar with a 2px Soft Cherry bottom rule. Bungee wordmark left; links in Hanken Grotesk 600, Muted Ink, the active link in Black Cherry with a 3px Tangerine underline offset 6px. Logout is an outlined pill that fills Cool Blue on hover. Under 720px the links, user name and logout collapse behind a 2.75rem outlined round menu button (Cool Blue while open) into a Paper panel under the bar, closed by a 2px Soft Cherry rule: links are 2.75rem rows over 1px Hairline dividers, then the name, then the logout pill. The panel closes on navigation, Escape (focus returns to the button) and a tap outside. Campaign tabs (and the admin view's Users / Catalog / Audit tabs) follow the same grammar: 700 1rem labels over a 2px Hairline baseline, the selected tab marked by a 3px Tangerine underline, arrow keys move between tabs.

### The Bib (signature)
A 2px-outlined, 10px card with three parts. The **band** runs across the top in Bungee label capitals with two justified slots (campaign name and wearer; or "AHEAD" and the gap): Tangerine on the front bib, Cool Blue on peeks and when the wearer has finished ("FINISHER"). The **body** sets the rank as a monumental numeral bottom-left against the value and sub-lines right-aligned. The **tear-off tab** sits under a 2px dashed rule on Cool Blue, carrying the next gap in Hanken 700 with a trailing arrow; it is a button when it steps the field (hover deepens the blue). Peek bibs are 64% wide (max 250px), carry a 2.75rem numeral with name and last-active note, and step the field when tapped. Peeks and the tear-off tab are pointer paths only (out of the tab order); every swipe has the Ahead / Behind pill equivalent, which is the keyboard path and stays focusable at the ends of the field by using `aria-disabled` rather than `disabled`. A peek whose gap is zero reads "Level". The front bib has four states: your standing in the selected group; the Group bib (band "Group", pooled percentage as numeral, one sub-line each for the target, the distance left and the time note) under "Together", whose tab says what you added ("You added 42 km · 18%", or "You haven't added to the group yet") and whose peeks are the top two contributors (bands "Top" and "2nd" with their totals, "18% of the group" as the note) instead of neighbours in the field; "Set your goal" for a member with no goal yet (band "You", primary pill); and "Get your bib" for a non-member (band "No. —" / "Unclaimed", Join primary pill). While browsing, the ends of the field show a placeholder peek in the peek's place, Cool Blue band "Leading" or "Last" with no numeral ("Top of the field" / "Back of the field"); it is not a button. Once the campaign has ended the band reads "Final" in place of the campaign name, the group bib counts "short" instead of "to go", and the two bibs without a standing say "No goal set" or "Race over". When a member has standings in more than one group, or the campaign is pooled, the group select in the row above the stack ("Together" plus each sport group and kind) switches it.

The **flat bib** is the same anatomy without the offset, for previews and empty states: create's live preview, join's preview with the "No. —" / "Assigned when you join" claim pair, the empty campaigns list ("No. —" / "Unclaimed" band holding "Not racing yet" and a primary pill), and goal bibs. A **goal bib** bands the goal name and its sport (or "Finisher" in Cool Blue once met), sets the percentage done as numeral, the current value as Title and each condition as a Meta sentence, and its tear-off tab holds the date range with Edit (pill) and Delete (quiet pill) at 2.25rem tall. When the bib links somewhere, its campaign name is a stretched link: the name carries the accessible name, the whole bib is the hit area, hover fills Cool Blue Soft, and the focus ring wraps the bib.

### The Start List (signature)
One 2px-outlined, 10px sheet per race state, no offset. Each opens with a full-width band in Label capitals with the state left and a count right: Tangerine for "Start list · Racing", Cool Blue for "On the start line" and "Results". The Racing sheet adds a column-label row (NO. / RACE / NEXT GAP). Rows put your number in Bungee (rank, group percentage, or days to start such as "12D"), the race name in Hanken 700 with a Meta line under it, and the gap or value right-aligned in Hanken 700 tabular with a Meta sub-line ("470 m" / "to Sam"). The race name is a stretched link covering the row, so hover fills the row Cool Blue Soft and the focus ring sits inset on the row; Join pills and retry links sit above it. Racing closes with a dashed-rule Cool Blue tear-off footer naming your closest move across every race, linking to that race with a trailing arrow (Cool Blue Deep on hover). A finished target adds the FINISHER tag under the race name.

### Standings Rows
Rank chip, a human name in Hanken 700 with a Meta note under it, and a right-aligned tabular value with a Meta sub-line, over 1px Hairline dividers. Rows that stand for a bib are buttons: the one on the bib in front is marked `aria-current` and fills Cool Blue; others fill Cool Blue Soft on hover-capable devices only. Tapping a row whose bib is scrolled out of view on a phone scrolls the stack back into view (instantly under reduced motion). Contribution rows under "Together" are not buttons.

### The Goal Builder (signature)
One form for every goal: a goal name input, a sport select ("All sports", each sport group, "Other sport…" which reveals a Strava sport-type input), and a "What counts" fieldset of condition rows divided by 1px Hairline rules. Each row is a metric select (with a quiet "Remove" pill beside it when there is more than one row), then a wrapping line of choice pills: the Total / One activity pair only when the metric supports both (otherwise the scope is plain Hanken 700 text), then the comparator pair, then the Bungee value input with its unit. Lower-is-better metrics (pace) read "or faster" / "or slower" instead of "at least" / "at most". An "Add condition" add pill closes the list. Errors sit under each row in the standard error style.

### The Exercise Log (blocks)
Manual strength and "HIIT & circuits" sessions are logged as ordered **blocks**. A block is a flat 10px card with a 2px Soft Cherry outline: a Label-capitals "Block n" title left, a rounds stepper right (two 2.75rem outlined round buttons around a tabular "3 rounds", the minus going Hairline-bordered at 1), then its stations over 1px Hairline rules like goal-builder conditions, then "Add exercise" and a quiet "Remove block" pill. Each station is an exercise picker with its result fields underneath, which follow the exercise's measure: kg and reps; reps; metres (and an optional kg when the exercise takes a weight); or a digit-masked time (and optional kg). Fields appear only once an exercise is chosen. "Add block" sits under the cards. Straight sets are one station with several rounds, a superset is two stations; there is no special type for complexes or circuits. A saved session reads as one line in the history: "3 × (Bench press 80 kg × 5 + Pull-up × 8); SkiErg 1 km". Distance and a session distance field are hidden for these sports because distance belongs to a station.

**The Exercise Picker** is an editable combobox with list autocomplete: type to filter by name or muscle, arrows and Enter to choose, Escape to close, and the box shows the chosen name. Its list is a Paper panel with a 2px Soft Cherry outline and a 10px radius (max 16rem tall, scrolling), options at least 2.75rem tall with the name in Hanken 700 over a Meta line ("Weight × reps · Chest, Triceps"); the highlighted option fills Cool Blue and the chosen one carries a check. The last option, "Add “name” as a new exercise", opens the **new-exercise form** in place under the picker: name, how it is measured (choice pills), a "A weight is optional" pill for distance and time, and muscles (checkbox choice pills), with the primary "Add exercise" pill. The new exercise is selected straight away and focus returns to the picker.

**Admin Exercises tab** (beside Users, Catalog and Audit): rows of name over a Meta line (measure, muscles, "used 3×" or "unused") with quiet pills. An unused exercise has Edit and Delete (the same two-step Keep / Delete swap as the catalog). A used one can't be deleted, so it has Edit, Merge and Archive: Merge moves a duplicate's history and goals onto the exercise to keep (after one confirmation), and Archive hides it from new logs and goal suggestions while past sessions keep it. Archive is reversible so it doesn't ask; the row moves to an "Archived" list below, where Restore brings it back, and focus follows the button. Re-adding an archived name from the picker restores it. Edit and Merge open an outlined panel under the row. A used exercise's measure is locked, with the reason stated; Merge offers only live exercises measured the same way.

### The Feed
The Feed tab on campaign detail is the campaign's pulse: the last 7 days of activity, newest first, under a Label-capitals day heading ("Today", "Yesterday", "Mon 17 Nov"). It opens with one Meta line naming who logged what since the viewer last looked ("Sam, Jo and 2 others logged 6 activities since you last looked."), or "You're caught up." once they have, and nothing on a first visit. A row is the existing three-part row (name, activity title, sport and time, value right-aligned in the measure being raced, or time when it has none) with a second Meta line of the details the viewer turned on (pace for runs and walks, speed for rides, average watts, "Effort 42") and, for a manual session, up to three lines of its exercises then "+N more". The viewer's own rows carry a 4px Tangerine stroke on the left, as "you" does everywhere. A dashed Soft Cherry rule with a Cool Blue tab ("2 new since you looked", the tear-off motif) closes the new rows. What counts as new is fixed when the feed loads and clears when the viewer leaves the tab. Heart rate is never shown. A quiet "Choose which details show" link at the foot goes to Settings.

### Settings
A single-column page (max 560px, the log page's width) reached from the signed-in name in the navbar, which is a link and carries the same Tangerine underline as the active nav link, on the menu and on all of its pages. The page is a menu: a Bungee "Settings" heading over three link cards in the choice-card style (2px Line border, 10px radius, 44px tall at least), each a bold title over a Meta hint with an arrow on the right: "App permissions", "Developer feedback" and "Release notes" (its hint names the current version). Every page opens with the shared back link to Settings.

**App permissions** holds what Settings used to. One section, "Feed details": four checkbox choice cards (Pace and speed, Power, Effort, Exercises), each a bold title over a Meta hint, all on by default. Each saves the moment it is toggled, so there is no Save button; a failure shows the standard error under the list and the card keeps its stored state. The note under the heading says only the viewer's own view changes.

**Developer feedback** is built in only when `VITE_FEEDBACK_ENABLED=true` (the `FEEDBACK_ENABLED` GitHub environment variable); otherwise its card is absent and its address goes back to Settings. It sends a note to the developer by email, so a member verifies an email address first and replies can reach them. Unverified, the page first shows a card (2px Line border, 10px radius) headed "Verify your email to send feedback" that says feedback reaches the developer by email and a verified address lets a reply reach the member, with one primary "Verify email" pill; nothing is asked for until it's pressed. Then a Label-capitals "Step 1 of 2" over "Your email" (hint: a 6-digit code goes to it) and a primary "Send code" pill; then "Step 2 of 2" with a "6-digit code" field (numeric keyboard, one-time-code autofill, letter-spaced, focused as it appears) under a hint naming the address and the 15-minute limit, with a primary "Verify" pill and a quiet "Send a new code" pill that goes back to the address. Verified, a Meta line "Replies go to …" sits beside a quiet "Change email" pill, then "Kind" as three pill radios (Bug, Idea, Other; Bug chosen), a six-row "Message" box (4,000 characters at most) and a primary "Send feedback" pill. Sending clears the box and a bold status line says "Thanks, it's sent." Errors use the standard field error with copy for each case (wrong code, expired code, a code sent under a minute ago, the email not going out).

**Release notes** lists every release newest first, starting with a Meta line "You're on version 0.8.0." Each release is a section under a Hairline rule: the version as a Bungee heading, a Meta line with its kind ("Major update", "New features" or "Fixes and polish") and date ("25 Nov 2026"), then its notes, each a bold plain-language title over a Meta sentence; no icons, no PR numbers.

### Release notes dialog
Versions are semver: major for app-wide updates, minor for new features, patch for fixes and polish. The dialog opens on app open, over whatever page a signed-in, approved member lands on, only when a major or minor release is newer than the last version they closed; patch-only releases never open it, and it is never shown to someone awaiting approval. It lists every release they haven't seen, patches included (someone who never closed one sees the newest feature release and anything after it). A Paper panel with a 2px Soft Cherry outline and a 10px radius, 32rem wide at most, over a dimmed backdrop. On a short screen only the list scrolls (it's a focusable region): the "Release notes" heading stays at the top and the footer stays in view at the bottom above a Hairline rule, and the list opens at its first release. Each release is its version as a small Bungee heading, its kind as a Meta line, then its notes separated by Hairline rules. The footer has an underlined "All release notes" link on the left, which closes the dialog and opens the page, and one primary Tangerine "Got it" pill on the right, focused on open. Escape closes it the same way, and focus returns to where it was. Closing it saves the current version on the server, so it stays closed on every device until the next major or minor release in `lib/releases.ts`.

### Charts
ECharts draws on canvas, so the chart reads the colour tokens from `:root` at render time. It imports only the ECharts parts it uses and loads with the Timeline tab. Your line is Tangerine at 4px; other members alternate Black Cherry and Muted Ink at 2px and differ by dash pattern, each named at its line end, so colour is never the only cue. Grid lines are Hairline; the target line is a 2px dashed Black Cherry rule labelled "Target". A screen-reader table carries the full data. Each group and metric gets its own chart under a group label ("Together" first when pooled).

## Do's and Don'ts

### Do:
- **Do** put the next gap on the bib's tear-off tab ("8.2 km to catch Sam").
- **Do** set every number in tabular figures.
- **Do** give every swipe interaction a visible button equivalent ("Ahead" / "Behind").
- **Do** show "Powered by Strava" on every screen that displays Strava data.
- **Do** mark "you" with Tangerine, consistently, on every surface: your band, your rank chip, your chart line.
- **Do** outline bibs, sheets, chips, pills, inputs and notices in 2px Soft Cherry, and focus with a 3px Black Cherry ring at 2px offset.
- **Do** make a whole bib or start-list row clickable with a stretched link on its name, keeping nested controls above it.
- **Do** word lower-is-better comparisons as "or faster" / "or slower", never "at most" a pace.
- **Do** drop trailing zeros in values: "536 km" not "536.0 km", "2h" not "2h 0m".

### Don't:
- **Don't** set text in Tangerine on white, or white text on Tangerine.
- **Don't** set people's names, activity titles or other user-written reading text in Bungee.
- **Don't** introduce green, or Strava orange `#fc4c02`, into Kombeweeg's own UI.
- **Don't** drift into a dark neon fitness-tracker look or a generic white-card dashboard.
- **Don't** add texture, gradients or soft shadows. Depth is outline plus the single front-bib offset.
