# Proxmox API Gateway
Это middleware-сервис на Go, предоставляющий унифицированный REST API для управления виртуальными машинами в Proxmox. Проект разработан для упрощения доступа студентов и преподавателей к учебным ВМ через единую точку входа с аутентификацией через FreeIPA/LDAP и поддержкой будущего Wayland-проксирования.

## Технологический стек

| Компонент       | Технология                                      |
|----------------|-------------------------------------------------|
| **Backend**    | Go 1.21+, [Gin](https://github.com/gin-gonic/gin) |
| **База данных**| PostgreSQL 15, [GORM](https://gorm.io/)          |
| **Аутентификация**| JWT ([golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt)) |
| **API Proxmox**| собственный HTTP-клиент                          |
| **Контейнеризация**| Docker, docker-compose                          |

---

## Структура проекта (Backend часть)

hanlaevm5@Mac Service % tree
.

    ├── README.md
    ├── cmd
    │   └── url-shortener
    │       ├── config
    │       │   └── local.yaml
    │       └── main.go
    ├── docker-compose.yml
    ├── go.mod
    ├── go.sum
    ├── internal
    │   ├── api
    │   │   └── handlers.go
    │   ├── auth
    │   │   └── jwt.go
    │   ├── clients
    │   │   └── proxmox_client.go
    │   ├── config
    │   │   └── config.go
    │   ├── domain
    │   │   ├── other_models.go
    │   │   ├── quota.go
    │   │   ├── session.go
    │   │   ├── user.go
    │   │   ├── vm_access.go
    │   │   └── vm_entity.go
    │   ├── providers
    │   │   └── interfaces.go
    │   ├── repository
    │   │   ├── quota_repo.go
    │   │   ├── repository.go
    │   │   ├── session_repo.go
    │   │   ├── user_repo.go
    │   │   └── vm_repo.go
    │   └── services
    │       └── workspace_service.go
    └── migrations
        ├── 001_init_schema.down.sql
        └── 001_init_schema.up.sql

14 directories, 25 files

---

## Конфигурация

### Переменные окружения (файл `.env`)

Скопируйте `.env.example` в `.env` и отредактируйте:

```env
# Proxmox
PROXMOX_URL=your_proxmox_url
PROXMOX_USER=your_proxmox_user
PROXMOX_PASSWORD=your_password

# JWT
JWT_SECRET=your_secret_key_here

# Server
PORT=8080

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=postgres

## Эндпоинты

| Метод | Эндпоинт               | Описание                        | Требует JWT |
|-------|------------------------|---------------------------------|-------------|
| GET   | `/health`              | Проверка работоспособности      | нет         |
| GET   | `/home`                | Информация о сервисе            | нет         |
| POST  | `/api/auth/login`      | Аутентификация (возвращает JWT) | нет         |
| GET   | `/api/vms`             | Список ВМ пользователя          | да          |
| POST  | `/api/vms/{id}/start`  | Запуск ВМ                       | да          |
| POST  | `/api/vms/{id}/stop`   | Остановка ВМ                    | да          |
| GET   | `/api/vms/{id}/status` | Статус ВМ                       | да          |

## Вклад в проект
Проект находится в активной разработке. Если вы нашли ошибку или хотите предложить улучшение:

Создайте issue с описанием проблемы.

Предложите pull request с исправлением или новой функциональностью.

## Авторы

Backend: Ханлаев Мухаммед (hanlaevm5)
Frontend: Корнилов Андрей