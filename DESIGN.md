---
version: alpha
name: Minimal Clean
description: Quiet, high-contrast minimal default design system for Kit projects.
---

## Overview

Swiss editorial typography meets a quiet technical workbench: crisp white paper surfaces, deep charcoal ink, 1px hairline rules, generous negative space, and a single cobalt interactive accent. Content and task hierarchy come first; chrome stays out of the way.

This file follows the [`DESIGN.md` format](https://github.com/google-labs-code/design.md) and serves as Kit's initial design baseline. Customize it directly for your product's brand and constraints. Kit updates unchanged defaults and preserves local edits during `kit reconcile`.

## Colors

```yaml
colors:
  primary: "#171717"
  on-primary: "#FFFFFF"
  secondary: "#525252"
  accent: "#1D4ED8"
  on-accent: "#FFFFFF"
  surface: "#FFFFFF"
  surface-subtle: "#F5F5F5"
  on-surface: "#171717"
  outline: "#E5E5E5"
  error: "#B91C1C"
  on-error: "#FFFFFF"
```

A monochrome paper-and-ink palette anchored by one disciplined accent color.

- **Primary (`{colors.primary}`) / On-Primary (`{colors.on-primary}`):** Deep charcoal ink for primary actions, headlines, and core emphasis; crisp white ink on primary fills.
- **Secondary (`{colors.secondary}`):** Muted graphite for captions, metadata, and secondary labels.
- **Accent (`{colors.accent}`) / On-Accent (`{colors.on-accent}`):** Single cobalt blue reserved strictly for interactive focus rings, hover emphasis, links, and active controls.
- **Surface (`{colors.surface}`) / Surface Subtle (`{colors.surface-subtle}`) / On-Surface (`{colors.on-surface}`):** Pure white containers set over a quiet neutral backdrop, carrying deep charcoal reading ink.
- **Outline (`{colors.outline}`):** Decorative hairline 1px dividers and card framing.
- **Error (`{colors.error}`) / On-Error (`{colors.on-error}`):** Clear crimson reserved for destructive actions and validation errors, always paired with non-color cues.

All foreground-background pairs meet or exceed WCAG 2.2 AA contrast (4.5:1 for normal text, 3:1 for large text and UI boundaries).

## Typography

```yaml
typography:
  headline-lg:
    fontFamily: Inter
    fontSize: 32px
    fontWeight: 600
    lineHeight: 1.2
    letterSpacing: -0.02em
  headline-md:
    fontFamily: Inter
    fontSize: 20px
    fontWeight: 600
    lineHeight: 1.3
    letterSpacing: -0.01em
  body-md:
    fontFamily: Inter
    fontSize: 16px
    fontWeight: 400
    lineHeight: 1.6
  body-sm:
    fontFamily: Inter
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.5
  label-md:
    fontFamily: Inter
    fontSize: 14px
    fontWeight: 500
    lineHeight: 1.4
  label-sm:
    fontFamily: Inter
    fontSize: 12px
    fontWeight: 500
    lineHeight: 1.3
    letterSpacing: 0.02em
  code-sm:
    fontFamily: JetBrains Mono
    fontSize: 13px
    fontWeight: 400
    lineHeight: 1.5
```

Two families carry the entire system: **Inter** (falling back to system sans-serif) for UI and prose, and **JetBrains Mono** (falling back to system monospace) for code, identifiers, and aligned numeric tables (`tabular-nums`).

- Keep at most two font weights active on a single screen (`400` paired with `500` or `600`).
- Cap long-form prose measure between 60 and 72 characters for comfortable scanning.
- Establish hierarchy through restrained size steps, weight, and vertical rhythm rather than oversized display type.

## Layout

```yaml
spacing:
  xs: 4px
  sm: 8px
  md: 16px
  lg: 24px
  xl: 48px
  gutter: 24px
  container-max: 1120px
```

The layout follows an 8px spacing scale (`{spacing.sm}`) with a 4px half-step (`{spacing.xs}`) for tight inline alignment.

- **Responsive structure:** Fluid single-column stack on small viewports expanding into a centered max-width container (`{spacing.container-max}`) with `{spacing.gutter}` gutters on desktop.
- **Whitespace:** Let sections breathe with `{spacing.lg}` and `{spacing.xl}` separation rather than packing unrelated controls into equal-weight grids.
- **Overflow:** Preserve readable line lengths and hierarchy across supported viewports; avoid horizontal overflow unless a data surface requires it.

## Elevation & Depth

Hierarchy comes from flat tonal contrast and 1px hairline dividers (`{colors.outline}`), not heavy drop shadows.

- **Canvas:** Page backdrop sits on `{colors.surface-subtle}`.
- **Containers:** Primary cards, tables, and inputs sit on `{colors.surface}` bounded by a crisp 1px `{colors.outline}` border.
- **Overlays:** Reserve a subtle shadow (`0 1px 2px rgba(0, 0, 0, 0.05)`) strictly for floating menus, popovers, or dialogs that overlap content.

## Shapes

```yaml
rounded:
  none: 0px
  sm: 4px
  md: 8px
  full: 9999px
```

Subtle architectural restraint: `4px` (`{rounded.sm}`) for buttons, inputs, and compact interactive controls; `8px` (`{rounded.md}`) for cards and panels; `9999px` (`{rounded.full}`) strictly for status pills and avatars. Keep corner radii consistent within the same view.

## Motion & Micro-interaction

Motion is fast, quiet, and functional. State changes land like a crisp switch; nothing bounces, overshoots, or loops for decoration.

- **State changes:** `120ms ease-out` for interactive feedback (hover, press, focus, toggle).
- **Surface transitions:** `200ms cubic-bezier(0.2, 0, 0, 1)` for panels entering; `150ms cubic-bezier(0.3, 0, 1, 1)` for panels exiting.
- **Restraint:** Animate only `transform` and `opacity` to avoid layout recalculation.
- **Reduced motion:** Honor `prefers-reduced-motion` by collapsing durations to `0ms`.

## Voice & Content Strategy

- **Tone of voice:** Direct, calm, and factual. Avoid exclamation marks, filler, and marketing hyperbole.
- **Capitalization:** Sentence case across headings, navigation, buttons, and form labels.
- **Action labels:** Use concrete verb phrases naming the outcome (for example, "Save changes", "Delete project"), never vague labels like "OK" or "Submit".
- **Empty, loading, and error states:** Empty states explain what belongs there and offer one clear next action. Loading states stay steady and honest. Error messages state what failed and suggest how to recover.
- **Numbers and dates:** Use ISO dates (`YYYY-MM-DD`) in tables, tabular numerals for aligned metrics, and clear unit spacing.

## Components

```yaml
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-primary}"
    typography: "{typography.label-md}"
    rounded: "{rounded.sm}"
    padding: "{spacing.sm}"
    height: 40px
  button-primary-hover:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.on-accent}"
  button-secondary:
    backgroundColor: "{colors.surface-subtle}"
    textColor: "{colors.on-surface}"
    typography: "{typography.label-md}"
    rounded: "{rounded.sm}"
    padding: "{spacing.sm}"
    height: 40px
  button-destructive:
    backgroundColor: "{colors.error}"
    textColor: "{colors.on-error}"
    typography: "{typography.label-md}"
    rounded: "{rounded.sm}"
    padding: "{spacing.sm}"
    height: 40px
  card:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.on-surface}"
    rounded: "{rounded.md}"
    padding: "{spacing.md}"
  input-field:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.on-surface}"
    typography: "{typography.body-md}"
    rounded: "{rounded.sm}"
    padding: "{spacing.sm}"
    height: 40px
  badge-muted:
    backgroundColor: "{colors.surface-subtle}"
    textColor: "{colors.secondary}"
    typography: "{typography.label-sm}"
    rounded: "{rounded.full}"
    padding: "{spacing.xs}"
  divider:
    backgroundColor: "{colors.outline}"
    height: 1px
```

- **Buttons:** One `button-primary` per view for the main outcome; `button-secondary` for supporting actions; `button-destructive` paired with clear confirmation for irreversible operations.
- **Cards:** White `{colors.surface}` panels framed by a 1px `{colors.outline}` border and `{spacing.md}` internal padding.
- **Inputs:** Explicit visible label, `{colors.secondary}` default border (meeting WCAG 2.2 AA 3:1 UI boundary contrast), visible `{colors.accent}` focus ring, and inline `{colors.error}` recovery text when invalid.
- **Badges and dividers:** `badge-muted` conveys non-interactive status or metadata (never styled as a clickable button); `divider` separates distinct sections with a 1px `{colors.outline}` rule.

## Do's and Don'ts

- **Do** prioritize information by user intent and make interactive controls visually distinct from static metadata.
- **Do** meet WCAG 2.2 AA: semantic HTML, accessible names, visible keyboard focus, sufficient contrast and target sizes, non-color status cues, and `prefers-reduced-motion`.
- **Do** inspect rendered UI when browser tooling is available and complete at least one deliberate visual refinement pass for substantive UI changes; report rendered-validation limits honestly.
- **Don't** introduce decorative gradients, glassmorphism, glows, heavy drop shadows, or competing accent colors.
- **Don't** mix sharp and heavily rounded corners in the same view or use more than two font weights per screen.
- **Don't** use generic action labels ("OK", "Submit"), conceal destructive actions, or invent features to justify visual treatment.
