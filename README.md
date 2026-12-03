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
