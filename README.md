## API Endpoints

| Method | Endpoint   | Description         |
| ------ | ---------- | ------------------- |
| GET    | /health    | Check API health    |
| GET    | /menu      | Retrieve all dishes |
| GET    | /menu/{id} | Retrieve a dish     |
| POST   | /orders    | Create a new order  |

### Create an Order

POST `/orders`

Request body:

{
"area": "Bole",
"phone": "0911223344",
"dish_ids": ["d1", "d2", "d4"]
}

Successful response: `201 Created`

The server retrieves dish information, calculates the subtotal,
service fee, and delivery fee, then stores the order.

### Error Responses

- 400: Invalid request or unsupported delivery area.
- 404: Resource not found.
- 500: Internal server error.

All responses use a consistent JSON envelope.

## API Response Contract

All API responses use JSON.

| Endpoint       | Method | Success Status | Description                                        |
| -------------- | ------ | -------------- | -------------------------------------------------- |
| `/health`      | GET    | 200            | Checks API availability                            |
| `/menu`        | GET    | 200            | Lists dishes, supports fasting filters and sorting |
| `/menu/{id}`   | GET    | 200            | Retrieves one dish                                 |
| `/orders`      | POST   | 201            | Creates an order                                   |
| `/orders`      | GET    | 200            | Lists orders, supports status and area filters     |
| `/orders/{id}` | GET    | 200            | Retrieves one order                                |

### Response conventions

- Successful responses contain a `data` field.
- Collection responses also contain a `meta` field.
- Errors contain an `error.message` field.
- JSON field names use snake_case.
- Timestamps use RFC3339 format.
- Prices are represented as integer santim values.
- HTTP status codes communicate the result of each request.
