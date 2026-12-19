# TinadecUI — Multi-Framework UI Engineering Suite

**Last Updated:** 2026-12-20

TinadecUI provides the unified **Pure Monochrome Zinc** design system and component libraries across two runtimes in one repository:

- **`vue/`** (`@tinadec/ui`): Vue 3.6 (with Vapor SFC runtime) + TypeScript UI primitives, conversation primitives, and pure-TS UIE / Spatial Canvas engine.
- **`mygo/`** (`github.com/Tinadec/TinadecUI/mygo`): Pure Go (`CGO_ENABLED=0`) native UI component library built on `github.com/egoist/mygo`.

## Structure

```text
TinadecUI/
├── README.md        # Multi-framework overview
├── design.md        # Shared Pure Monochrome Zinc design specification
├── AGENTS.md
├── LICENSE
├── vue/             # @tinadec/ui (Vue 3.6 + TypeScript)
│   ├── package.json
│   ├── tsconfig.json
│   ├── vitest.config.ts
│   ├── .npmrc
│   ├── README.md
│   ├── src/
│   │   ├── index.ts
│   │   ├── engine/       # Pure-TS, DOM-free layout & spatial canvas engine
│   │   ├── components/   # Vue UI library (Uie*, Ui*, conversation primitives)
│   │   ├── lib/
│   │   ├── styles/
│   │   ├── assets/
│   │   └── types/
│   └── demo/             # Interactive gallery (Vite, port 5191)
└── mygo/            # github.com/Tinadec/TinadecUI/mygo (Pure Go)
    ├── go.mod
    ├── go.sum
    ├── README.md
    ├── *.go
    └── *_test.go
```

## Module boundary rules

### `vue/`
- **Engine core (`vue/src/engine/`) is pure TS and DOM-free.** Do not add Vue/DOM imports to the engine core.
- **Dependency direction is Components → Engine (one-way).**
- Keep `vue/.npmrc` (`legacy-peer-deps=true`) for `@lucide/vue` compatibility with Vue `3.6.0-rc.17`.
- Consumers importing from `TinadecUI` must point to `file:../TinadecUI/vue`.

### `mygo/`
- **Pure Go (`CGO_ENABLED=0`)** — depends only on `github.com/egoist/mygo` and the Go standard library. Never import business/app domain models into `mygo/`.
- All color, radius, height, typography, motion, and material values must flow through `Tokens`, `ApplyTheme`, and `design.md` constants.
- Keep `mygo/` API compatible with `github.com/Tinadec/TinadecUI/mygo` consumers (e.g., `MyAwesomeIwb`).

## Design sync

`design.md` is the shared cross-runtime design specification synced from `TinadecOffice` (`apps/desktop/src/styles.css` + `DESIGN.md` + `docs/uie-visual-layer-spec.md`). Update `vue/src/styles/tokens.css`, `mygo/tokens.go`, and `design.md` together whenever core tokens change.
