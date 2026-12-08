# Halcyon v3 Minimal — Design System

> **Direction:** Glazed white porcelain & frosted glacier-blue glass resting on warm oat-linen hardcover paper and airy ivory cotton spreads. Zero green, zero harsh pure black, progressive disclosure via slide-over frosted drawers.

## 1. Two-Column Hardcover Folio Spread (`1280 × 800`)

- **Left Folio Spine (`392px`)**: Warm oat-linen hardcover paper (`#E2DFD7 → #DFDCD4 → #DBD7CE`) with a centered misty glacier-blue halo (`rgba(124,168,244,0.12)`) and 2.5% tactile cotton fiber micro-grain (`shaders/folio_bg.kage`). Holds the serif `Halcyon` wordmark, a seamlessly radial-feathered porcelain/glass still-life sculpture (`shaders/folio_art.kage`), and a contextual quiet footer.
- **Right Editorial Page**: Ivory cotton paper (`#F2EFE9`) kissed with upper-right glacial mist (`rgba(110,156,238,0.15)`) and lower-left warm dawn glow (`rgba(214,178,134,0.095)`), rendered in Metal (`shaders/page_bg.kage`).

## 2. Color Tokens (`tokens.go`)

| Token | Value | Role |
| :--- | :--- | :--- |
| `colFolio` | `#DFDCD4` | Left folio oat-linen paper |
| `colPage` | `#F2EFE9` | Right editorial ivory cotton paper |
| `colGlass` | `rgba(252,250,246,0.74)` | Frosted glass cards & floating capsule nav |
| `colGlassStrong` | `rgba(254,253,250,0.94)` | Right slide-over frosted drawers |
| `ink1` | `#373B44` | Primary slate-charcoal ink (never `#000`) |
| `ink2` | `#666B76` | Secondary body ink |
| `ink3` | `#9297A2` | Labels, timestamps, axis ticks |
| `ink4` | `#B8BCC5` | Faint dividers & separators |
| `colCobalt` | `#4A78D4` | Primary misty cobalt accent & data voice |
| `colAccentTop → Bot` | `#5482DE → #4673CE` | Glacier-blue frosted porcelain buttons |
| `colCobaltTint` | `rgba(74,120,212,0.13)` | Translucent ice-blue hydration capsules (`#3B64B8` ink) |
| `colAmber` | `#C08644` | 79 kg Phase-2 threshold marker only (Initial − 5 kg) |
| `colDanger` | `#CF4C43` | Coral red — strictly hidden unless safety red-line fires |

## 3. Typography & Hierarchy

- **Wordmark**: `New York, Iowan Old Style, Georgia, Songti SC`, `30pt`, Medium `500`.
- **UI & Figures**: `-apple-system, PingFang SC, Hiragino Sans GB`, tabular numerals (`tnum`), sculptural `500` Medium weight on hero figures (`38pt` Today KPI / `30pt` Sprint & Trends summary / `24pt` view titles) so numbers anchor desktop layouts with crisp hierarchy.

## 4. Progressive Disclosure, Balanced Density & Brand Share Poster

- **Golden Three-Tier Today Layout**: Top sculptural 4-KPI row (`38pt`) → middle equal-height dual frosted cards (`今日节律` & `周X课表`) → lower full-width `本周七日印记` graphical bar/dot card → quiet bottom status strip.
- **Floating Pill Navigation**: Centered 4-tab capsule (`今日 · 趋势 · 饮食 · 冲刺`) with spring-driven sliding pure-white active pill (`ui.Snappy`) and subtle 190–220ms view/artifact crossfade.
- **8 Slide-Over Frosted Drawers (`drawers.go`)**: Includes the `分享今日手账` (`⌘E`) collector poster drawer with live WYSIWYG preview, privacy weight-hiding toggle (default ON), native macOS PNG clipboard copy, and Desktop PNG export (`1200 × 1600`, 3:4 oat-linen cotton paper + feathered porcelain feather + glacier cobalt hero energy + Kubai Duotone check stamps).
- **Micro-Interactions**:
  - Smoothly interpolated calorie/protein/hydration progress tracks & numerals;
  - Hover-revealed secondary KPI averages on `今日`;
  - Interactive hover readout pill gliding smoothly across any day bar in `趋势`, plus smooth height morph when switching metrics (`步数 / 能量 / 距离 / 爬楼`);
  - Collapsible `每日明细` disclosure card with smooth 180° rotating chevron; hover-revealed `trash` delete controls on meal rows; spinning `sync` button with quiet status feedback.

## 5. Iconography — Animated Kubai Icons · Duotone (`icons.go`, `icons_anim.go`, `assets/icons/`)

- **Source**: Authentic **Kubai Icons · Duotone + unframed Line controls** (`https://icons.kubai.design`, v0.22.0), statically extracted via `scripts/extract-kubai-icons.mjs` into `assets/icons/*.svg` and embedded via `//go:embed` for 100% offline Retina vector rendering.
- **Per-Layer Native Animation (`AnimatedKubaiIcon`)**: Splits each Kubai SVG once at first use along `<g data-l="N">` boundaries (preserving `<defs>/<mask>` and viewBox transforms) into cached single-layer `*ui.SVG` sprites. Strictly event-triggered (hover entry, click/tab switch, or ultra-gentle red-line breathing on `shield-alert`); idle fast-path renders the composite SVG bit-identically with zero extra draw calls and zero residual drift at `t = 0 / 1`.
- **Native Multi-Tone Rendering**: Rendered through MyGo's `ui.Image(c, svg)` vector pipeline (never flattened to monochrome `ui.Icon`), with Kubai's `--kd-b` layer mapped to Halcyon's glacier-porcelain palette:
  - `toneSlate` (`#585D68` + `#4A78D4` @ 20% fill / `#8BAEE8` stroke): KPI micro-icons, rhythm, routine, drawer close.
  - `toneMuted` (`#868B96` + `#4A78D4` @ 16%): inactive capsule tabs, disclosure links (`info`, `square-arrow-up-right`, `circle-chevron-down`).
  - `toneCobalt` (`#4A78D4` + `#4A78D4` @ 24%): active capsule tab, active energy/hydration accents, hover states.
  - `toneDanger` (`#CF4C43` + `#CF4C43` @ 20%): safety red-line alert strip (`shield-alert`), red-line pill, low-sleep warning, hover delete.
  - `toneOnGlaze` (`#FBFBFD` + `#FFFFFF` @ 30%): leading icons on primary glacier-blue buttons.
