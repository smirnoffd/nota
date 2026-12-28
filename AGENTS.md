# Nota — контекст для coding-агента

## 1. Что такое проект

Nota — MVP базы знаний и документов: вложенные папки и страницы, rich-text редактор, поиск, импорт документов, экспорт и общий доступ по UUID-ссылкам.

Видимый бренд — **Nota**. Технические имена Go-модуля и frontend-пакета — `nota-mvp` и `nota-mvp-web`.

Приложение состоит из двух частей:

- `backend/`: Go HTTP API, SQLite, миграции, импорт и экспорт документов.
- `frontend/`: React SPA с workspace, Tiptap editor, папками и диалогами.

В production frontend собирается в `backend/web/dist`, встраивается в Go-бинарник через `go:embed` и раздаётся тем же сервером. Отдельный frontend-сервер для production не нужен.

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
| PDF | `github.com/signintech/gopdf` + embedded Inter / Noto Sans Mono |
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
backend/web/dist (embedded with go:embed) → spaHandler()
```

- Приватные API require session cookie `nota_session`.
- Публичные `/api/public/shares/...` intentionally work without login cookie; access is controlled by the share token and scope.
- `frontend/vite.config.ts` proxies `/api` to `http://localhost:8080` during Vite development.
- Editor content is canonical **Tiptap JSON**, not Markdown. It is stored in `pages.content` as JSON text.
- `pages.content_text` contains extracted text for FTS5 search.
- Editor autosaves through `PATCH /api/pages/{id}` after a 1-second debounce; shared write mode uses the corresponding public PATCH endpoint.

## 4. Структура репозитория

```text
nota-mvp/
├── backend/
│   ├── main.go                 # server startup, embedded assets, migration runner
│   ├── db.go                   # models, default content, JSON helpers, initial admin
│   ├── auth.go                 # routes, sessions, auth middleware, security headers
│   ├── content.go              # recursive Tiptap and color validation
│   ├── logging.go              # structured file/stdout logging
│   ├── ratelimit.go            # login rate limiting
│   ├── pages.go                # page/folder CRUD, moving, search, page loading
│   ├── shares.go               # UUID shares, scoped public read/write APIs
│   ├── assets.go               # uploaded assets and folder icon/cover validation
│   ├── import.go               # DOCX/PDF/MD/HTML import and shared import model
│   ├── markdown.go             # Goldmark Markdown → HTML → Tiptap JSON conversion
│   ├── export.go               # export endpoint and Markdown serializer
│   ├── export_pdf.go           # PDF generation with gopdf and embedded fonts
│   ├── export_docx.go          # DOCX/OOXML generation
│   ├── static.go               # embedded SPA and fallback to index.html
│   ├── go.mod / go.sum
│   ├── migrations/
│   │   ├── 001_init.sql
│   │   ├── 002_folders.sql
│   │   ├── 003_folder_assets.sql
│   │   ├── 004_shares.sql
│   │   └── 005_trash.sql
│   ├── assets/                 # embedded Inter and Noto TTF fonts and licenses
│   └── web/dist/               # generated frontend bundle; do not edit
├── frontend/
│   ├── src/
│   │   ├── main.tsx            # React entry point
│   │   ├── App.tsx             # workspace state, navigation, login and dialogs
│   │   ├── api.ts              # fetch wrapper and API client
│   │   ├── types.ts            # shared frontend types
│   │   ├── tableFormatting.ts  # Tiptap table extensions and conditional formatting
│   │   ├── index.css           # Tailwind and ProseMirror styles
│   │   └── components/
│   │       ├── Editor.tsx
│   │       ├── CellFormattingModal.tsx
│   │       ├── Sidebar.tsx
│   │       ├── FolderView.tsx
│   │       ├── SharedView.tsx
│   │       ├── ShareModal.tsx
│   │       ├── ImportModal.tsx / ExportModal.tsx
│   │       ├── AssetPickerModal.tsx
│   │       ├── SearchModal.tsx
│   │       └── other folder/asset components
│   ├── public/                # favicon, PWA manifest, service worker and icons
│   ├── index.html
│   ├── package.json / package-lock.json
│   ├── vite.config.ts
│   ├── tsconfig.json
│   ├── tailwind.config.js
│   └── postcss.config.js
├── Dockerfile
├── docker-compose.yml
├── deploy/nginx.conf           # example for publication server, not local nginx
├── .env.example
├── README.md
├── AGENTS.md
├── .dockerignore
└── .gitignore
```

Не редактируйте как source files:

- `frontend/node_modules/`
- `frontend/dist/`
- `backend/web/dist/`
- `data/`
- `backend/nota`, `nota`, `*.exe` and SQLite `*.db*` files

`backend/web/dist` is generated by Vite and must exist before building the Go binary because of `go:embed`.

## 5. Backend API

Routes are registered in `backend/auth.go`.

### Auth

- `POST /api/auth/login`
- `POST /api/auth/logout`
- `GET /api/auth/me`

Login uses bcrypt password comparison and creates a random session token. The cookie is HTTP-only and SameSite=Strict; `Secure` is enabled when `COOKIE_SECURE=true`.

`ensureAdmin` requires `NOTA_ADMIN_PASSWORD` (12–72 bytes) when creating the first user or rotating a legacy default password. It never logs the password. `ALLOWED_ORIGIN` can pin the exact origin accepted by CSRF middleware; otherwise Origin host is compared with Host.

### Private pages and workspace

- `GET /api/pages`
- `POST /api/pages`
- `GET /api/pages/{id}`
- `PATCH /api/pages/{id}`
- `POST /api/pages/{id}/copy`
- `DELETE /api/pages/{id}` — moves the page and its active descendants to trash
- `GET /api/trash`
- `POST /api/trash/{id}/restore`
- `DELETE /api/trash/{id}` — permanently deletes a trashed root and its contents
- `GET /api/search?q=...`
- `POST /api/import`
- `GET /api/pages/{id}/export?format=docx|pdf|md`
- `POST /api/assets`
- `GET /api/assets/{id}`

Page/folder creation uses `title`, optional `parent_id`, `is_folder`, and folder asset fields. Page content is a Tiptap JSON object with root `type: "doc"`.

Trash uses `pages.deleted_at`. Deleting a folder marks its active subtree with the same timestamp so restore can bring back the whole subtree while leaving previously trashed children trashed. Trashed pages are excluded from workspace lists, search and public share scope. Copy duplicates the active subtree but does not duplicate shares.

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

`backend/main.go` embeds `migrations/*.sql` and applies each migration once in a transaction, recording it in `schema_migrations`.

For schema changes, add a new numbered migration file rather than modifying an already applied migration. Keep SQL queries parameterized; do not interpolate user-controlled values into SQL strings.

## 7. Frontend conventions

- Functional React components and hooks; no class components.
- TypeScript strict mode; remove unused imports/variables because the compiler treats them as errors.
- Styling is primarily Tailwind utility classes. Shared colors/shadows are defined in `frontend/tailwind.config.js`.
- Icons come from `lucide-react`.
- UI text is Russian; keep labels and error messages consistent with existing components.
- `frontend/src/api.ts` is the frontend API client. Keep it, `types.ts`, Go request structs and Go response structs in sync when changing an endpoint.
- `Editor.tsx` owns Tiptap extensions, toolbar state and autosave. `tableFormatting.ts` owns table-specific attributes and conditional formatting.

### Modal positioning rule

A `fixed inset-0` modal inside a `sticky`, `backdrop-blur`, `transform` or similar ancestor can be positioned relative to that ancestor instead of the viewport. Render such a modal with:

```tsx
createPortal(<Modal />, document.body)
```

`CellFormattingModal.tsx` already uses this pattern. Use it for new modals rendered inside the editor toolbar or another transformed/sticky container.

### Mobile and PWA

The workspace and shared viewer use a mobile drawer below `md`, `100dvh` for the app height and safe-area padding for iOS. Touch targets are at least 44 px on small screens. Mobile text inputs use 16 px to avoid iOS focus zoom; title inputs keep their larger size through `.title-input`.

`frontend/public/manifest.webmanifest`, `sw.js` and PNG icons provide home-screen installation. `main.tsx` registers the service worker only in production builds. The worker caches the static shell but never caches `/api/` requests or session data. iOS installation is Safari → Share → Add to Home Screen; HTTPS is required outside localhost.

## 8. Tables and conditional formatting

`frontend/src/tableFormatting.ts` extends Tiptap table nodes with:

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
- Uploaded assets have a 10 MB limit in `backend/assets.go`.

Markdown and HTML are parsed through Goldmark and converted to the same `importDoc`/Tiptap-shaped model used by other importers. Goldmark's `extension.Table` is enabled so Markdown tables become Tiptap `table` nodes instead of plain paragraphs.

### Markdown export

Markdown does not have a universal native text-alignment property. The implementation intentionally emits HTML such as `<p align="center">` / `<h2 align="right">` and reads `align` or `text-align` on import. Preserve this behavior instead of assuming pure Markdown can represent alignment.

### PDF export

- Fonts are embedded from `backend/assets/*.ttf`; do not replace them with system-dependent font paths. Body text uses Inter Regular/Bold/Italic/BoldItalic; code uses Noto Sans Mono.
- Avoid passing empty strings to gopdf wrapping/text APIs; blank lines need explicit vertical advancement.
- Paragraphs have explicit after-spacing; H1/H2/H3 have different sizes and before/after spacing.
- Tables need measured cell widths, wrapping and borders.
- Code blocks use Noto Sans Mono, padding, a background rectangle and a border; long blocks continue on new pages.
- Inline `code` marks, including those in list items and wrapped lines, also use Noto Sans Mono and a light background; rich inline layout preserves bold, italic, underline and alignment.
- Text baseline is currently `writer.y + size * 1.2`; changing vertical metrics can reintroduce overlap after tables/code blocks.

### DOCX export

DOCX is generated manually as OOXML ZIP/XML, not through an external office suite. Preserve:

- `w:tblGrid` and fixed layout;
- per-cell `w:tcW` and `w:vAlign`;
- XML escaping and valid `w:pPr`/`w:rPr` element order;
- empty-cell handling;
- first-row/header formatting;
- `Normal`, `Heading1`–`Heading3`, `ListParagraph`, `Quote` and `CodeBlock` styles with explicit paragraph spacing;
- Inter and Noto Sans Mono fonts embedded through `word/fontTable.xml` and `word/_rels/fontTable.xml.rels`, with licenses in `word/fonts`.

Export filenames are sanitized in `exportFilename`. `Content-Disposition` includes both an ASCII `filename` fallback and UTF-8 `filename*`; the frontend reads the response filename and uses a direct attachment navigation on iOS, where blob downloads can lose their names.

## 10. Development rules for agents

1. Read the relevant backend and frontend files before editing; keep changes scoped to the requested behavior.
2. Preserve the existing style: single quotes, no semicolons in TS/TSX, two-space indentation, functional components and Tailwind classes.
3. Keep API client, TypeScript types and Go JSON models consistent.
4. Use parameterized SQLite queries and preserve authorization/scope checks on every public share operation.
5. Treat Tiptap JSON as the canonical document format. Preserve node `attrs`, `marks`, table attributes and existing content when implementing import/export or editor changes.
6. Build frontend before rebuilding the Go binary; otherwise the embedded `backend/web/dist` can be stale.
7. Use a portal for fixed modals inside sticky/transformed containers.
8. Do not edit or commit generated `dist`, `node_modules`, database or executable files. Font assets in `backend/assets` are intentional embedded resources.
9. Preserve security headers in `backend/auth.go`, HTTP-only session cookies and the distinction between private and public share routes.
10. Do not commit secrets, session tokens, database files, `.env`, certificates or local credentials. Use `NOTA_ADMIN_PASSWORD` for bootstrap and rotation.

`backend/auth.go` also enforces same-origin/CSRF checks for unsafe methods and login rate limiting. `backend/content.go` validates color attrs, conditional rules and nesting depth on every content write; `frontend/src/color.ts` repeats the color allowlist for render-time sanitization. `backend/export.go` escapes Markdown text and clamps heading attrs.

## 11. Commands and verification

Run from `/home/smirnovdm/nota-mvp` unless noted otherwise.

### Frontend

```bash
npm --prefix frontend ci
npm --prefix frontend run dev       # Vite on port 5173; proxies /api to localhost:8080
npm --prefix frontend run build     # tsc --noEmit && vite build
npm --prefix frontend run preview
```

`vite build` writes production files to `backend/web/dist`.

### Backend

```bash
CGO_ENABLED=0 go -C backend build -o nota .
go -C backend vet ./...
./backend/nota                       # default ADDR=0.0.0.0:8080, DB_PATH=data/nota.db
```

Useful environment variables:

- `ADDR` — listen address, default `0.0.0.0:8080`.
- `DB_PATH` — SQLite path, default `data/nota.db`.
- `COOKIE_SECURE=true` — add `Secure` to the session cookie.
- `NOTA_ADMIN_PASSWORD` — required for first-admin creation and legacy default-password rotation; 12–72 bytes.
- `ALLOWED_ORIGIN` — exact allowed origin for CSRF checks; optional when Host comparison is sufficient.
- `LOG_LEVEL` — `debug`, `info`, `warn` or `error`; default `info`.
- `LOG_DIR` — log directory; default `logs`, Docker `/opt/nota/logs`.

Example isolated local run (export the variables first):

```bash
DB_PATH=/tmp/nota-dev.db ADDR=127.0.0.1:8081 ./backend/nota
```

### Docker

The multi-stage `Dockerfile` builds frontend and backend, then runs as non-root user `nota` with:

```text
ADDR=0.0.0.0:8080
DB_PATH=/opt/nota/data/nota.db
LOG_DIR=/opt/nota/logs
```

`docker-compose.yml` reads `.env`, mounts the absolute host project root as `/opt/nota:/opt/nota`, and publishes `8080` only on `127.0.0.1` for a host nginx. The container root contains `backend`, `frontend`, `data` and `logs`; separate DB/log volumes are not used. `deploy/nginx.conf` is an example for the publication nginx server; do not apply it to the local nginx automatically. Host nginx does not use Docker volumes.

### Logging

`backend/logging.go` writes JSON logs to stdout, `nota.log` and `nota-error.log`. `LOG_LEVEL=debug` enables debug records; info is the default. Docker uses `/opt/nota/logs`, and Compose mounts the absolute host project root as `/opt/nota:/opt/nota`; host logs are in `/opt/nota/logs` (or `logs/` inside another absolute project root). The container user is UID/GID `10001`, so host `data` and `logs` must be writable by that user. Do not log passwords, session tokens or document contents.

### Tests and lint

There is currently no project test suite and no `npm test`, `npm run lint` or standalone `npm run typecheck` script. Type checking is part of `npm --prefix frontend run build`.

For changes, run the available build/check commands and perform focused manual verification: browser editor behavior, API requests, share isolation, and generated PDF/DOCX/MD files where those areas changed.
