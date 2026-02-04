# Oracle Data Exporter

High-efficiency Go service for exporting large datasets (1M+ rows) from Oracle Database to Excel (.xlsx).

## Features

- **Efficient Excel Export**: Uses `excelize` streaming API to minimize memory usage for large datasets.
- **Multi-Sheet Support**: Automatically splits data into multiple sheets when the Excel row limit (1,048,576 rows) is reached.
- **Pure Go Oracle Driver**: Uses `go-ora`, no Oracle Instant Client required.
- **Environment Configuration**: Easy setup via `.env` file.
- **SQL File**: Load your SQL queries from a dedicated `statement.sql` file.

## Project Structure

```text
.
├── .env                  # Environment variables (DB connection)
├── .env-sample           # Sample environment file
├── .gitignore            # Git ignore rules
├── go.mod                # Go module definition
├── go.sum                # Go dependencies checksums
├── main.go               # Main application logic
├── README.md             # Project documentation
└── statement.sql         # SQL query to execute
```

## Prerequisites

- Go 1.25 or later
- Access to an Oracle Database

## Installation

1. Clone the repository or copy the source files.
2. Install dependencies:
   ```bash
   go mod tidy
   ```
3. Build the application:
   ```bash
   go build -o exporter
   ```

## Configuration

The service is configured using two files:

### 1. `.env` file
Create a `.env` file in the root directory with the database connection (see `.env-sample` for reference):

```env
# Database connection string
# Format: oracle://user:pass@host:port/service_name
DB_URL=oracle://username:password@localhost:1521/xe
```

### 2. `statement.sql`
Place your SQL query in `statement.sql`. The service will execute this exact statement:

```sql
SELECT * FROM shchema.table
```

## Usage

Once configured, simply run the compiled binary:

```bash
./exporter
```

The service will:
1. Load credentials from `.env`.
2. Read the query from `statement.sql`.
3. Connect to Oracle and stream the results to an Excel file (e.g., `export_result-20260204162800.xlsx`).
4. Display real-time progress for each row exported.

## Technical Details

- **Memory Management**: The service uses streaming writes, meaning it doesn't load the entire result set into memory. It's safe for multi-million row exports.
- **Real-time Progress**: The console displays the current row count being processed, providing feedback during long-running exports.
- **Automatic Sheet Rotation**: When a sheet reaches the maximum allowed rows (1,048,575 rows plus 1 header row), a new sheet is automatically created to continue the export.

## License

MIT License - feel free to use and modify.
