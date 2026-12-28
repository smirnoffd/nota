# Nota

Nota — MVP личной базы знаний: вложенные папки и страницы, Tiptap-редактор, поиск, импорт документов, экспорт в DOCX/PDF/MD и общий доступ по UUID-ссылкам.

Backend и frontend находятся в отдельных каталогах. В production frontend собирается в `backend/web/dist` и встраивается в один Go-бинарник.

## Структура

```text
.
├── backend/                 # Go API, SQLite, миграции, импорт и экспорт
│   ├── *.go
│   ├── go.mod / go.sum
│   ├── migrations/
│   ├── assets/              #embedded PDF-шрифты
│   └── web/dist/            #generated frontend bundle
├── frontend/                # React + TypeScript + Vite
├── deploy/nginx.conf        #пример конфига для nginx на сервере публикации
├── docker-compose.yml
├── Dockerfile
├── .env.example
├── AGENTS.md
└── README.md
```

Не коммитьте `backend/web/dist`, `frontend/node_modules`, `frontend/dist`, `data`, `.env`, исполняемые файлы, сертификаты и ключи. Шрифты в `backend/assets` — предназначенные встраиваемые ресурсы.

## Возможности

- вложенные страницы и папки;
- Tiptap-редактор с таблицами, списками, кодом и выравниванием;
- autosave и поиск через SQLite FTS5;
- импорт DOCX, PDF, MD, Markdown и HTML;
- экспорт в DOCX, PDF и Markdown с Inter, заголовками, интервалами, отдельным оформлением код-блоков и inline code;
- иконки и обложки папок, загрузка изображений;
- UUID-ссылки с правами `read` и `write`;
- копирование страниц и папок, корзина с восстановлением и удалением навсегда;
- изолированный публичный просмотр папок и страниц.

Проект рассчитан на одного пользователя. Ownership и multi-user ACL пока не реализованы.

## Мобильная версия и домашний экран

Интерфейс адаптирован для телефонов: выдвижное меню, touch-цели, safe-area и высота `100dvh`. Nota также является PWA: есть manifest, service worker и иконки для домашнего экрана.

На iPhone откройте Nota в Safari, нажмите «Поделиться» и выберите «На экран “Домой”». Для установки на телефон нужен HTTPS (localhost подходит для локальной проверки).

## Локальная разработка

Требования: Go 1.24.1 или новее, Node.js 22 и npm. Docker опционален.

```bash
npm --prefix frontend ci
npm --prefix frontend run dev
```

Vite слушает порт `5173` и проксирует `/api` на `http://localhost:8080`. Backend нужно запустить отдельно.

Для production-сборки:

```bash
npm --prefix frontend run build
CGO_ENABLED=0 go -C backend build -o nota .
```

Vite записывает файлы в `backend/web/dist`. Выполняйте эту команду перед сборкой Go-бинарника.

## Безопасный первый запуск

Скопируйте пример конфигурации и заполните его:

```bash
cp .env.example .env
```

В `.env` укажите:

- `NOTA_ADMIN_PASSWORD` — пароль длиной 12–72 байта. Он нужен для создания первого admin и однократной замены стандартного пароля старых баз;
- `ALLOWED_ORIGIN` — публичный origin без пути, например `https://notes.example.com`;
- `COOKIE_SECURE=true` — для HTTPS-развёртывания.

Для запуска бинарника экспортируйте переменные в оболочку:

```bash
set -a
source .env
set +a
./backend/nota
```

Если в базе уже есть admin со стандартным паролем, сервер откажется запускаться без `NOTA_ADMIN_PASSWORD`. При указании сильного пароля hash будет заменён один раз; сам пароль в логи не выводится.

`.env` не коммитится. Не используйте placeholder из `.env.example` как реальный пароль.

## Docker Compose

Compose читает `.env` через `env_file`:

```bash
cp .env.example .env
# Заполните .env перед запуском
sudo mkdir -p /opt/nota/data /opt/nota/logs
sudo chown -R 10001:10001 /opt/nota/data /opt/nota/logs
docker compose up -d --build
```

Compose публикует `8080` только на `127.0.0.1` для nginx на том же сервере. Если nginx находится на другой машине, используйте приватную сеть или другой защищённый upstream. Не публикуйте порт `8080` в интернет.

Выполняйте команды из project root. Compose монтирует абсолютный host catalog `/opt/nota` в container catalog `/opt/nota`: `/opt/nota:/opt/nota`. В container находятся `backend`, `frontend`, `data` и `logs`. Если project root находится в другом месте, замените host `/opt/nota` в `volumes` и в командах `chown` на его полный путь; путь в container остаётся `/opt/nota`. Отдельные named volumes для DB и логов не используются.

В container:

- DB: `/opt/nota/data/nota.db`;
- логи: `/opt/nota/logs/nota.log` и `/opt/nota/logs/nota-error.log`;
- код: `/opt/nota/backend` и `/opt/nota/frontend`.

На host те же данные находятся в `/opt/nota/data/` и `/opt/nota/logs/` или в `data/` и `logs/` внутри project root. Контейнер работает от UID/GID `10001`, поэтому эти catalog должны быть доступны ему для записи; команды для этого указаны выше.

JSON-события также дублируются в stdout для `docker compose logs`. Для локального бинарника catalog по умолчанию — `logs`.

Полезные команды:

```bash
docker compose ps
docker compose logs -f nota
docker compose down
```

`docker compose down` останавливает container, но не удаляет host `data` и `logs`. Удаление базы или логов выполняйте отдельно и только при осознанном решении.

## Nginx на сервере публикации

`deploy/nginx.conf` — пример конфига для nginx вне Docker. Он включает:

- redirect HTTP → HTTPS;
- TLS 1.2/1.3 и HSTS;
- rate limiting для входа и API;
- `client_max_body_size 30m` и таймауты;
- proxy headers и дополнительные security headers.

Перенесите нужные директивы в конфигурацию nginx на сервере публикации, замените `example.com`, пути к сертификатам и upstream. Если Nota и nginx находятся на разных машинах, upstream должен быть приватным адресом Nota, а не `127.0.0.1`.

Локальный nginx эта конфигурация не изменяет. Host nginx не использует Docker volumes: для него нужен только proxy upstream, а единый mount `/opt/nota:/opt/nota` принадлежит container Nota.

## Переменные окружения

| Переменная | Назначение |
|---|---|
| `NOTA_ADMIN_PASSWORD` | обязателен для создания первого admin и замены стандартного пароля старых баз; 12–72 байта |
| `ALLOWED_ORIGIN` | разрешённый origin для CSRF-проверки; если пуст, хост Origin сравнивается с Host |
| `COOKIE_SECURE` | `true` добавляет `Secure` к session cookie; нужен для HTTPS |
| `ADDR` | по умолчанию `0.0.0.0:8080` |
| `DB_PATH` | по умолчанию `data/nota.db`; в Docker `/opt/nota/data/nota.db` |
| `LOG_LEVEL` | `debug`, `info`, `warn` или `error`; по умолчанию `info` |
| `LOG_DIR` | каталог для лог-файлов; по умолчанию `logs`, в Docker `/opt/nota/logs` |

## Логирование

- `LOG_LEVEL=debug` включает debug-события; `info` скрывает debug, но оставляет info, warn и error;
- `nota.log` содержит JSON-события всех включённых уровней;
- `nota-error.log` содержит только error-события;
- info-события включают запуск/остановку, вход/выход пользователя, создание/обновление/удаление страниц, импорт, экспорт, shares и загрузку assets;
- пароли, session tokens и содержимое документов в логи не записываются;
- каталог логов и файлы нужно защищать от постороннего чтения; `logs/`, `*.log` и `*.log.*` игнорируются Git;
- приложение пишет append-only файлы; для production настройте logrotate на host `/opt/nota/logs/*.log` (или на `logs/*.log` внутри project root).

## Проверки

```bash
npm --prefix frontend run build
CGO_ENABLED=0 go -C backend build -o nota .
go -C backend vet ./...
```

Автоматизированных тестов и lint-скриптов сейчас нет. Проверка TypeScript входит в frontend build.

## Реализация безопасности

- rate limiting входа: 5 попыток в минуту на username, с очисткой и ограничением размера map;
- CSRF-проверки через `Origin` и `Sec-Fetch-Site` для опасных методов;
- `SameSite=Strict`, `HttpOnly` и необязательный `Secure` для session cookie;
- HTTP read/write/idle timeouts и ограничение размер headers;
- server-side валидация Tiptap color attrs и conditional rules, а также санитизация при рендере;
- экранирование Markdown text, code blocks, alignment и heading levels;
- очистка истёкших sessions;
- non-root Docker runtime, read-only root filesystem и dropping capabilities.

Это не заменяет penetration test и аудит зависимостей. Перед публикацией также проверьте обновления зависимостей и сделайте бэкап SQLite volume.
