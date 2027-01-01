# EquipIT — Go & Angular IT Equipment Manager

EquipIT is a deliberately incomplete but runnable starter for managing internal IT equipment loans. The backend is written in Go and the frontend is an Angular client. This repository is the Go equivalent of the OpenClassrooms P3 Java and Python projects.

The missing functionality is meant to be implemented progressively through later pull requests.

## Reference repositories

- Java: https://github.com/cariocaphil/p3-mini-java-it-equipment-manager
- Python: https://github.com/cariocaphil/p3-mini-python-it-equipment-manager

This starter reproduces the original functional scope of those projects, using the Java JSON contract and a French mock UI inspired by the Python starter.

## Technology stack

### Backend

- Go 1.27.5
- Standard library `net/http`
- Standard library `database/sql`
- SQLite via `modernc.org/sqlite` (pure Go, no CGO)
- Go modules
- Standard `testing` and `net/http/httptest`

### Frontend

- Angular 22
- TypeScript
- Standalone components
- Angular Signals
- Reactive Forms
- CSS

## Initial architecture

```text
p3-mini-golang-it-equipment-manager/
├── backend/
│   ├── cmd/server/          HTTP server
│   ├── cmd/seed/            sample-data loader
│   ├── internal/equipment/  model, SQLite access, handlers, tests
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── src/app/
│   │   ├── components/
│   │   ├── models/
│   │   └── services/        mock inventory, no HTTP
│   ├── angular.json
│   ├── package.json
│   └── tsconfig.json
├── .gitignore
└── README.md
```

The backend and frontend run independently. In this foundation, the Angular application does not call the Go API.

## Prerequisites

- Go 1.27+
- Node.js 22+ and npm
- A terminal

## Backend installation and startup

```bash
cd backend
go mod download
go run ./cmd/seed
go run ./cmd/server
```

The API listens on `http://localhost:8080`.

Optional environment variables:

- `EQUIPIT_DB`: SQLite file path, default `data/equipit.db`
- `EQUIPIT_ADDR`: listen address, default `:8080`

## Database initialization and sample data

The server creates the `equipment` table on startup if it does not exist.

Load the development inventory with:

```bash
cd backend
go run ./cmd/seed
```

The seed command inserts four sample items only when the table is empty. Restarting it does not create duplicates. To reset the development database, stop the server and delete `backend/data/equipit.db`.

## Frontend installation and startup

```bash
cd frontend
npm install
npm start
```

The UI is available at `http://localhost:4200/`.

The frontend currently uses hardcoded mock data. Borrowing and returning update local state only.

## Tests

### Backend

```bash
cd backend
go test ./...
```

Expected result in PR #0:

- Passing: database initialization, seed/list persistence, JSON serialization, route registration, current `501` responses for borrow and return
- Intentionally failing until PR #1:
  - `TestBorrowEquipmentUpdatesAvailabilityAndBorrower`
  - `TestReturnEquipmentClearsBorrowerAndSetsReturnDate`

Those two tests describe the finished borrowing and returning behaviour. They fail because the handlers still return `501 Not Implemented`. Any other backend failure is an unexpected regression.

To run only the tests that should already pass:

```bash
cd backend
go test ./... -skip 'TestBorrowEquipmentUpdatesAvailabilityAndBorrower|TestReturnEquipmentClearsBorrowerAndSetsReturnDate'
```

### Frontend

```bash
cd frontend
npm test -- --watch=false
```

All current Angular tests are expected to pass. They cover application initialization, inventory rendering, mock borrowing and mock returning.

## Currently implemented functionality

- SQLite database initialization
- Equipment table creation
- Equipment listing from SQLite through `GET /api/equipment`
- Registered `PUT /api/equipment/{id}/borrow` and `PUT /api/equipment/{id}/return` endpoints that return HTTP 501
- Development seed command
- Angular inventory table, borrower form, local mock borrow and return

JSON contract:

```json
{
  "id": 1,
  "name": "Dell Latitude 7450",
  "category": "Ordinateur portable",
  "available": true,
  "borrowerFirstName": null,
  "borrowerLastName": null,
  "borrowedAt": null,
  "lastReturnedAt": null
}
```

Dates use `YYYY-MM-DD`.

## Intentionally missing functionality

Backend, reserved for later PRs:

- Borrowing and returning business rules
- Equipment availability validation
- Borrower name validation
- Borrowing and returning state transitions
- Transactional business operations
- Comprehensive HTTP error handling
- OpenAPI documentation and Swagger UI

Frontend, reserved for later PRs:

- HTTP communication with the backend
- `HttpClient` equipment services
- OpenAPI-generated clients
- Backend error handling
- Internationalization
- Advanced state management libraries

## Known limitations

- Borrow and return API calls return `501 Not Implemented`
- The Angular UI is independent of the API and uses mock data
- The UI is French only
- There is no authentication
- SQLite is used for local development

## Planned development roadmap

- **PR #1 — Equipment business logic:** implement borrowing and returning, validation, business errors and transactional consistency so the corresponding tests pass
- **PR #2 — Architecture diagnosis and refactoring:** analyse the Go architecture and improve separation of concerns where justified, without changing behaviour
- **PR #3 — REST API and OpenAPI:** complete the REST contract, status codes, validation, OpenAPI documentation and Swagger UI
- **PR #4 — Frontend and backend integration:** replace the Angular mock service with `HttpClient`, handle loading and backend errors, verify end-to-end borrow and return
- **PR #5 — Frontend refinement:** improve component architecture, add internationalization and accessibility, strengthen frontend tests

## Git workflow

- `main`: stable project baseline
- `develop`: integration branch
- Feature branches such as `feature/0-foundation` for subsequent pull requests
