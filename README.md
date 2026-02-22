# URL Shortener

A fast and lightweight URL shortener service built with Go, Echo framework, and SQLite.

## Features

- Shorten long URLs into compact, shareable links
- Automatic duplicate URL detection
- Click tracking for analytics
- URL expiration support (7-day default)
- Base62 encoding for short, readable codes
- Request validation with custom validators
- SQLite database with transaction support
- Fast and efficient REST API

## Tech Stack

- **Language**: Go 1.25.5
- **Web Framework**: [Echo v5](https://echo.labstack.com/)
- **Database**: SQLite with [modernc.org/sqlite](https://gitlab.com/cznic/sqlite)
- **SQL Toolkit**: [SQLC](https://sqlc.dev/) for type-safe SQL queries
- **Migrations**: [Goose](https://github.com/pressly/goose) for database migrations
- **Validation**: [go-playground/validator](https://github.com/go-playground/validator)

## Project Structure

```
url-shortener/
├── db/
│   ├── migrations/
│   │   └── 001_init.sql       # Database schema
│   ├── queries/
│   │   └── links.sql          # SQL queries for SQLC
│   └── sqlc/                  # Auto-generated SQLC code
│       ├── db.go
│       ├── models.go
│       └── links.sql.go
├── handlers/
│   ├── handler.go             # Handler struct and constructor
│   ├── shorten.go             # URL shortening endpoint
│   ├── code.go                # Short code redirection
│   └── response.go            # Response types
├── main.go                    # Application entry point
├── conn.go                    # Database connection setup
├── utils.go                   # Base62 encoding & URL building
├── validator.go               # Custom validators
├── sqlc.yaml                  # SQLC configuration
├── .env                       # Environment variables
└── Makefile                   # Build and run commands
```

## Installation

### Prerequisites

- Go 1.25.5 or higher
- SQLite
- SQLC (for regenerating queries)
- Goose (for migrations)

### Setup

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd url-shortner
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Configure environment variables**

   Create a `.env` file in the root directory:
   ```env
   PORT=8080
   BASE_URL=http://localhost:8080
   ```

4. **Run the application**
   ```bash
   go run .
   ```

   The server will start on `http://localhost:8080`

## API Endpoints

### 1. Shorten URL

**Endpoint**: `POST /api/shorten`

**Request Body**:
```json
{
  "url": "https://example.com/very/long/url/that/needs/shortening"
}
```

**Response (New URL)**:
```json
{
  "ShortUrl": "http://localhost:8080/abc123",
  "ShortCode": "abc123",
  "Message": "short url created successfully"
}
```

**Response (Existing URL)**:
```json
{
  "ShortUrl": "http://localhost:8080/abc123",
  "ShortCode": "abc123",
  "Message": "link already existed"
}
```

### 2. Redirect to Original URL

**Endpoint**: `GET /:code`

**Example**: `GET /abc123`

Redirects to the original long URL.

### 3. Health Check

**Endpoint**: `GET /api/`

**Response**:
```
Hello, World!
```

## Database Schema

```sql
CREATE TABLE links (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    short_code  TEXT NOT NULL UNIQUE,
    long_url    TEXT NOT NULL UNIQUE,
    click_count INTEGER NOT NULL DEFAULT 0,
    expires_at  INTEGER,
    created_at  INTEGER NOT NULL DEFAULT (unixepoch())
);
```

## How It Works

1. **URL Submission**: User submits a long URL via POST request
2. **Duplicate Check**: System checks if URL already exists in database
3. **ID Generation**: If new, creates database entry and gets auto-incremented ID
4. **Base62 Encoding**: Encodes the ID into a short, URL-safe code
5. **Update**: Updates the database with the generated short code
6. **Response**: Returns the shortened URL to the user
7. **Redirection**: When accessing the short URL, redirects to original

### Base62 Encoding

The system uses Base62 encoding (0-9, a-z, A-Z) to convert numeric IDs into short codes:
- ID `1` → `1`
- ID `62` → `10`
- ID `3844` → `100`

This ensures short, human-readable URLs while maintaining uniqueness.

## Development

### Running Migrations

Migrations run automatically on startup. To run manually:

```bash
goose -dir db/migrations sqlite3 ./shortener.db up
```

### Regenerating SQLC Code

After modifying `db/queries/links.sql`:

```bash
sqlc generate
```

### Building for Production

```bash
go build -o url-shortener .
./url-shortener
```

## Error Handling

- **400 Bad Request**: Invalid URL format or missing required fields
- **500 Internal Server Error**: Database or server errors

All errors return appropriate HTTP status codes with descriptive messages.

## Environment Variables

| Variable   | Description                          | Default               |
|------------|--------------------------------------|-----------------------|
| `PORT`     | Server port                          | `8080`                |
| `BASE_URL` | Base URL for shortened links         | `http://localhost:8080` |

## Future Enhancements

- [ ] Custom short codes (vanity URLs)
- [ ] Analytics dashboard
- [ ] QR code generation
- [ ] Password-protected URLs
- [ ] Bulk URL shortening
- [ ] Rate limiting
- [ ] API authentication

## License

This project is open source and available under the [MIT License](LICENSE).

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Author

Built with ❤️ using Go and Echo framework.
