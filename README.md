# chi-pay

A Go learning project serving as a foundation for mastering the language.

## Project Structure

```
chi-pay/
├── cmd/
│   └── chi-pay/     # Application entry point
├── internal/        # Private packages (not importable by other modules)
│   └── app/
├── pkg/             # Shared library code (reusable across the project)
├── go.mod           # Go module definition
└── README.md
```

### Directory Purposes

- **cmd/chi-pay/** — Contains the `main` package and `main()` function. Go convention: one executable per subdirectory under `cmd/`.
- **internal/** — Code here cannot be imported by other Go modules. Go enforces this at the compiler level—great for encapsulating implementation details.
- **pkg/** — Public, reusable packages. Use when code might be shared with other projects or as a clear "public API" boundary.

## Running the Project

```bash
go run ./cmd/chi-pay
```

Or build a binary:

```bash
go build -o chi-pay ./cmd/chi-pay
```
