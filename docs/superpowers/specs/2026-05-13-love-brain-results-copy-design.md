# Love Brain Results Copy Design

## Goal

Redesign the three results sections in the `恋爱脑体检中心` report so they read like clear, warm, screenshot-friendly guidance instead of internal labels or stitched-together tags.

## Scope

This design only changes the result-page content model and labels for:

- the current `高敏场景` block
- the current `自我校准建议` block
- the current `今日小练习` block

It does not change the scoring model, 16 type codes, or report layout beyond the presentation needed to improve readability.

## Product Decisions

### Section Titles

Replace the existing titles with:

- `你最容易上头的时候`
- `给你的提醒`
- `今天先练这个`

### Voice

The copy should feel:

- warm and readable
- specific enough to create a mental picture
- like a perceptive friend talking, not a therapist report
- practical without sounding like homework

Avoid:

- internal or clinical phrasing such as `高敏`, `校准`, `修复`
- pure keyword tags such as `暧昧升温 / 模糊承诺`
- abstract slogans that could fit any type

### Content Model

Each of the 16 types should define:

1. **Readable trigger scenes**
   - 4 short full-sentence or near-full-sentence items
   - each item should describe a recognizable relationship moment and the user's likely reaction

2. **Readable advice**
   - 1 main paragraph built from the existing type advice
   - 1 type-aligned rotating follow-up sentence
   - still selected by answer fingerprint so same type can feel slightly fresher

3. **Readable task set**
   - 3 concrete actions
   - must be doable today
   - should sound like gentle suggestions, not punishment

### Rendering

- The trigger section should render as a list, not a slash-joined line.
- The advice section should remain a paragraph.
- The task section should remain an ordered list.

## Technical Approach

- Keep results owned by the current 16-type path in `internal/lovebrain`.
- Continue using the answer fingerprint only to rotate within the same type's variants.
- Do not mix trait-derived scenario or advice fragments into these three sections.

## Files

- Modify: `internal/lovebrain/lovebrain_diagnosis_extras.go`
- Modify: `internal/web/assets/index.html`
- Modify: `internal/web/assets/static/app.js`
- Modify: `internal/web/server_test.go`
- Modify: `internal/lovebrain/lovebrain_test.go`
- Modify: `preview/lovebrain.html`
- Modify: `preview/app.js`
