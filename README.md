## API Endpoints

All API endpoints use the `/v1` version prefix.

| Method | Endpoint          | Description         |
| ------ | ----------------- | ------------------- |
| GET    | `/v1/health`      | Check API health    |
| GET    | `/v1/dishes`      | Retrieve dishes     |
| GET    | `/v1/dishes/{id}` | Retrieve a dish     |
| POST   | `/v1/orders`      | Create a new order  |
| GET    | `/v1/orders`      | Retrieve orders     |
| GET    | `/v1/orders/{id}` | Retrieve an order   |
| PATCH  | `/v1/orders/{id}` | Update order status |

## Dish Endpoints

### Retrieve Dishes

GET `/v1/dishes`

Supports the following query parameters:

| Parameter | Description                | Example        |
| --------- | -------------------------- | -------------- |
| `fasting` | Filter fasting dishes      | `fasting=true` |
| `sort`    | Sort dishes by price       | `sort=price`   |
| `page`    | Select a page              | `page=1`       |
| `limit`   | Number of results per page | `limit=10`     |

Default pagination values:

- Page: 1
- Limit: 20
- Maximum limit: 100

Example:

`GET /v1/dishes?fasting=true&sort=price&page=1&limit=10`

Collection responses include pagination metadata:

- `page`: Current page.
- `limit`: Number of results requested.
- `total`: Total matching records.
- `pages`: Total number of pages.

Invalid pagination parameters return `400 Bad Request`.

### Retrieve One Dish

GET `/v1/dishes/{id}`

Returns a single dish using its ID.

## Order Endpoints

### Create an Order

POST `/v1/orders`

Request body:

```json
{
  "area": "Bole",
  "phone": "0911223344",
  "dish_ids": ["d1", "d2", "d4"]
}
```

Successful response: `201 Created`

The server retrieves dish information, calculates the subtotal, service fee, and delivery fee, then stores the order.

New orders receive the `pending` status.

### Retrieve Orders

GET `/v1/orders`

Supports filtering by:

- `status`
- `area`

Example:

`GET /v1/orders?status=pending&area=Bole`

### Retrieve One Order

GET `/v1/orders/{id}`

Returns a single order using its ID.

Order responses use `Cache-Control: no-store` to prevent caching.

### Update Order Status

PATCH `/v1/orders/{id}`

Request body:

```json
{
  "status": "confirmed"
}
```

Supported order statuses:

- `pending`
- `confirmed`
- `preparing`
- `completed`
- `cancelled`

Valid status transitions:

- `pending` → `confirmed` or `cancelled`
- `confirmed` → `preparing` or `cancelled`
- `preparing` → `completed`

Invalid status transitions return `409 Conflict`.

## Caching

The dish listing endpoint supports HTTP caching.

`GET /v1/dishes` returns:

- `Cache-Control: public, max-age=60`
- `ETag`: A hash identifying the response.

Clients can send the ETag using the `If-None-Match` request header.

If the response has not changed, the server returns `304 Not Modified` without a response body.

Order details use `Cache-Control: no-store`.

## API Response Contract

All API responses use JSON.

### Response Conventions

- Successful responses contain a `data` field.
- Collection responses also contain a `meta` field.
- Errors contain an `error.message` field.
- JSON field names use snake_case.
- Timestamps use RFC3339 format.
- Prices are represented as integer santim values.
- HTTP status codes communicate the result of each request.

## Validation and Error Handling

Order creation validates request data before creating an order.

The following fields are validated:

- `area`: Must be provided and must be a supported delivery area.
- `phone`: Must contain exactly 10 digits.
- `dish_ids`: Must contain at least one dish, and every dish ID must exist.

### Validation Errors

Validation failures return `422 Unprocessable Entity`.

Example response:

```json
{
  "error": {
    "message": "validation failed",
    "fields": [
      {
        "field": "phone",
        "message": "must contain exactly 10 digits"
      },
      {
        "field": "dish_ids",
        "message": "unknown dish ID: d99"
      }
    ]
  }
}
```

### Error Status Codes

| Status | Description                           |
| ------ | ------------------------------------- |
| 400    | Invalid request body or parameters    |
| 404    | Resource not found                    |
| 409    | Conflict or invalid status transition |
| 422    | Request values failed validation      |
| 500    | Internal server error                 |

### Validator Package

The `internal/validator` package provides reusable validation functionality.

It supports:

- `Check()`: Checks a condition and records an error when it fails.
- `AddError()`: Adds a validation error.
- `Valid()`: Checks whether validation passed.
- `Error()`: Combines validation errors into a single error message.

Automated tests are included in `internal/validator/validator_test.go`.

### Error Response Format

All error responses follow the same JSON envelope:

```json
{
  "error": {
    "message": "error description"
  }
}
```

## Day 59: API Middleware and Security

Implemented HTTP middleware to improve API security, request visibility, and cross-origin access.

### Features

- Request logging middleware to record HTTP methods and request paths.
- Security headers middleware:
  - `X-Content-Type-Options: nosniff`
  - `X-Frame-Options: deny`
  - `Referrer-Policy: no-referrer`
- CORS middleware allowing requests from `http://localhost:3000`.
- CORS preflight handling for OPTIONS requests.
- Middleware chaining to apply multiple middleware functions.

### Tests

Added middleware tests covering:

- Security header values.
- Allowed and disallowed origins.
- CORS preflight status and response headers.

### Verification

The following checks passed:

- `go test ./...`
- `go test -race ./...`
- `go vet ./...`
- `gofmt -l .`
- `git diff --check`

## Day 60: Logging and API Documentation

Implemented structured logging and interactive API documentation.

### Structured Logging

Used Go's standard library `log/slog` to implement structured application logging.

Features:

- Development environment uses human-readable text logs.
- Production environment uses structured JSON logs.
- Request logging records HTTP methods and request paths.
- Each request receives a unique request ID.
- Request IDs are included in request-scoped logs.
- Server errors are logged with relevant request information.

Set `APP_ENV=production` to enable JSON logging.

### Swagger / OpenAPI Documentation

Integrated Swagger UI using Swaggo to document and explore the API.

Features:

- Documented API endpoints, parameters, request bodies, and responses.
- Generated OpenAPI documentation.
- Added interactive Swagger UI.
- Tested API endpoints directly through the browser.

### Accessing Swagger UI

Start the API server:

```powershell
go run ./cmd/api
```

Open:

`http://localhost:8080/swagger/index.html`

### Regenerating API Documentation

After changing Swagger annotations, regenerate the documentation:

```powershell
swag init -g cmd/api/main.go
```

Generated documentation is stored in the `docs/` directory:

- `docs.go`
- `swagger.json`
- `swagger.yaml`

### Verification

The following checks were performed:

- `go test ./...`
- `go test -race ./...`
- `go vet ./...`
- `gofmt -l .`
- `git diff --check`

Swagger UI was used to successfully test health checks, dish retrieval, order creation, order retrieval, order updates, and order filtering.

## Authorization and Permission Matrix

Addis Eats uses three authorization mechanisms:

- **Role-Based Access Control (RBAC):** Permissions depend on the user's role.
- **Ownership:** Users can only access resources they own or are assigned to.
- **Attribute-Based Access Control (ABAC):** Additional conditions, such as order status, determine whether an action is allowed.

### Permission Matrix

| Endpoint                | Customer               | Courier                          | Restaurant                  |
| ----------------------- | ---------------------- | -------------------------------- | --------------------------- |
| GET `/v1/dishes`        | Public                 | Public                           | Public                      |
| POST `/v1/dishes`       | No                     | No                               | Own menu only               |
| PATCH `/v1/dishes/{id}` | No                     | No                               | Own dish only               |
| POST `/v1/orders`       | Yes                    | No                               | No                          |
| GET `/v1/orders`        | Own orders only        | Assigned only                    | Orders for own menu         |
| GET `/v1/orders/{id}`   | Own only               | Assigned only                    | Own menu only               |
| PATCH `/v1/orders/{id}` | Cancel own, if pending | Update status of assigned orders | Accept or reject own orders |

### Authorization Response Codes

- **401 Unauthorized:** The request has a missing, invalid, or expired access token.
- **403 Forbidden:** The authenticated user does not have the required role to access an endpoint.
- **404 Not Found:** The requested object does not exist or the user is not allowed to access it.

### Object-Level Authorization

Every endpoint that accepts a resource ID must verify that the authenticated user is allowed to access or modify that specific resource.

For inaccessible objects, the API returns the same 404 response as it would for a nonexistent object. This prevents users from discovering whether another user's resources exist.

Collection endpoints must be scoped using the authenticated user's identity from the JWT. Client-supplied parameters must never be allowed to widen that access.

## SECURITY — Day 63 API Security Audit

### Before

The initial nine-check audit was not recorded before implementation. Therefore, the original results are unavailable.

### After — Security Audit Results

| #   | Security Check             | Result | Evidence                                                                                                               |
| --- | -------------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------- |
| 1   | Login brute force          | PASS   | Sixth login attempt returned 429 after five failed attempts, with rate-limit headers.                                  |
| 2   | Cross-user object access   | PASS   | Order authorization tests cover different customers and unauthorized couriers/restaurants.                             |
| 3   | Mass assignment            | PASS   | PATCH accepts only the status field and rejects unknown fields.                                                        |
| 4   | Oversized request body     | PASS   | All four write handlers use a 1 MB MaxBytesReader limit.                                                               |
| 5   | Excessive collection limit | PASS   | Dish and order collection limits are clamped to 100.                                                                   |
| 6   | Error verbosity            | PASS   | Internal errors are logged privately; generic messages are returned to clients.                                        |
| 7   | CORS whitelist             | PASS   | Exact origin matching; unlisted origins receive no Allow-Origin header.                                                |
| 8   | Secrets                    | PASS   | Repository search found code references and test credentials, but no actual hardcoded secrets in the reviewed results. |
| 9   | Security headers           | PASS   | Tests verify nosniff, DENY, and Vary behavior.                                                                         |

### Implemented Protections

- Global rate limiting: 2 requests per second, burst of 4.
- Login rate limiting: 5 attempts per minute.
- Rate-limit responses include Retry-After and rate-limit headers.
- Idle rate-limit clients are removed by a background cleanup process.
- Request bodies are limited to 1 MB on write endpoints.
- Collection pagination limits are capped at 100.
- CORS allows only the configured origin.
- Security headers are applied to responses.
- PATCH requests reject unexpected fields.

### Remaining Risks

- Rate limiting is in-memory and applies to a single application instance.
- HSTS has not yet been configured.
- Secret rotation is not implemented.
- Rate-limit bypass scenarios involving rotating IP addresses and spoofed X-Forwarded-For headers still need dedicated testing.
- govulncheck has not yet been run.

### Final Verification

- `go test ./...` — PASS
- `go test -race ./...` — PASS
- `go vet ./...` — PASS

### Vulnerability Scan

- Go version: 1.27.5
- Updated golang.org/x/net to v0.64.0.
- govulncheck ./...: No vulnerabilities found.
- GO-2026-6859: Resolved.
- GO-2026-7051: Resolved.
- GO-2026-7052: Resolved.
