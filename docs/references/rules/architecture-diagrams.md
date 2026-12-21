---
kind: ruleset
slug: architecture-diagrams
description: Models software architecture as a declarative graph, then renders static SVG diagrams with directional data-flow animation.
status: active
registry_scope: downstream
applies_to:
  - architecture
  - diagram
  - svg
  - documentation
  - data-flow
  - readme
  - coding-agent
read_policy_default: conditional
---

# Ruleset: architecture-diagrams

## Purpose

- Give coding agents one repeatable visual modeling system for software architecture and data-flow diagrams.
- Keep diagrams diffable: agents write a compact declarative graph before they draw SVG.
- Keep the visual grammar stable across docs, READMEs, architecture specs, and web pages.
- Leave a later standalone spec-to-SVG renderer possible without changing the graph model.

This rule defines modeling and rendering constraints. It does not add a Kit CLI, layout engine, or renderer package.

## Applies When

- Creating or materially updating an architecture diagram, system diagram, or data-flow diagram.
- Adding a diagram to a README, architecture spec, design note, or web page.
- A user asks for a static system diagram with directional data-flow lines.
- An agent must explain runtime flow among verified components.

Load this rule before drawing. Preserve a stronger project diagram system when one already exists and is current.

## Rules

### Start From Repository Evidence

- Inspect code, specs, and existing diagrams before naming a node or edge.
- Draw only components, stores, queues, and integrations that repository evidence supports.
- Mark unknown or proposed parts as unknown or proposed. Do not invent services to fill a layout.
- Prefer one diagram per question. Split a crowded system into a context diagram and a focused flow diagram.

### Declarative Modeling First

Write a compact, tool-neutral graph before any SVG. Keep the graph next to the diagram or in the architecture spec. Use this schema:

```yaml
diagram:
  id: order-intake
  title: Order intake
  viewBox: [0, 0, 920, 400]
groups:
  - id: client
    label: Client
    bounds: [20, 20, 190, 320]
nodes:
  - id: browser
    label: Browser
    kind: client
    group: client
    bounds: [45, 168, 140, 56]
edges:
  - id: browser-api-request
    from: browser
    to: api
    flow: sync
    direction: forward
    path: orthogonal
    fromSide: right
    toSide: left
    phase: 1
```

Required fields:

- `diagram.id`, `diagram.title`, `diagram.viewBox`
- `nodes[].id`, `nodes[].label`, `nodes[].kind`, `nodes[].bounds` as `[x, y, width, height]`
- `edges[].id`, `edges[].from`, `edges[].to`, `edges[].flow`, `edges[].direction`

Optional fields:

- `groups[]` for layers or trust boundaries, with `id`, `label`, and `bounds`
- `nodes[].group`
- `edges[].path`: `orthogonal` or `cubic`
- `edges[].phase`: integer sequence step for staggered animation
- `edges[].waypoints`: list of `[x, y]` routing points between the endpoints; elbow vertices for `orthogonal`, Bézier control points for `cubic`
- `edges[].fromSide` and `edges[].toSide`: `top`, `right`, `bottom`, or `left`
- `edges[].label` only when the edge meaning is not obvious from `flow`

Allowed `flow` values: `sync`, `async`, `storage`, `external`.
Allowed `direction` values: `forward`, `reverse`, `bidirectional`.
Allowed `kind` values: `client`, `service`, `worker`, `queue`, `store`, `external`, or a project term that maps to one of those roles.

Prefer two directed edges with separate `phase` steps for request and response. When one `bidirectional` edge is used, draw double arrowheads with `marker-start` and `marker-end`, and keep motion static or neutral so agents do not diverge. For `reverse`, keep path geometry from `from` to `to`, use `marker-start` instead of `marker-end`, and reverse dash and packet motion with positive `stroke-dashoffset` and `offset-distance` from `100%` to `0%`.

Keep identifiers stable across edits. Diff the graph, then update the SVG to match it.

### Visual Grammar And Design Tokens

- Render a static inline SVG with an explicit `viewBox`. Set `width` and `height` to the viewBox size or omit them and let CSS size the SVG.
- Derive a short prefix from `diagram.id`. Use that prefix on CSS class names, element IDs (`<title>`, `<desc>`, `<marker>`, `<path>`), and keyframe names so two diagrams on one page never collide. The golden `order-intake` diagram uses `oi`.
- Place every node and group at fixed coordinates from the graph. Do not use force-directed layout, physics, or random jitter.
- Draw component nodes as rounded rectangles (`rx` 8 to 12). Put the label inside the node. Keep labels short.
- Draw groups as subtle containers behind nodes. Use a quiet fill and a hairline stroke. Put the group label in the container, not on an edge.
- Draw connectors as orthogonal elbow `<path>` values or smooth cubic Bézier `<path>` values. Honor `fromSide`, `toSide`, and `waypoints` when present. End each directed edge with a clean arrowhead marker.
- Keep nodes and base connector strokes static. Animate only the flow overlay.
- Use crisp system or Inter-like typography. Node `kind` labels stay at 10 px. Body labels stay at 12 to 13 px. Group labels stay at 11 px, uppercase, and short enough to fit inside the container width.
- When an edge label is needed, use 10 to 11 px muted text with a `#FFFFFF` halo or pill so it stays readable over lines and does not cross nodes.
- Keep at least 16 px between nodes, and keep connectors from crossing labels.
- Include a compact legend when more than one flow type appears.

Use these tokens unless the repository `DESIGN.md` already defines a stronger diagram palette:

| Token | Value | Use |
| --- | --- | --- |
| `canvas` | `#FFFFFF` | Diagram background |
| `ink` | `#171717` | Node stroke and primary labels |
| `muted` | `#525252` | Group labels, kinds, legend |
| `group-fill` | `#F5F5F5` | Group containers |
| `group-stroke` | `#D4D4D4` | Group hairline |
| `sync` | `#1D4ED8` | Synchronous request or response |
| `async` | `#B45309` | Asynchronous event or stream |
| `storage` | `#047857` | Storage or persistence |
| `external` | `#6D28D9` | External integration |

Keep text and stroke contrast readable on the canvas. Pair color with labels or a legend. Do not rely on color alone.

### Directional Flow Animation

- Keep node boxes, labels, groups, and the faint base connector static.
- Show direction with arrowheads plus motion along the path.
- March a dashed overlay with `stroke-dasharray` and a continuous `stroke-dashoffset` keyframe animation.
- Optionally send a small packet dot along the same path with CSS `offset-path` or SVG `<animateMotion>`. Use `cx="0" cy="0"` on SVG circles with CSS `offset-path` so it does not add a static offset.
- Default stagger delay is `(phase - 1) * 0.35s` for `animation-delay` or `begin`.
- Give every animated diagram a `@media (prefers-reduced-motion: reduce)` rule that stops dash motion, hides packets, and leaves the static arrows visible.
- If the renderer uses SMIL `<animateMotion>`, hide those packets under reduced motion. SMIL does not pause from that media query by itself.
- Do not animate node position, group size, or layout.

### Embedding

- Inline the SVG in HTML or Markdown that can host SVG. Do not replace the golden grammar with a screenshot unless the host cannot render SVG.
- Give the SVG `role="img"`, a `<title>`, and a `<desc>` that names the flow in text.
- Keep decorative packets out of the accessibility tree with `aria-hidden` when the host allows it.
- Scope CSS class names, element IDs (`<title>`, `<desc>`, `<marker>`, `<path>`), and keyframe names with the diagram prefix.
- GitHub Markdown strips `<style>` and SMIL animation in README SVGs. Put basic presentation attributes (`fill`, `stroke`, `stroke-width`, `font-family`, `font-size`) on elements so the diagram stays readable as a static figure when `<style>` is stripped. HTML pages still render the full animation.

## Anti-Patterns

- Drawing first and inventing the graph afterward.
- Force-directed, physics, or auto-layout diagrams that move between renders.
- Reusing generic class, marker, or path IDs across diagrams on one page.
- Overlapping labels, connectors that run through node text, or arrows with no direction.
- Unverified components, stores, or vendors that the repository does not contain.
- Rainbow palettes, glow stacks, drop shadows, or motion on the nodes themselves.
- Animation with no reduced-motion rule.
- One diagram that tries to show every internal function of every service.
- A Mermaid or image export that drops the declarative graph and cannot be diffed.

## Verification

Before completing diagram work, verify:

- The declarative graph exists and every rendered node and edge corresponds 1:1 to a graph `id`.
- Every node and edge is supported by repository evidence, or marked unknown or proposed.
- The SVG parses, has a `viewBox`, and uses fixed node coordinates.
- Class names, element IDs (`<title>`, `<desc>`, `<marker>`, `<path>`), and keyframe names use the diagram prefix.
- Nodes are rounded rectangles. Groups are subtle containers. Connectors are orthogonal or cubic paths with arrowheads.
- Flow colors match the token table or the project's documented palette, and a legend is present when needed.
- Base connectors and nodes stay static. Directional motion uses marching dashes, traveling packets, or both.
- Sequence phases, when used, stagger by `(phase - 1) * 0.35s`.
- `prefers-reduced-motion: reduce` stops animation and leaves a readable static diagram.
- Presentation attributes keep the diagram readable if `<style>` is stripped.
- Labels do not overlap nodes, edges, or each other.
- The `<title>` and `<desc>` describe the same system as the drawing.

Open the rendered SVG and check layout, contrast, and reduced-motion behavior. A passing XML parse is not a visual check.

## Examples

Declarative graph for the golden diagram:

```yaml
diagram:
  id: order-intake
  title: Order intake
  viewBox: [0, 0, 920, 400]
groups:
  - id: client
    label: Client
    bounds: [20, 20, 190, 320]
  - id: application
    label: Application
    bounds: [230, 20, 430, 320]
  - id: data
    label: Data and partners
    bounds: [680, 20, 220, 320]
nodes:
  - id: browser
    label: Browser
    kind: client
    group: client
    bounds: [45, 168, 140, 56]
  - id: api
    label: Orders API
    kind: service
    group: application
    bounds: [255, 70, 150, 56]
  - id: worker
    label: Fulfillment
    kind: worker
    group: application
    bounds: [255, 250, 150, 56]
  - id: queue
    label: Order events
    kind: queue
    group: application
    bounds: [455, 250, 150, 56]
  - id: store
    label: Postgres
    kind: store
    group: data
    bounds: [715, 70, 150, 56]
  - id: partner
    label: Partner API
    kind: external
    group: data
    bounds: [715, 250, 150, 56]
edges:
  - id: request
    from: browser
    to: api
    flow: sync
    direction: forward
    path: orthogonal
    fromSide: right
    toSide: left
    waypoints: [[214, 184], [214, 90]]
    phase: 1
  - id: persist
    from: api
    to: store
    flow: storage
    direction: forward
    path: orthogonal
    fromSide: right
    toSide: left
    phase: 2
  - id: publish
    from: api
    to: queue
    flow: async
    direction: forward
    path: orthogonal
    fromSide: bottom
    toSide: top
    waypoints: [[330, 188], [530, 188]]
    phase: 3
  - id: consume
    from: queue
    to: worker
    flow: async
    direction: forward
    path: orthogonal
    fromSide: left
    toSide: right
    phase: 4
  - id: partner-call
    from: worker
    to: partner
    flow: external
    direction: forward
    path: cubic
    fromSide: bottom
    toSide: bottom
    waypoints: [[330, 328], [790, 328]]
    phase: 5
  - id: response
    from: api
    to: browser
    flow: sync
    direction: forward
    path: orthogonal
    fromSide: left
    toSide: right
    waypoints: [[222, 106], [222, 212]]
    phase: 6
```

Canonical golden example. Prefix `oi` scopes classes, markers, and paths. Nodes stay static. Dashes march. Packets follow each path. Reduced-motion CSS pauses the motion. Presentation attributes keep a static figure if `<style>` is stripped.

```svg
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 920 400" width="920" height="400" role="img" aria-labelledby="oi-title oi-desc">
  <title id="oi-title">Order intake architecture with directional data flow</title>
  <desc id="oi-desc">A browser sends a synchronous request to an API. The API writes to Postgres, publishes to a queue, a worker consumes the event, and the worker calls a partner API. A staggered response returns to the browser.</desc>
  <style>
    .oi-canvas { fill: #FFFFFF; }
    .oi-group { fill: #F5F5F5; stroke: #D4D4D4; stroke-width: 1; }
    .oi-group-label { fill: #525252; font: 600 11px Inter, ui-sans-serif, system-ui, sans-serif; letter-spacing: 0.04em; }
    .oi-node { fill: #FFFFFF; stroke: #171717; stroke-width: 1.25; }
    .oi-node-label { fill: #171717; font: 600 13px Inter, ui-sans-serif, system-ui, sans-serif; }
    .oi-node-kind { fill: #525252; font: 500 10px Inter, ui-sans-serif, system-ui, sans-serif; }
    .oi-edge { fill: none; stroke-width: 2; stroke-linecap: round; stroke-linejoin: round; }
    .oi-edge-base { fill: none; stroke-width: 2; stroke-linecap: round; stroke-linejoin: round; opacity: 0.28; }
    .oi-flow { stroke-dasharray: 7 9; animation: oi-march 1.1s linear infinite; }
    .oi-sync { stroke: #1D4ED8; }
    .oi-async { stroke: #B45309; }
    .oi-storage { stroke: #047857; }
    .oi-external { stroke: #6D28D9; }
    .oi-packet { opacity: 1; offset-rotate: 0deg; animation: oi-travel 2.2s linear infinite; }
    .oi-packet-sync { fill: #1D4ED8; }
    .oi-packet-async { fill: #B45309; }
    .oi-packet-storage { fill: #047857; }
    .oi-packet-external { fill: #6D28D9; }
    .oi-legend { fill: #525252; font: 500 11px Inter, ui-sans-serif, system-ui, sans-serif; }
    @keyframes oi-march { to { stroke-dashoffset: -16; } }
    @keyframes oi-travel { from { offset-distance: 0%; } to { offset-distance: 100%; } }
    @media (prefers-reduced-motion: reduce) {
      .oi-flow { animation: none; stroke-dasharray: none; }
      .oi-packet { display: none; animation: none; }
    }
  </style>
  <defs>
    <marker id="oi-arrow-sync" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
      <path d="M 0 0 L 10 5 L 0 10 z" fill="#1D4ED8"/>
    </marker>
    <marker id="oi-arrow-async" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
      <path d="M 0 0 L 10 5 L 0 10 z" fill="#B45309"/>
    </marker>
    <marker id="oi-arrow-storage" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
      <path d="M 0 0 L 10 5 L 0 10 z" fill="#047857"/>
    </marker>
    <marker id="oi-arrow-external" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
      <path d="M 0 0 L 10 5 L 0 10 z" fill="#6D28D9"/>
    </marker>
  </defs>
  <rect class="oi-canvas" x="0" y="0" width="920" height="400" fill="#FFFFFF"/>
  <rect class="oi-group" x="20" y="20" width="190" height="320" rx="12" fill="#F5F5F5" stroke="#D4D4D4" stroke-width="1"/>
  <text class="oi-group-label" x="36" y="42" fill="#525252" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="11" font-weight="600">CLIENT</text>
  <rect class="oi-group" x="230" y="20" width="430" height="320" rx="12" fill="#F5F5F5" stroke="#D4D4D4" stroke-width="1"/>
  <text class="oi-group-label" x="246" y="42" fill="#525252" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="11" font-weight="600">APPLICATION</text>
  <rect class="oi-group" x="680" y="20" width="220" height="320" rx="12" fill="#F5F5F5" stroke="#D4D4D4" stroke-width="1"/>
  <text class="oi-group-label" x="696" y="42" fill="#525252" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="11" font-weight="600">DATA AND PARTNERS</text>

  <path id="oi-path-request-base" class="oi-edge-base oi-sync" d="M 185 184 H 214 V 90 H 255" fill="none" stroke="#1D4ED8" stroke-width="2" opacity="0.28"/>
  <path id="oi-path-request" class="oi-edge oi-flow oi-sync" d="M 185 184 H 214 V 90 H 255" fill="none" stroke="#1D4ED8" stroke-width="2" marker-end="url(#oi-arrow-sync)"/>
  <circle class="oi-packet oi-packet-sync" cx="0" cy="0" r="4" fill="#1D4ED8" opacity="0" aria-hidden="true" style="offset-path: path('M 185 184 H 214 V 90 H 255')"/>

  <path id="oi-path-response-base" class="oi-edge-base oi-sync" d="M 255 106 H 222 V 212 H 185" fill="none" stroke="#1D4ED8" stroke-width="2" opacity="0.28"/>
  <path id="oi-path-response" class="oi-edge oi-flow oi-sync" d="M 255 106 H 222 V 212 H 185" fill="none" stroke="#1D4ED8" stroke-width="2" marker-end="url(#oi-arrow-sync)" style="animation-delay: 1.75s"/>
  <circle class="oi-packet oi-packet-sync" cx="0" cy="0" r="4" fill="#1D4ED8" opacity="0" aria-hidden="true" style="offset-path: path('M 255 106 H 222 V 212 H 185'); animation-delay: 1.75s"/>

  <path id="oi-path-persist-base" class="oi-edge-base oi-storage" d="M 405 98 H 715" fill="none" stroke="#047857" stroke-width="2" opacity="0.28"/>
  <path id="oi-path-persist" class="oi-edge oi-flow oi-storage" d="M 405 98 H 715" fill="none" stroke="#047857" stroke-width="2" marker-end="url(#oi-arrow-storage)" style="animation-delay: 0.35s"/>
  <circle class="oi-packet oi-packet-storage" cx="0" cy="0" r="4" fill="#047857" opacity="0" aria-hidden="true" style="offset-path: path('M 405 98 H 715'); animation-delay: 0.35s"/>

  <path id="oi-path-publish-base" class="oi-edge-base oi-async" d="M 330 126 V 188 H 530 V 250" fill="none" stroke="#B45309" stroke-width="2" opacity="0.28"/>
  <path id="oi-path-publish" class="oi-edge oi-flow oi-async" d="M 330 126 V 188 H 530 V 250" fill="none" stroke="#B45309" stroke-width="2" marker-end="url(#oi-arrow-async)" style="animation-delay: 0.7s"/>
  <circle class="oi-packet oi-packet-async" cx="0" cy="0" r="4" fill="#B45309" opacity="0" aria-hidden="true" style="offset-path: path('M 330 126 V 188 H 530 V 250'); animation-delay: 0.7s"/>

  <path id="oi-path-consume-base" class="oi-edge-base oi-async" d="M 455 278 H 405" fill="none" stroke="#B45309" stroke-width="2" opacity="0.28"/>
  <path id="oi-path-consume" class="oi-edge oi-flow oi-async" d="M 455 278 H 405" fill="none" stroke="#B45309" stroke-width="2" marker-end="url(#oi-arrow-async)" style="animation-delay: 1.05s"/>
  <circle class="oi-packet oi-packet-async" cx="0" cy="0" r="4" fill="#B45309" opacity="0" aria-hidden="true" style="offset-path: path('M 455 278 H 405'); animation-delay: 1.05s"/>

  <path id="oi-path-partner-call-base" class="oi-edge-base oi-external" d="M 330 306 C 330 328, 790 328, 790 306" fill="none" stroke="#6D28D9" stroke-width="2" opacity="0.28"/>
  <path id="oi-path-partner-call" class="oi-edge oi-flow oi-external" d="M 330 306 C 330 328, 790 328, 790 306" fill="none" stroke="#6D28D9" stroke-width="2" marker-end="url(#oi-arrow-external)" style="animation-delay: 1.4s"/>
  <circle class="oi-packet oi-packet-external" cx="0" cy="0" r="4" fill="#6D28D9" opacity="0" aria-hidden="true" style="offset-path: path('M 330 306 C 330 328, 790 328, 790 306'); animation-delay: 1.4s"/>

  <rect class="oi-node" x="45" y="168" width="140" height="56" rx="10" fill="#FFFFFF" stroke="#171717" stroke-width="1.25"/>
  <text class="oi-node-label" x="115" y="192" text-anchor="middle" fill="#171717" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="13" font-weight="600">Browser</text>
  <text class="oi-node-kind" x="115" y="208" text-anchor="middle" fill="#525252" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="10" font-weight="500">client</text>

  <rect class="oi-node" x="255" y="70" width="150" height="56" rx="10" fill="#FFFFFF" stroke="#171717" stroke-width="1.25"/>
  <text class="oi-node-label" x="330" y="94" text-anchor="middle" fill="#171717" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="13" font-weight="600">Orders API</text>
  <text class="oi-node-kind" x="330" y="110" text-anchor="middle" fill="#525252" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="10" font-weight="500">service</text>

  <rect class="oi-node" x="255" y="250" width="150" height="56" rx="10" fill="#FFFFFF" stroke="#171717" stroke-width="1.25"/>
  <text class="oi-node-label" x="330" y="274" text-anchor="middle" fill="#171717" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="13" font-weight="600">Fulfillment</text>
  <text class="oi-node-kind" x="330" y="290" text-anchor="middle" fill="#525252" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="10" font-weight="500">worker</text>

  <rect class="oi-node" x="455" y="250" width="150" height="56" rx="10" fill="#FFFFFF" stroke="#171717" stroke-width="1.25"/>
  <text class="oi-node-label" x="530" y="274" text-anchor="middle" fill="#171717" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="13" font-weight="600">Order events</text>
  <text class="oi-node-kind" x="530" y="290" text-anchor="middle" fill="#525252" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="10" font-weight="500">queue</text>

  <rect class="oi-node" x="715" y="70" width="150" height="56" rx="10" fill="#FFFFFF" stroke="#171717" stroke-width="1.25"/>
  <text class="oi-node-label" x="790" y="94" text-anchor="middle" fill="#171717" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="13" font-weight="600">Postgres</text>
  <text class="oi-node-kind" x="790" y="110" text-anchor="middle" fill="#525252" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="10" font-weight="500">store</text>

  <rect class="oi-node" x="715" y="250" width="150" height="56" rx="10" fill="#FFFFFF" stroke="#171717" stroke-width="1.25"/>
  <text class="oi-node-label" x="790" y="274" text-anchor="middle" fill="#171717" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="13" font-weight="600">Partner API</text>
  <text class="oi-node-kind" x="790" y="290" text-anchor="middle" fill="#525252" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="10" font-weight="500">external</text>

  <circle cx="36" cy="364" r="5" fill="#1D4ED8"/>
  <text class="oi-legend" x="48" y="368" fill="#525252" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="11" font-weight="500">sync request/response</text>
  <circle cx="210" cy="364" r="5" fill="#B45309"/>
  <text class="oi-legend" x="222" y="368" fill="#525252" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="11" font-weight="500">async event/stream</text>
  <circle cx="384" cy="364" r="5" fill="#047857"/>
  <text class="oi-legend" x="396" y="368" fill="#525252" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="11" font-weight="500">storage/persistence</text>
  <circle cx="560" cy="364" r="5" fill="#6D28D9"/>
  <text class="oi-legend" x="572" y="368" fill="#525252" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="11" font-weight="500">external integration</text>
</svg>
```
