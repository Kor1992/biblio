# 📚 Biblio — REST API для библиотеки

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15+-4169E1?style=flat&logo=postgresql)](https://www.postgresql.org/)
[![Docker](https://img.shields.io/badge/Docker-✔-2496ED?style=flat&logo=docker)](https://www.docker.com/)

Полноценное REST API для управления книгами с чистой архитектурой.

## 🛠 Технологии

- **Go 1.22+** — HTTP-сервер, роутинг
- **PostgreSQL 15** — база данных
- **pgx/v5** — драйвер PostgreSQL
- **golang-migrate** — миграции
- **slog** — структурированное логирование (JSON)
- **Docker / Docker Compose** — контейнеризация
- **testify** — unit-тесты

## 🏗 Архитектура

cmd/server/ # Точка входа
internal/
├── domain/ # Бизнес-модели
├── repository/ # Интерфейсы + PostgreSQL реализация
├── service/ # Бизнес-логика
├── transport/http/ # HTTP-хендлеры и middleware
├── config/ # Конфигурация (.env)
└── logger/ # slog логгер