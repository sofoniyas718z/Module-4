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
