### Product content API

Demo API on Go for a service which is used by suppliers in internet shop to edit content of their products. The functionality is based on a real application.


### Features

- Go 1.27, standard `net/http` router and `log/slog`
- PostgreSQL with `pgx`, migrations with `goose`
- 2 applications - user API and internal API
- Input DTOs with validation (`validator`), output DTOs
- Password authentication, user sessions in database (`scs`)
- CSRF protection for user API (`http.CrossOriginProtection`)
- CORS and API key for internal API
- Row locks to prevent race conditions
- Background sending of reviews
- Health checks, graceful shutdown
- OpenAPI and Swagger UI
- Multi-stage Dockerfile with distroless images


### Business requirements

Users (suppliers) edit data of their products. Changes are not saved to a product immediately, they are written to a
separate table, and the user sees the product with applied changes.

To deploy new information to the shop, the user sends the product for review. Reviews are performed by managers in
another system: this application sends data there, and that system calls internal API to accept or decline the changes.

- If a review is accepted, changes are written to the product, and it is published.
- If a review is declined, changes are deleted.
- A product cannot be sent for review if new data does not match validation rules.
- A product cannot be edited or sent for review again while it is on review.


### Run

```
docker compose up --build
```

Open http://127.0.0.1:8080 for the main page with a UI for test requests. Username: `user`, password: `123`.

| Application  | URL                   | Swagger                            | Actions |
|--------------|-----------------------|------------------------------------|---------|
| User API     | http://127.0.0.1:8080 | http://127.0.0.1:8080/swagger-ui/  | `GET /product/view`, `POST /product/create`, `POST /product/save`, `POST /product/send-for-review` |
| Internal API | http://127.0.0.1:8090 | http://127.0.0.1:8090/swagger-ui/  | `POST /review/accept`, `POST /review/decline` |

Created reviews are sent to another system every 4 seconds (the client is a stub), after that they can be accepted or
declined.

Delete all data: `docker compose down -v`.


### Project structure

```
cmd/user-api, cmd/internal-api   applications
cmd/migrate                      applies migrations and exits, runs before the applications
internal/domain                  entities and business rules
internal/postgres                repositories, transactions
internal/httpx                   JSON, validation, errors, middleware, HTTP server
internal/userapi                 user API: handlers, DTOs, services, authentication, HTML
internal/internalapi             internal API: handlers, DTOs, services
internal/config                  settings from environment variables
migrations                       SQL migrations, embedded into the binary
```


### Settings

| Variable                | Default                 | Application       |
|-------------------------|-------------------------|-------------------|
| `DATABASE_URL`          | required                | all               |
| `DATABASE_LOCK_TIMEOUT` | `30s`                   | all               |
| `LOG_LEVEL`             | `INFO`                  | all               |
| `HTTP_ADDR`             | `:8080`                 | APIs              |
| `HTTP_SHUTDOWN_TIMEOUT` | `15s`                   | APIs              |
| `SESSION_IDLE_TIMEOUT`  | `30m`                   | user API          |
| `SESSION_COOKIE_SECURE` | `true`                  | user API          |
| `REVIEW_SEND_INTERVAL`  | `4s`                    | user API          |
| `INTERNAL_API_URL`      | `http://127.0.0.1:8090` | user API          |
| `INTERNAL_API_KEY`      | required                | internal API      |


### Tests

```
go test ./...
```

Without Go on the host:
```
docker run --rm -v "$PWD":/src -w /src golang:1.27-alpine go test ./...
```
