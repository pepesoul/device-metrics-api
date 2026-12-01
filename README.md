# Device Metrics API

A simple REST API server written in Go for receiving device metrics and tracking the total number of received requests.

This is an educational project created while learning Go and backend development.

## Features

- HTTP server built with Go standard library.
- JSON request and response handling.
- Device data validation.
- Custom JSON error responses.
- Request counter protected by `sync.Mutex`.
- Basic HTTP method validation.

## Technologies

- Go
- HTTP / REST API
- JSON
- `net/http`
- `sync.Mutex`

## Getting Started

### Requirements

- Go installed on your computer.

### Installation

Clone the repository:

```bash
git clone https://github.com/pepesoul/device-metrics-api.git
cd device-metrics-api
```

### Run the server

```bash
go run .
```

Enter the port when prompted. For example:

```text
8080
```

The server will start at:

```text
http://localhost:8080
```

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/status` | Returns server status |
| GET | `/api/ping` | Checks server availability |
| POST | `/api/metric` | Receives device data |
| GET | `/api/stats` | Returns the total number of received metrics |

### POST /api/metric

Example request:

```http
POST http://localhost:8080/api/metric
Content-Type: application/json

{
    "device_id": "device-001",
    "message": "Temperature: 25"
}
```

Successful response:

```json
{
    "status": "success",
    "info": "Data successfully received by the server!"
}
```

The server checks that `device_id` contains at least 3 characters and `message` is not empty.

### GET /api/stats

Example response:

```json
{
    "total_metrics": 1
}
```

The counter is stored in memory and resets when the server restarts.

## Error Handling

The server returns JSON error responses with appropriate HTTP status codes.

Example:

```json
{
    "code": 400,
    "error": "Bad Request",
    "message": "device_id must be at least 3 characters long"
}
```

## Testing

The repository includes `test_for_server.http`, which can be used to send HTTP requests from an IDE that supports `.http` files.

## Project Status

Educational project. Developed as part of my self-study of Go and backend development.