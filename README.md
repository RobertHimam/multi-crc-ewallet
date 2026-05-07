# Multi-Currency E-Wallet Service

A robust, production-ready e-wallet backend built with Go, focusing on financial correctness, idempotency, and high concurrency.

## Features

- **Multi-Currency Support:** Manage wallets in different currencies.
- **Financial Integrity:** High-precision math using `shopspring/decimal`.
- **Concurrency Safety:** Pessimistic locking to prevent race conditions during balance updates.
- **Idempotency:** Support for `X-Idempotency-Key` to prevent duplicate transactions.
- **Structured Logging:** JSON logs with request tracing via `X-Request-ID`.
- **Graceful Shutdown:** Ensures all pending requests are completed before the server stops.

## Tech Stack

- **Go 1.25+**
- **Gin** (HTTP Framework)
- **GORM** (ORM) with **PostgreSQL**
- **Testify** (Testing)
- **Slog** (Structured Logging)

## Getting Started

### Prerequisites

- Go 1.25 or higher
- PostgreSQL

### Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/roberthimam/multi-crc-ewallet.git
   cd multicrc-ewallet
   ```

2. Set up environment variables:
   ```bash
   cp .env.example .env
   # Edit .env with your database credentials
   ```

3. Install dependencies:
   ```bash
   go mod download
   ```

4. Run the application:
   ```bash
   go run cmd/main.go
   ```

### Running with Docker

You can also run the entire stack (API + Database) using Docker Compose:

```bash
docker-compose up --build
```

This will:
- Build the Go application container.
- Spin up a PostgreSQL 17 database.
- Automatically apply database migrations.
- Expose the API at `http://localhost:8080`.

## API Documentation

### 1. Create Wallet
Creates a new wallet for a user in a specific currency.

```bash
curl -X POST http://localhost:8080/wallets \
  -H "Content-Type: application/json" \
  -d '{
    "owner_id": "user_123",
    "currency": "USD"
  }'
```

### 2. Get Wallet Balance
Retrieves current balance and status of a wallet.

```bash
curl -X GET http://localhost:8080/wallets/{wallet_id}
```

### 3. Topup Wallet
Adds funds to a wallet. Supports idempotency.

```bash
curl -X POST http://localhost:8080/wallets/{wallet_id}/topup \
  -H "Content-Type: application/json" \
  -H "X-Idempotency-Key: topup_001" \
  -d '{
    "amount": "100.50"
  }'
```

### 4. Make Payment
Deducts funds from a wallet. Supports idempotency.

```bash
curl -X POST http://localhost:8080/wallets/{wallet_id}/pay \
  -H "Content-Type: application/json" \
  -H "X-Idempotency-Key: pay_002" \
  -d '{
    "amount": "25.00"
  }'
```

### 5. Transfer Funds
Transfers funds between two wallets of the same currency. Supports idempotency.

```bash
curl -X POST http://localhost:8080/wallets/{from_wallet_id}/transfer \
  -H "Content-Type: application/json" \
  -H "X-Idempotency-Key: xfer_003" \
  -d '{
    "to_wallet_id": "{to_wallet_id}",
    "amount": "10.00"
  }'
```

### 6. Get Transaction History (Ledger)
Retrieves a paginated list of transactions for a wallet.

```bash
curl -X GET "http://localhost:8080/wallets/{wallet_id}/ledger?limit=10&offset=0"
```

### 7. Suspend Wallet
Disables any further transactions on a wallet.

```bash
curl -X POST http://localhost:8080/wallets/{wallet_id}/suspend
```

## Testing

Run the full test suite (including unit and service tests):
```bash
go test ./...
```

## Business & Technical Assumptions

*   **Wallet Uniqueness:** A user (`owner_id`) can have only one wallet per `currency`.
*   **Currency Matching:** Transfers are strictly permitted only between wallets of the same currency. Currency conversion (FX) logic is out of scope.
*   **Rounding:** All financial amounts are rounded to 2 decimal places before being processed or stored to maintain consistency with fiat currency standards.
*   **Idempotency Scope:** Idempotency keys are enforced at the database level via a unique constraint on the `ledger` table (`wallet_id` + `idempotency_key`). For transfers, the key is associated with the sender's ledger entry.
*   **Suspension Logic:** A "SUSPENDED" status effectively "freezes" the wallet; it cannot send, receive, or top-up funds.
*   **Pessimistic Locking:** We assume a high-concurrency environment where balance updates are frequent, justifying the use of database-level `FOR UPDATE` locks.
