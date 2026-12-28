# Nota

Nota — MVP личной базы знаний: вложенные папки и страницы, Tiptap-редактор, поиск, импорт документов, экспорт в DOCX/PDF/MD и общий доступ по UUID-ссылкам.

Проект состоит из двух независимых исходных частей, но в production собирается в один Go-бинарник.

## Структура репозитория

```text
.
├── backend/                 # Go HTTP API, SQLite, миграции и импорт/экспорт
│   ├── *.go
│   ├── go.mod / go.sum
│   ├── migrations/
│   ├── assets/              # embedded Noto fonts для PDF
│   └── web/dist/            # generated frontend bundle for go:embed
├── frontend/                # React + TypeScript + Vite source
│   ├── src/
│   ├── index.html
│   ├── package.json
│   └── vite.config.ts
├── Dockerfile               # multi-stage production build
├── AGENTS.md                # technical context for coding agents
└── README.md
```

**Важно:** `backend/web/dist`, `frontend/node_modules`, `frontend/dist`, `data` и бинарники не коммитятся. Frontend при production-сборке записывается сразу в `backend/web/dist`, потому что Go использует `//go:embed web/dist`.

## Возможности

- вход по session cookie и bcrypt-хеши паролей;
- вложенные страницы и папки, перемещение и удаление;
- rich-text редактор с таблицами, списками, кодом и выравниванием;
- автоматическое сохранение документа;
- полнотекстовый поиск через SQLite FTS5;
- импорт DOCX, PDF, MD, Markdown, HTML;
- экспорт страниц в DOCX, PDF и Markdown;
- иконки и обложки папок, загрузка assets;
- UUID-ссылки с правами `read` и `write`;
- изолированный публичный просмотр папок и страниц.

## Требования для локальной разработки

- Go 1.24.1 или новее;
- Node.js 22 и npm;
- Docker опционально для production-сборки.

SQLite используется через `modernc.org/sqlite`, поэтому CGO не требуется.

## Быстрый старт

Выполняйте команды из корня репозитория.

### 1. Установите frontend-зависимости

```bash
npm --prefix frontend ci
```

### 2. Соберите frontend

```bash
npm --prefix frontend run build
```

Команда проверит TypeScript и создаст production-файлы в `backend/web/dist`.

### 3. Соберите и запустите backend

```bash
CGO_ENABLED=0 go -C backend build -o nota .
./backend/nota
```

По умолчанию сервер слушает `0.0.0.0:8080`, а база находится в `data/nota.db` относительно текущего каталога запуска.

Для локального входа используется начальный пользователь `admin` с паролем `admin123`. Перед публикацией сервера измените эти начальные данные.

## Разработка frontend

```bash
# Dev server Vite на порту 5173
npm --prefix frontend run dev
```

Vite проксирует `/api` на `http://localhost:8080`, поэтому backend должен быть запущен отдельно на этом порту.

Исходные HTML, React, TypeScript и CSS находятся в `frontend/`. Не редактируйте сгенерированные файлы в `backend/web/dist`.

## Production с Docker

```bash
docker build -t nota .
docker run -d --name nota -p 8080:8080 -v nota-data:/data nota
```

Dockerfile собирает frontend и backend в отдельных stages, а финальный образ запускается от непривилегированного пользователя `nota`.

## Переменные окружения

| Переменная | Значение по умолчанию | Назначение |
|---|---|---|
| `ADDR` | `0.0.0.0:8080` | Адрес и порт HTTP-сервера |
| `DB_PATH` | `data/nota.db` | Путь к SQLite-базе |
| `COOKIE_SECURE` | пусто | При `true` добавляет `Secure` к session cookie |

В Docker используются `ADDR=0.0.0.0:8080` и `DB_PATH=/data/nota.db`.

## Проверки

```bash
npm --prefix frontend run build
CGO_ENABLED=0 go -C backend build -o nota .
go -C backend vet ./...
```

Автоматизированного тестового suite и lint-скриптов в проекте сейчас нет. TypeScript-проверка входит в `npm --prefix frontend run build`.

## Правила для изменений

- Backend-код находится в `backend/`; frontend-код — в `frontend/`.
- Не коммитьте `.exe`, бинарники, `node_modules`, `dist`, `data` и SQLite-файлы.
- После изменения production frontend пересоберите его перед сборкой Go-бинарника.
- Сохраняйте параметризованные SQL-запросы и проверки scope для публичных share API.
- Канонический формат документа — Tiptap JSON, а не Markdown.
