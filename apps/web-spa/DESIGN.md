---
world: console
direction: Precision Carbon & Slate-White (Microservice Control Plane)
mode: operate
genre: modern-minimal
---

# Sinergi ERP Design System

## 1. Visual World & Intent
- **Surface Posture:** Restrained (`console: carbon` / `slate-white`). Engineered as a microservice control plane for multi-entity finance and operations.
- **Surfaces (Crisp Neutral Steps):**
  - Light mode: cool slate-white canvas (`oklch(97.6% 0.002 260)`), matte chrome (`oklch(95.6% 0.003 260)`), pure surface panels (`oklch(99.6% 0.001 260)`), and flush table/header wells (`--erp-surface-alt`, `--erp-surface-muted`).
  - Dark mode (`html.dark`): deep carbon control plane (`oklch(12.2% 0.006 260)` canvas, `oklch(10.5% 0.005 260)` chrome, `oklch(15.2% 0.007 260)` surface) with zero `#000`/`#fff` literals and zero background glow washes.
- **Separation:** 1px structural hairlines (`--erp-border`, `--erp-border-subtle`) and flush header strips (`bg-surface-alt border-b border-border`) instead of drop shadows on cards (`--shadow-card: none`).

## 2. Typography
- **Primary UI & Display:** `IBM Plex Sans` (`400`, `500`, `600`) via `--font-display`. Headings use sentence case, `font-semibold`, `-0.02em` tracking, and `text-wrap: balance`.
- **Service IDs & Numeric Data:** `JetBrains Mono` (`400`, `500`) via `--font-outlier` / `.font-money` with `tabular-nums slashed-zero` for `GW-000` / `SVC-*` identifiers, monetary totals, exchange rates, timestamps, and IDs.
- **Labels & Table Heads:** Body sans at `12px` (`text-xs`), sentence case, untracked.

## 3. Color Semantics (OKLCH)
- **Button Hierarchy:** Primary uses Architectural Obsidian (`--erp-accent` / `--erp-accent-ink`), Secondary/Outline uses hairline neutral surfaces, Danger-Soft uses desaturated rose tint (`--erp-bad-soft` / `--erp-bad`), and final Danger/Success solid buttons use `--erp-bad-solid` / `--erp-ok-solid` with `--erp-solid-ink` ($\ge 4.5:1$ contrast).
- **6-Role Status Stamps:** Neutral (`surface-muted`), Success (`ok`), Warning (`warn`), Danger (`bad`), Info (`info`), and System/Issued (`sys`) — desaturated background tints with crisp borders and `3px` corners.
- **Pop-up Notifications:** Inverted Dark Toast (`--erp-toast-bg` / `--erp-toast-border` / `--erp-toast-ink`) with semantic hue strictly on the 16px status icon (`--erp-toast-ok`, `--erp-toast-warn`, `--erp-toast-bad`, `--erp-toast-info`), zero `richColors` fills.

## 4. Microservice Topology, Geometry & Responsiveness
- **Geometry:** Sharp `4px` (`rounded`) on buttons, inputs, selects, tabs, and nav rows; `3px` (`rounded-[3px]`) on status stamps; `6px` (`rounded-md`) on panels, tables, dialogs, drawers, and toasts.
- **Shell & Breakpoints:** `48px` (`h-12`) sticky control bar, `236px` (`w-[236px]`) / `56px` (`w-14`) collapsible sidebar with `SVC-*` service codes, fluid `max-w-[1600px]` operational grid (`xl:grid-cols-12`), horizontally scrollable live service-mesh bar (`no-scrollbar`) on mobile/tablet, and `56px` (`h-14`) bottom navigation on phones.
- **Fixed-Point Financial Precision:** All monetary arithmetic and formatting flow through `src/lib/decimal.ts`.
