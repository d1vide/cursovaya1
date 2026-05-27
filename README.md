# BlogPlatform

Блог-платформа на Go + PostgreSQL + Nginx, запускается через Docker Compose.

## Требования

- Docker >= 24
- Docker Compose >= 2.20

## Быстрый старт

```bash
# 1. Распаковать архив
unzip blog.zip
cd blog

# 2. (Опционально) Сменить JWT_SECRET в docker-compose.yml
#    JWT_SECRET: change_me_in_production

# 3. Запустить
docker compose up --build -d

# 4. Открыть в браузере
open http://localhost
```

При первом запуске Go-сервер автоматически применяет миграции к PostgreSQL.

## Остановка

```bash
docker compose down          # остановить контейнеры
docker compose down -v       # + удалить данные БД и uploads
```

## Структура проекта

```
blog/
├── cmd/server/main.go          # точка входа
├── internal/
│   ├── handler/                # HTTP-обработчики (auth, posts, users)
│   ├── service/                # бизнес-логика (auth, posts, users, image)
│   ├── repository/             # работа с PostgreSQL
│   ├── middleware/             # rate limiter
│   └── models/                 # доменные структуры + cursor
├── migrations/                 # SQL-миграции (golang-migrate)
├── frontend/                   # SPA (HTML + CSS + JS, без фреймворков)
│   ├── index.html
│   └── static/
│       ├── css/style.css
│       └── js/app.js
├── nginx/nginx.conf            # реверс-прокси
├── Dockerfile                  # Go-бэкенд
├── Dockerfile.nginx            # Nginx + фронтенд
└── docker-compose.yml          # оркестрация трёх сервисов
```

## Архитектура

Трёхслойная: **handler → service → repository**, каждый слой взаимодействует через Go-интерфейс.

| Слой       | Ответственность |
|------------|-----------------|
| Handler    | HTTP, middleware, маршрутизация |
| Service    | бизнес-логика, JWT, Markdown-рендеринг, изображения |
| Repository | SQL-запросы, PostgreSQL |

## API (краткий справочник)

| Метод | Путь | Auth | Описание |
|-------|------|------|----------|
| POST | `/api/auth/register` | — | Регистрация |
| POST | `/api/auth/login` | — | Вход, возвращает JWT |
| GET | `/api/users/{username}` | opt | Профиль пользователя |
| GET | `/api/users/{username}/posts` | opt | Посты пользователя |
| GET | `/api/posts/{username}/{slug}` | opt | Конкретный пост |
| GET | `/api/posts/tag/{tag}` | opt | Посты по тегу |
| GET | `/api/users?q=` | opt | Поиск пользователей |
| GET | `/api/feed` | ✓ | Лента подписок |
| POST | `/api/posts` | ✓ | Создать пост |
| PUT | `/api/posts/{id}` | ✓ | Обновить пост |
| DELETE | `/api/posts/{id}` | ✓ | Удалить пост |
| POST | `/api/posts/upload-image` | ✓ | Загрузить изображение |
| PUT | `/api/profile` | ✓ | Обновить профиль |
| POST | `/api/profile/avatar` | ✓ | Загрузить аватар |
| POST | `/api/users/{id}/follow` | ✓ | Подписаться |
| DELETE | `/api/users/{id}/follow` | ✓ | Отписаться |

JWT передаётся в заголовке: `Authorization: Bearer <token>`

## Переменные окружения (app)

| Переменная | По умолчанию | Описание |
|------------|-------------|----------|
| `DATABASE_URL` | postgres://blog:blog@db:5432/blog | Строка подключения к БД |
| `JWT_SECRET` | `change_me_in_production` | Секрет для подписи токенов |
| `UPLOAD_DIR` | `/uploads` | Директория для файлов |
| `PORT` | `8080` | Порт Go-сервера |
