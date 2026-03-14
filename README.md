# XAM Messenger

Мессенджер на Go (структура и фронт-заготовки).

## Структура проекта

```
XAM/
├── cmd/
│   └── server/          # Точка входа приложения (main.go)
├── internal/            # Внутренние пакеты (не импортируются снаружи)
│   ├── auth/            # Регистрация, логин, сессии
│   ├── config/          # Загрузка .env, порт, REDIS_URL
│   ├── handler/         # HTTP-обработчики (auth, chats, users)
│   ├── redis/           # Клиент Redis (опционально)
│   ├── supabase/        # Клиенты Supabase (anon, service_role)
│   └── ...
├── web/
│   ├── static/          # CSS, JS, картинки
│   │   ├── css/
│   │   └── js/
│   └── templates/       # HTML-страницы
├── go.mod
└── README.md
```

## Конфиг и Redis

- **.env** в корне: `SUPABASE_URL`, `SUPABASE_ANON_KEY`, `SUPABASE_SERVICE_KEY`, опционально `PORT`, `REDIS_URL`.
- **Redis** опционален: если `REDIS_URL` не задан, приложение стартует без Redis. Если задан (например `redis://localhost:6379/0`) — при старте проверяется подключение; при ошибке — выход с подсказкой.
- Локально: `docker compose up -d` поднимает Redis на порту 6379; в .env добавь `REDIS_URL=redis://localhost:6379/0`.

## Тесты

**Запускать из корня проекта** (`F:\XAM pet\XAM`), иначе путь `./internal/...` не найдётся.

```powershell
cd "F:\XAM pet\XAM"
go test ./internal/...
```

Покрытие:

```powershell
cd "F:\XAM pet\XAM"
go test ./internal/... -coverprofile=coverage.out -covermode=atomic
go tool cover -func coverage.out
```

Либо из корня: `.\test.ps1` (тесты), `.\test.ps1 -Cover` (тесты + отчёт покрытия). Покрыты: auth, config, handler, middleware, redis, supabase, websocket, domain, repository.

## Фронт

- **Регистрация:** `web/templates/register.html`
- **Окно чатов:** `web/templates/chats.html`
- Открывать HTML напрямую в браузере или позже раздавать через Go-сервер.
