# SPRING STREET - PRISMA FACTSHEET API

## Project Overview

This repository contains the backend service powering the Prisma Global Growth factsheet for Spring Street. It is a lightweight, production-ready REST API built entirely in Go, utilizing modern standard library features to ensure reliability and ease of deployment.

---

## Architecture & Engineering Decisions

### Routing & Handlers

Built using Go 1.22's native method-based routing multiplexer (e.g., `GET /path`). This eliminates the need for heavy third-party web frameworks while maintaining clean code structure.

### State Management

Database connections and core dependencies are injected via an application struct pattern, avoiding global variables and ensuring thread-safe request handling.

### Data Persistence

Powered by a CGO-free, embedded SQLite engine (`modernc.org/sqlite`). This guarantees that evaluators can run the system immediately without configuring external databases or Docker containers.

### Data Pipeline (ETL)

On initialization, a dedicated background goroutine reaches out to the public Yahoo Finance API to fetch the latest closing price for the target ETF, simulating a daily NAV sync.

### Observability

Implemented `log/slog` to generate structured JSON application logs, which is a critical standard for monitoring modern backend systems.

---

## Prerequisites

* Go 1.22 or newer installed on your machine.

Verify your installation:

```bash
go version
```

---

## Environment Variables

No manual configuration is required.

| Variable | Description | Default |
| -------- | ----------- | ------- |
| PORT     | Server port | 8080    |

The application:

* Automatically creates and seeds the local SQLite database (`market_data.db`) on first run.
* Automatically binds to the `PORT` environment variable when deployed to cloud environments.

---

## Local Setup

### 1. Clone the Repository

```bash
git clone <repository-url>
cd prisma-backend-go
```

### 2. Install Dependencies

```bash
go mod tidy
```

### 3. Start the Server

```bash
go run .
```

Upon startup, structured JSON logs will indicate:

* Database initialization and seeding
* Successful ETF price synchronization
* Server startup confirmation

Example:

```json
{
  "level": "INFO",
  "msg": "server started",
  "port": "8080"
}
```

---

## API Documentation

### Get Factsheet Data

**Method**

```http
GET
```

**Endpoint**

```http
/api/factsheet
```

**Description**

Returns consolidated portfolio metrics and NAV information for the Prisma Global Growth fund.

### Example Request

```bash
curl http://localhost:8080/api/factsheet
```

### Example Response

```json
{
  "fund_name": "Prisma Global Growth",
  "ticker": "URTH",
  "nav_price": 142.53,
  "breakdown": {
    "Geographic": [
      {
        "label": "United States",
        "weight": 68
      },
      {
        "label": "Japan",
        "weight": 6.2
      }
    ],
    "Market Capitalization": [
      {
        "label": "Large Cap",
        "weight": 85
      }
    ],
    "Sector": [
      {
        "label": "Information Technology",
        "weight": 24.5
      },
      {
        "label": "Health Care",
        "weight": 13.2
      }
    ]
  }
}
```

---

## Technology Stack

* Go 1.22+
* SQLite (`modernc.org/sqlite`)
* Go Standard Library HTTP Router
* `database/sql`
* `log/slog`
* Yahoo Finance API (market data ingestion)

---

## Project Goals

* Zero external infrastructure dependencies
* Simple local setup
* Production-ready architecture patterns
* Structured logging and observability
* Lightweight deployment footprint
* Clean, maintainable Go codebase

---

## Running Tests

```bash
go test ./...
```

---

## License

This project was developed as part of the Spring Street Prisma Factsheet backend challenge.
