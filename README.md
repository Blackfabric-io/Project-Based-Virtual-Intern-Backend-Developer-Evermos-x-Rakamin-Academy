# Evermos e-commerce API

An unfinished REST API in Go and MySQL for an online store. I wrote it in late 2024 for the Rakamin Academy project-based virtual internship with Evermos. The brief was a training exercise. It was not work for Evermos itself.

**Status:** paused, and it does not build yet. Several files still have syntax errors. I keep it public to show how the code is organised, and I list what is missing below.

## What is here

| Area | State |
| --- | --- |
| Registration and sign-in | Drafted. Passwords are hashed with bcrypt, and registration also creates a store |
| Profile | Drafted, read only |
| Product list | Drafted, with search, category, store and price filters, and pages |
| Provinces and cities | Drafted. Reads the public `emsifa/api-wilayah-indonesia` data |
| Image upload | Started. The service function is not finished |
| Creating, changing and deleting products | Not started, apart from the interface |
| Store management and transactions | Not started |
| Automated tests and API documentation | Not started |

## Routes

| Method | Path | Needs a token |
| --- | --- | --- |
| `POST` | `/auth/register` | No |
| `POST` | `/auth/login` | No |
| `GET` | `/api/profile` | Yes |
| `GET` | `/api/products` | Yes |
| `GET` | `/api/regions/provinces` | Yes |
| `GET` | `/api/regions/provinces/:provinceID/cities` | Yes |
| `POST` | `/api/upload/product` | Yes |
| `POST` | `/api/upload/avatar` | Yes |

These are the routes the code declares. None has been tested end to end.

## How the code is organised

```text
cmd/main.go              start-up
configs/                 database connection
internal/domain/         data types and interfaces
internal/repository/     database queries
internal/usecase/        product rules and paging
internal/service/        region data and file uploads
internal/delivery/http/  routes and handlers
pkg/middleware/          token check
pkg/utils/               file names and file checks
```

A request goes from a handler to a use case to a repository. Sign-in is the exception: it still reads the database from the handler.

## Settings

The program reads its settings from environment variables and stops if one is missing. `.env.example` lists all six: `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD` and `JWT_SECRET`. It does not load the `.env` file for you, so export the values in your shell.

You need Go 1.23.3 or later and MySQL 8. There are no run steps here because the project does not build. I will add them when it does.

## What I would do next

1. Make `go build ./...` pass.
2. Finish the upload service, or remove it.
3. Add tests for sign-in, the token check and the product filters.
4. Add run steps that someone else has followed.
