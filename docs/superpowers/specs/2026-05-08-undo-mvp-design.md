# Undo MVP Design

## Goal

Build a lightweight Go-powered website called `undo` that interrupts impulsive contact behavior with a single high-impact interaction and turns that interruption into a funny, shareable daily report.

## Product Shape

`undo` is not a relationship analysis app and not a community product in MVP. It is a one-screen emotional interruption tool with a second share surface.

The MVP does two things well:

1. Let the user hit a giant `赛博清醒锤` button when they want to contact someone they should not contact.
2. Turn the user's restraint into a stylish, darkly funny report card they can save and share.

## Audience

People who know a connection is emotionally one-sided but still feel pulled to text, check, or fantasize. They want interruption, not therapy.

## Experience Principles

- Extreme clarity: the first screen should be understandable in under one second.
- Fast payoff: every tap should trigger motion, sound, and a sharp line instantly.
- Self-mocking but not cruel: copy should be witty, sobering, and meme-friendly.
- Zero setup: no login, no onboarding, no mandatory form input.

## MVP Scope

### In scope

- Single-page website served by a Go HTTP server
- Large primary button with press animation
- Vibration feedback where browser/device support it
- Short generated sound using browser audio APIs
- Rotating hard-hitting quote copy
- Persistent local stats via `localStorage`
- Daily stats panel
- Shareable report card rendered to canvas and downloadable as an image
- Lightweight Go health endpoint and static asset serving

### Out of scope

- User accounts
- Cloud storage
- AI-generated personalized diagnosis
- Social feed, comments, or chat
- Real analytics backend

## Information Architecture

### Screen 1: Hammer Surface

The hero area fills the first viewport and contains:

- Brand name `undo`
- A one-line promise about cutting off emotional spirals
- One huge circular or pill-shaped hammer button labeled with wording like `我要找他` / `我又上头了`
- A compact live stat row showing `今日拦截`, `累计锤击`, and `连续清醒`
- A small shared-feeling line that gives the page a social pulse without requiring real backend counts

### Screen 2: Report Surface

A report section sits immediately below the hero or opens as an overlay after enough taps. It contains:

- A themed preview card
- Today's title or diagnosis label
- Today's tap count
- Total tap count
- A single toxic-but-funny conclusion
- A button to regenerate the card copy
- A button to save the generated image

## State Model

All state stays in browser local storage under one app key.

Stored fields:

- `totalHits`
- `dailyHits`
- `lastHitDate`
- `streakDays`
- `longestStreak`
- `lastQuoteIndex`
- `reportVariant`

Daily reset happens on the client when the stored date differs from the current local date.

## Interaction Design

When the user taps the hammer button:

1. Button compresses visually.
2. Page briefly shakes.
3. Device vibrates if supported.
4. Browser plays a very short synthetic splash/slap-like audio sting.
5. One quote appears in oversized text.
6. Stats increment and persist.
7. If the new state reaches a milestone, the report section gets highlighted.

Milestones for MVP:

- First tap of the day
- 20 total taps
- 50 total taps
- 24 or more daily hits

## Copy System

The copy system uses curated arrays, not AI.

Three layers:

1. `impactQuotes`: short wake-up lines shown after each hit
2. `reportTitles`: labels like `今日小丑指数归零` and `尊严资产暂未清仓`
3. `reportClosers`: summary lines that interpolate counts into shareable conclusions

## Technical Design

### Backend

Go server responsibilities:

- Serve the app shell and embedded assets
- Expose `/healthz`
- Keep runtime simple enough to deploy anywhere

### Frontend

Vanilla HTML, CSS, and JavaScript are sufficient for MVP.

Reasons:

- Extremely small interaction surface
- No routing complexity
- Faster build and fewer moving parts for a first viral experiment

### Asset Strategy

Use Go `embed` for HTML/CSS/JS so the app runs as a single binary after build.

## Error Handling

- If vibration is unavailable, proceed silently.
- If audio autoplay is blocked, user interaction still counts and visuals still fire.
- If `localStorage` fails, keep the app usable in-memory for the current session.
- If image download is unsupported, still show the report preview and allow retry.

## Testing Strategy

### Go tests

- Root handler returns the app shell
- Static assets are embedded and served successfully
- Health endpoint returns 200 and `ok`

### Manual browser checks

- Hammer tap updates all visible counts
- Refresh preserves local state
- Daily reset logic behaves correctly when dates change
- Report image renders and downloads
- Layout remains usable on mobile width and desktop width

## Delivery Definition

The MVP is done when:

- A user can open the site and immediately understand the single main action
- Tapping the hammer produces clear interruption feedback
- Stats persist across refreshes
- A report card can be generated and saved as an image
- The app builds and runs from a Go binary without external services
