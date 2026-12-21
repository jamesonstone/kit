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
- `edges[].label` only when the edge meaning is not obvious from `flow`

Allowed `flow` values: `sync`, `async`, `storage`, `external`.
Allowed `direction` values: `forward`, `reverse`, `bidirectional`.
Allowed `kind` values: `client`, `service`, `worker`, `queue`, `store`, `external`, or a project term that maps to one of those roles.

Keep identifiers stable across edits. Diff the graph, then update the SVG to match it.

### Visual Grammar And Design Tokens

- Render a static inline SVG with an explicit `viewBox`. Set `width` and `height` to the viewBox size or omit them and let CSS size the SVG.
- Place every node and group at fixed coordinates from the graph. Do not use force-directed layout, physics, or random jitter.
- Draw component nodes as rounded rectangles (`rx` 8 to 12). Put the label inside the node. Keep labels short.
- Draw groups as subtle containers behind nodes. Use a quiet fill and a hairline stroke. Put the group label in the container, not on an edge.
- Draw connectors as orthogonal elbow `<path>` values or smooth cubic Bézier `<path>` values. End each directed edge with a clean arrowhead marker.
- Keep nodes and base connector strokes static. Animate only the flow overlay.
- Use crisp system or Inter-like typography. Body labels stay at 12 to 13 px. Group labels stay at 11 px.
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
- Optionally send a small packet dot along the same path with CSS `offset-path` or SVG `<animateMotion>`.
- Stagger `animation-delay` or `begin` by `phase` when the diagram shows request and response, or a multi-step sequence.
- Give every animated diagram a `@media (prefers-reduced-motion: reduce)` rule that stops dash motion, hides packets, and leaves the static arrows visible.
- If the renderer uses SMIL `<animateMotion>`, hide those packets under reduced motion. SMIL does not pause from that media query by itself.
- Do not animate node position, group size, or layout.

### Embedding

- Inline the SVG in HTML or Markdown that can host SVG. Do not replace the golden grammar with a screenshot unless the host cannot render SVG.
- Give the SVG `role="img"`, a `<title>`, and a `<desc>` that names the flow in text.
- Keep decorative packets out of the accessibility tree with `aria-hidden` when the host allows it.
- Scope CSS class names so two diagrams on one page do not clash.

## Anti-Patterns

- Drawing first and inventing the graph afterward.
- Force-directed, physics, or auto-layout diagrams that move between renders.
- Overlapping labels, connectors that run through node text, or arrows with no direction.
- Unverified components, stores, or vendors that the repository does not contain.
- Rainbow palettes, glow stacks, drop shadows, or motion on the nodes themselves.
- Animation with no reduced-motion rule.
- One diagram that tries to show every internal function of every service.
- A Mermaid or image export that drops the declarative graph and cannot be diffed.

## Verification

Before completing diagram work, verify:

- The declarative graph exists and every SVG node and edge maps to a graph id.
- Every node and edge is supported by repository evidence, or marked unknown or proposed.
- The SVG parses, has a `viewBox`, and uses fixed node coordinates.
- Nodes are rounded rectangles. Groups are subtle containers. Connectors are orthogonal or cubic paths with arrowheads.
- Flow colors match the token table or the project's documented palette, and a legend is present when needed.
- Base connectors and nodes stay static. Directional motion uses marching dashes, traveling packets, or both.
- Sequence phases, when used, stagger in the order of the graph.
- `prefers-reduced-motion: reduce` stops animation and leaves a readable static diagram.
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
    phase: 1
  - id: persist
    from: api
    to: store
    flow: storage
    direction: forward
    path: orthogonal
    phase: 2
  - id: publish
    from: api
    to: queue
    flow: async
    direction: forward
    path: orthogonal
    phase: 3
  - id: consume
    from: queue
    to: worker
    flow: async
    direction: forward
    path: orthogonal
    phase: 4
  - id: partner-call
    from: worker
    to: partner
    flow: external
    direction: forward
    path: cubic
    phase: 5
  - id: response
    from: api
    to: browser
    flow: sync
    direction: forward
    path: orthogonal
    phase: 6
```

Canonical golden example. This SVG is self-contained. Nodes stay static. Dashes march. Packets follow each path. Reduced-motion CSS pauses the motion.

```svg
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 920 400" width="920" height="400" role="img" aria-labelledby="golden-title golden-desc">
  <title id="golden-title">Order intake architecture with directional data flow</title>
  <desc id="golden-desc">A browser sends a synchronous request to an API. The API writes to Postgres, publishes to a queue, a worker consumes the event, and the worker calls a partner API. A staggered response returns to the browser.</desc>
  <style>
    .ad-canvas { fill: #FFFFFF; }
    .ad-group { fill: #F5F5F5; stroke: #D4D4D4; stroke-width: 1; }
    .ad-group-label { fill: #525252; font: 600 11px Inter, ui-sans-serif, system-ui, sans-serif; letter-spacing: 0.04em; }
    .ad-node { fill: #FFFFFF; stroke: #171717; stroke-width: 1.25; }
    .ad-node-label { fill: #171717; font: 600 13px Inter, ui-sans-serif, system-ui, sans-serif; }
    .ad-node-kind { fill: #525252; font: 500 10px Inter, ui-sans-serif, system-ui, sans-serif; }
    .ad-edge { fill: none; stroke-width: 2; stroke-linecap: round; stroke-linejoin: round; }
    .ad-edge-base { fill: none; stroke-width: 2; stroke-linecap: round; stroke-linejoin: round; opacity: 0.28; }
    .ad-flow { stroke-dasharray: 7 9; animation: ad-march 1.1s linear infinite; }
    .ad-sync { stroke: #1D4ED8; }
    .ad-async { stroke: #B45309; }
    .ad-storage { stroke: #047857; }
    .ad-external { stroke: #6D28D9; }
    .ad-packet { offset-rotate: 0deg; animation: ad-travel 2.2s linear infinite; }
    .ad-packet-sync { fill: #1D4ED8; }
    .ad-packet-async { fill: #B45309; }
    .ad-packet-storage { fill: #047857; }
    .ad-packet-external { fill: #6D28D9; }
    .ad-legend { fill: #525252; font: 500 11px Inter, ui-sans-serif, system-ui, sans-serif; }
    @keyframes ad-march { to { stroke-dashoffset: -16; } }
    @keyframes ad-travel { from { offset-distance: 0%; } to { offset-distance: 100%; } }
    @media (prefers-reduced-motion: reduce) {
      .ad-flow { animation: none; stroke-dasharray: none; }
      .ad-packet { display: none; animation: none; }
    }
  </style>
  <defs>
    <marker id="ad-arrow-sync" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
      <path d="M 0 0 L 10 5 L 0 10 z" fill="#1D4ED8"/>
    </marker>
    <marker id="ad-arrow-async" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
      <path d="M 0 0 L 10 5 L 0 10 z" fill="#B45309"/>
    </marker>
    <marker id="ad-arrow-storage" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
      <path d="M 0 0 L 10 5 L 0 10 z" fill="#047857"/>
    </marker>
    <marker id="ad-arrow-external" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
      <path d="M 0 0 L 10 5 L 0 10 z" fill="#6D28D9"/>
    </marker>
  </defs>
  <rect class="ad-canvas" x="0" y="0" width="920" height="400"/>
  <rect class="ad-group" x="20" y="20" width="190" height="320" rx="12"/>
  <text class="ad-group-label" x="36" y="42">CLIENT</text>
  <rect class="ad-group" x="230" y="20" width="430" height="320" rx="12"/>
  <text class="ad-group-label" x="246" y="42">APPLICATION</text>
  <rect class="ad-group" x="680" y="20" width="220" height="320" rx="12"/>
  <text class="ad-group-label" x="696" y="42">DATA AND PARTNERS</text>

  <path class="ad-edge-base ad-sync" d="M 185 184 H 214 V 90 H 255"/>
  <path class="ad-edge ad-flow ad-sync" d="M 185 184 H 214 V 90 H 255" marker-end="url(#ad-arrow-sync)"/>
  <circle class="ad-packet ad-packet-sync" r="4" aria-hidden="true" style="offset-path: path('M 185 184 H 214 V 90 H 255')"/>

  <path class="ad-edge-base ad-sync" d="M 255 106 H 222 V 212 H 185"/>
  <path class="ad-edge ad-flow ad-sync" d="M 255 106 H 222 V 212 H 185" marker-end="url(#ad-arrow-sync)" style="animation-delay: 1.75s"/>
  <circle class="ad-packet ad-packet-sync" r="4" aria-hidden="true" style="offset-path: path('M 255 106 H 222 V 212 H 185'); animation-delay: 1.75s"/>

  <path class="ad-edge-base ad-storage" d="M 405 98 H 715"/>
  <path class="ad-edge ad-flow ad-storage" d="M 405 98 H 715" marker-end="url(#ad-arrow-storage)" style="animation-delay: 0.35s"/>
  <circle class="ad-packet ad-packet-storage" r="4" aria-hidden="true" style="offset-path: path('M 405 98 H 715'); animation-delay: 0.35s"/>

  <path class="ad-edge-base ad-async" d="M 330 126 V 188 H 530 V 250"/>
  <path class="ad-edge ad-flow ad-async" d="M 330 126 V 188 H 530 V 250" marker-end="url(#ad-arrow-async)" style="animation-delay: 0.7s"/>
  <circle class="ad-packet ad-packet-async" r="4" aria-hidden="true" style="offset-path: path('M 330 126 V 188 H 530 V 250'); animation-delay: 0.7s"/>

  <path class="ad-edge-base ad-async" d="M 455 278 H 405"/>
  <path class="ad-edge ad-flow ad-async" d="M 455 278 H 405" marker-end="url(#ad-arrow-async)" style="animation-delay: 1.05s"/>
  <circle class="ad-packet ad-packet-async" r="4" aria-hidden="true" style="offset-path: path('M 455 278 H 405'); animation-delay: 1.05s"/>

  <path class="ad-edge-base ad-external" d="M 330 306 C 330 328, 790 328, 790 306"/>
  <path class="ad-edge ad-flow ad-external" d="M 330 306 C 330 328, 790 328, 790 306" marker-end="url(#ad-arrow-external)" style="animation-delay: 1.4s"/>
  <circle class="ad-packet ad-packet-external" r="4" aria-hidden="true" style="offset-path: path('M 330 306 C 330 328, 790 328, 790 306'); animation-delay: 1.4s"/>

  <rect class="ad-node" x="45" y="168" width="140" height="56" rx="10"/>
  <text class="ad-node-label" x="115" y="192" text-anchor="middle">Browser</text>
  <text class="ad-node-kind" x="115" y="208" text-anchor="middle">client</text>

  <rect class="ad-node" x="255" y="70" width="150" height="56" rx="10"/>
  <text class="ad-node-label" x="330" y="94" text-anchor="middle">Orders API</text>
  <text class="ad-node-kind" x="330" y="110" text-anchor="middle">service</text>

  <rect class="ad-node" x="255" y="250" width="150" height="56" rx="10"/>
  <text class="ad-node-label" x="330" y="274" text-anchor="middle">Fulfillment</text>
  <text class="ad-node-kind" x="330" y="290" text-anchor="middle">worker</text>

  <rect class="ad-node" x="455" y="250" width="150" height="56" rx="10"/>
  <text class="ad-node-label" x="530" y="274" text-anchor="middle">Order events</text>
  <text class="ad-node-kind" x="530" y="290" text-anchor="middle">queue</text>

  <rect class="ad-node" x="715" y="70" width="150" height="56" rx="10"/>
  <text class="ad-node-label" x="790" y="94" text-anchor="middle">Postgres</text>
  <text class="ad-node-kind" x="790" y="110" text-anchor="middle">store</text>

  <rect class="ad-node" x="715" y="250" width="150" height="56" rx="10"/>
  <text class="ad-node-label" x="790" y="274" text-anchor="middle">Partner API</text>
  <text class="ad-node-kind" x="790" y="290" text-anchor="middle">external</text>

  <circle cx="36" cy="364" r="5" fill="#1D4ED8"/>
  <text class="ad-legend" x="48" y="368">sync request/response</text>
  <circle cx="210" cy="364" r="5" fill="#B45309"/>
  <text class="ad-legend" x="222" y="368">async event/stream</text>
  <circle cx="384" cy="364" r="5" fill="#047857"/>
  <text class="ad-legend" x="396" y="368">storage/persistence</text>
  <circle cx="560" cy="364" r="5" fill="#6D28D9"/>
  <text class="ad-legend" x="572" y="368">external integration</text>
</svg>
```
