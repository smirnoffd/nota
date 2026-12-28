# Nota — контекст для coding-агента

## 1. Что такое проект

Nota — MVP базы знаний и документов: вложенные папки и страницы, rich-text редактор, поиск, загрузка документов, экспорт и общий доступ по UUID-ссылкам.

Видимый бренд — **Nota**. Имя Go-модуля и frontend-пакета остаётся `nota-mvp` / `nota-mvp-web`; это технические имена, а не старый бренд.

Приложение состоит из двух частей:

- Go backend: HTTP API, SQLite, миграции, импорт и экспорт документов.
- React SPA: workspace, Tiptap editor, папки, диалоги и публичный просмотр общего доступа.

В production frontend собирается в `web/dist`, встраивается в Go-бинарник через `go:embed` и раздаётся тем же сервером. Отдельный frontend-сервер для production не нужен.

## 2. Стек

| Слой | Технологии |
|---|---|
| Backend | Go 1.24.1, `net/http`, `database/sql` |
| База данных | SQLite через `modernc.org/sqlite`; сборка без CGO |
| Поиск | SQLite FTS5 с триггерами обновления |
| Frontend | React 18.3.1, TypeScript 5.7.3, Vite 6.1.0 |
| Редактор | Tiptap 2.x / ProseMirror, StarterKit, Table, TaskList, TextAlign, Underline, Placeholder |
| Стили | Tailwind CSS 3.4.17, PostCSS, Autoprefixer |
| Иконки | `lucide-react` |
| PDF | `github.com/signintech/gopdf` + embedded Noto Sans / Noto Sans Mono |
| Импорт PDF | `github.com/ledongthuc/pdf` |
| Markdown/HTML | `github.com/yuin/goldmark` + `golang.org/x/net/html` |
| DOCX | собственная генерация OOXML через `archive/zip` и `encoding/xml` |
| Docker | Node 22 Alpine для frontend, Go 1.24 Alpine для backend, Alpine runtime |

TypeScript настроен строго: `strict`, `noUnusedLocals`, `noUnusedParameters`, `noEmit`.

## 3. Архитектура и поток данных

```text
Browser SPA
  │
  ├── /api/*  → Go net/http handlers → SQLite
  └── /s/{uuid} → same SPA, SharedView → public share API

Production static files:
web/dist (embedded with go:embed) → spaHandler()
```

- Приватные API require session cookie `nota_session`.
- Публичные `/api/public/shares/...` intentionally work without login cookie; access is controlled by the share token and scope.
- `web/vite.config.ts` proxies `/api` to `http://localhost:8080` during Vite development.
- Editor content is canonical **Tiptap JSON**, not Markdown. It is stored in `pages.content` as JSON text.
- `pages.content_text` contains extracted text for FTS5 search.
- Editor autosaves through `PATCH /api/pages/{id}` after a 1-second debounce; shared write mode uses the corresponding public PATCH endpoint.

## 4. Структура репозитория

```text
nota-mvp/
├── main.go                 # server startup, embedded assets, migration runner
├── db.go                   # models, default content, JSON helpers, initial admin
├── auth.go                 # routes, sessions, auth middleware, security headers
├── pages.go                # page/folder CRUD, moving, search, page loading
├── shares.go               # UUID shares, scoped public read/write APIs
├── assets.go               # uploaded assets and folder icon/cover validation
├── import.go               # DOCX/PDF/MD/HTML import and shared import model
├── markdown.go             # Goldmark Markdown → HTML → Tiptap JSON conversion
├── export.go               # export endpoint and Markdown serializer
├── export_pdf.go           # PDF generation with gopdf and embedded fonts
├── export_docx.go          # DOCX/OOXML generation
├── static.go               # embedded SPA and fallback to index.html
├── migrations/
│   ├── 001_init.sql        # users, sessions, pages, FTS5 and triggers
│   ├── 002_folders.sql     # is_folder
│   ├── 003_folder_assets.sql # folder assets and assets table
│   └── 004_shares.sql      # shares table
├── assets/                 # embedded Noto TTF fonts and licenses
├── web/
│   ├── src/
│   │   ├── main.tsx        # React entry point
│   │   ├── App.tsx         # workspace state, navigation, login and dialogs
│   │   ├── api.ts          # fetch wrapper and API client; credentials: include
│   │   ├── types.ts        # shared frontend types and empty Tiptap document
│   │   ├── tableFormatting.ts # Tiptap table extensions and conditional formatting
│   │   ├── index.css       # Tailwind and ProseMirror styles
│   │   └── components/
│   │       ├── Editor.tsx  # Tiptap editor, toolbar, table menu, autosave
│   │       ├── CellFormattingModal.tsx # cell colors and conditional rules
│   │       ├── Sidebar.tsx # workspace navigation
│   │       ├── FolderView.tsx # folder contents
│   │       ├── FolderIcon.tsx / FolderCover.tsx / GeneratedIcon.tsx
│   │       ├── SharedView.tsx # public shared folder/page viewer/editor
│   │       ├── ShareModal.tsx # create/copy/revoke share links
│   │       ├── ImportModal.tsx / ExportModal.tsx
│   │       ├── AssetPickerModal.tsx # folder icon/cover picker
│   │       ├── SearchModal.tsx
│   │       └── Logo.tsx
│   ├── public/favicon.svg
│   ├── index.html
│   ├── package.json / package-lock.json
│   ├── vite.config.ts
│   ├── tsconfig.json
│   ├── tailwind.config.js
│   └── postcss.config.js
├── Dockerfile
├── .dockerignore
└── .gitignore
```

Не редактируйте как source files:

- `web/node_modules/`
- `web/dist/`
- `data/`
- `nota`, `nota.exe` and SQLite `*.db*` files

`web/dist` is generated, but it must exist before building the Go binary because of `go:embed`.

## 5. Backend API

Routes are registered in `auth.go`.

### Auth

- `POST /api/auth/login`
- `POST /api/auth/logout`
- `GET /api/auth/me`

Login uses bcrypt password comparison and creates a random session token. The cookie is HTTP-only and SameSite=Lax; `Secure` is enabled when `COOKIE_SECURE=true`.

On an empty database, `ensureAdmin` creates the local initial user `admin` with password `admin123`. This is a local MVP default, not a production secret-management strategy.

### Private pages and workspace

- `GET /api/pages`
- `POST /api/pages`
- `GET /api/pages/{id}`
- `PATCH /api/pages/{id}`
- `DELETE /api/pages/{id}`
- `GET /api/search?q=...`
- `POST /api/import`
- `GET /api/pages/{id}/export?format=docx|pdf|md`
- `POST /api/assets`
- `GET /api/assets/{id}`

Page/folder creation uses `title`, optional `parent_id`, `is_folder`, and folder asset fields. Page content is a Tiptap JSON object with root `type: "doc"`.

Folders cannot be exported; export is for pages only.

### Shares

- `POST /api/pages/{id}/share`
- `GET /api/pages/{id}/shares`
- `DELETE /api/shares/{token}`
- `GET /api/public/shares/{token}`
- `GET /api/public/shares/{token}/pages/{id}`
- `PATCH /api/public/shares/{token}/pages/{id}`
- `POST /api/public/shares/{token}/pages`

Share permissions are `read` or `write`.

### Public share scope — critical invariant

- A share attached to a page exposes only that page.
- A share attached to a folder exposes that folder and all recursive descendants.
- Parents, siblings and unrelated pages must not leak through public APIs.
- Every public page read/update and every shared create must call the scope check.
- `write` permits editing title/content/folder assets and creating children inside a shared folder.
- Moving pages through a share is explicitly forbidden (`moving pages is not allowed through a share`).
- Public share routes are intentionally outside `withAuth`; do not accidentally wrap them in login middleware.

## 6. Database and migrations

Main tables:

- `users`: `id`, `username`, `password_hash`, `created_at`.
- `sessions`: `token`, `user_id`, `expires_at`.
- `pages`: self-referencing `parent_id`, `title`, `content`, `content_text`, `updated_at`, `is_folder`, `icon_type`, `icon_value`, `cover_type`, `cover_value`.
- `pages_fts`: FTS5 virtual table over title and content text, maintained by insert/update/delete triggers.
- `assets`: uploaded icon/cover blobs with `kind`, `mime_type`, `filename`, `data`.
- `shares`: `token`, `page_id`, `permission`, `created_at`.

`main.go` embeds `migrations/*.sql` and applies each migration once in a transaction, recording it in `schema_migrations`.

For schema changes, add a new numbered migration file rather than modifying an already applied migration. Keep SQL queries parameterized; do not interpolate user-controlled values into SQL strings.

## 7. Frontend conventions

- Functional React components and hooks; no class components.
- TypeScript strict mode; remove unused imports/variables because the compiler treats them as errors.
- Styling is primarily Tailwind utility classes. Shared colors/shadows are defined in `web/tailwind.config.js` (`ink`, `muted`, `line`, `canvas`, `shadow-modal`).
- Icons come from `lucide-react`.
- UI text is Russian; keep labels and error messages consistent with existing components.
- `api.ts` is the single frontend API client. Keep it, `types.ts`, Go request structs and Go response structs in sync when changing an endpoint.
- `Editor.tsx` owns Tiptap extensions, toolbar state and autosave. `tableFormatting.ts` owns table-specific attributes and conditional formatting.
- The workspace uses `h-screen`/`min-h-0` layout patterns; preserve scroll behavior when changing layout.

### Modal positioning rule

A `fixed inset-0` modal inside a `sticky`, `backdrop-blur`, `transform` or similar ancestor can be positioned relative to that ancestor instead of the viewport. Render such a modal with:

```tsx
createPortal(<Modal />, document.body)
```

`CellFormattingModal.tsx` already uses this pattern. Use it for new modals rendered inside the editor toolbar or another transformed/sticky container.

## 8. Tables and conditional formatting

`web/src/tableFormatting.ts` extends Tiptap table nodes with:

- Table attrs: `conditionalRules`, `defaultCellColor`.
- Cell attrs: `cellColor`, `conditionalColor`, `defaultColor`.
- Resizable tables.
- Supported rule operators: `equals`, `notEquals`, `contains`, `greater`, `less`.
- Preset colors and gradients; custom HEX/RGBA/HSL/gradient values are supported by the UI.

Rendering priority is:

1. first matching conditional rule color;
2. manual cell color;
3. table default cell color;
4. no explicit background.

When updating node positions, preserve the absolute-position calculation `pos + 1 + cellPos` in `applyConditionalFormatting`. Using a relative position caused ProseMirror `RangeError: No node at given position` previously.

The editor has a `formattingRef` guard to prevent recursive updates while conditional colors are applied. Preserve that guard when changing editor update logic.

## 9. Import/export constraints

### Import

Supported extensions: `.docx`, `.pdf`, `.md`, `.markdown`, `.html`, `.htm`.

- Import limit: 25 MB.
- Empty files are rejected before the request in the import modal; the backend returns `document file is empty`.
- DOCX `word/document.xml` limit: 15 MB uncompressed.
- JSON request bodies use a 1 MB limit through `readJSON`.
- Uploaded assets have a 10 MB limit in `assets.go`.

Markdown and HTML are parsed through Goldmark and converted to the same `importDoc`/Tiptap-shaped model used by other importers. Goldmark's `extension.Table` is enabled so Markdown tables become Tiptap `table` nodes instead of plain paragraphs.

### Markdown export

Markdown does not have a universal native text-alignment property. The implementation intentionally emits HTML such as `<p align="center">` / `<h2 align="right">` and reads `align` or `text-align` on import. Preserve this behavior instead of assuming pure Markdown can represent alignment.

### PDF export

- Fonts are embedded from `assets/*.ttf`; do not replace them with system-dependent font paths.
- Avoid passing empty strings to gopdf wrapping/text APIs; blank lines need explicit vertical advancement.
- Tables need measured cell widths, wrapping and borders.
- Code blocks use Noto Sans Mono and a background rectangle.
- Text baseline is currently `writer.y + size * 1.2`; changing vertical metrics can reintroduce overlap after tables/code blocks.

### DOCX export

DOCX is generated manually as OOXML ZIP/XML, not through an external office suite. Preserve:

- `w:tblGrid` and fixed layout;
- per-cell `w:tcW` and `w:vAlign`;
- XML escaping;
- empty-cell handling;
- first-row/header formatting.

## 10. Development rules for agents

1. Read the relevant backend and frontend files before editing; keep changes scoped to the requested behavior.
2. Preserve the existing style: single quotes, no semicolons in TS/TSX, two-space indentation, functional components and Tailwind classes.
3. Keep API client, TypeScript types and Go JSON models consistent.
4. Use parameterized SQLite queries and preserve authorization/scope checks on every public share operation.
5. Treat Tiptap JSON as the canonical document format. Preserve node `attrs`, `marks`, table attributes and existing content when implementing import/export or editor changes.
6. Build frontend before rebuilding the Go binary; otherwise the embedded `web/dist` can be stale.
7. Use a portal for fixed modals inside sticky/transformed containers.
8. Do not edit generated `dist`, `node_modules`, database or binary files.
9. Preserve security headers in `auth.go`, HTTP-only session cookies and the distinction between private and public share routes.
10. Do not commit secrets, session tokens, database files or local credentials beyond the existing local MVP bootstrap behavior.

## 11. Commands and verification

Run from `/home/smirnovdm/nota-mvp` unless noted otherwise.

### Frontend

```bash
npm --prefix web ci
npm --prefix web run dev       # Vite on port 5173; proxies /api to localhost:8080
npm --prefix web run build     # tsc --noEmit && vite build
npm --prefix web run preview
```

### Backend

```bash
CGO_ENABLED=0 go build -o nota .
go run .                       # default ADDR=0.0.0.0:8080, DB_PATH=data/nota.db
go vet ./...                   # recommended additional static check
```

Useful environment variables:

- `ADDR` — listen address, default `0.0.0.0:8080`.
- `DB_PATH` — SQLite path, default `data/nota.db`.
- `COOKIE_SECURE=true` — add `Secure` to the session cookie.

Example isolated local run:

```bash
DB_PATH=/tmp/nota-dev.db ADDR=127.0.0.1:8081 ./nota
```

### Docker

The multi-stage `Dockerfile` builds frontend and backend, then runs as non-root user `nota` with:

```text
ADDR=0.0.0.0:8080
DB_PATH=/data/nota.db
```

`/data` is a volume.

### Tests and lint

There is currently no project test suite and no `npm test`, `npm run lint` or standalone `npm run typecheck` script. Type checking is part of `npm --prefix web run build`.

For changes, run the available build/check commands and perform focused manual verification: browser editor behavior, API requests, share isolation, and generated PDF/DOCX/MD files where those areas changed.
