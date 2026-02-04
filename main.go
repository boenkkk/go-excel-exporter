package main

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/sijms/go-ora/v2"
	"github.com/xuri/excelize/v2"
)

const (
	MaxRowsPerSheet = 1048575 // Excel's limit is 1,048,576. Leaving 1 for header.
)

type Exporter struct {
	DB *sql.DB
}

func NewExporter(connStr string) (*Exporter, error) {
	db, err := sql.Open("oracle", connStr)
	if err != nil {
		return nil, err
	}
	// Optimize connection for large data
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	return &Exporter{DB: db}, nil
}

func (e *Exporter) ExportToExcel(query string, filename string) error {
	rows, err := e.DB.Query(query)
	if err != nil {
		return fmt.Errorf("query error: %v", err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("columns error: %v", err)
	}

	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			log.Printf("Error closing file: %v", err)
		}
	}()

	var sw *excelize.StreamWriter
	sheetCount := 1
	rowCountInSheet := 0
	totalCount := 0

	start := time.Now()

	// Prepare header
	header := make([]interface{}, len(columns))
	for i, col := range columns {
		header[i] = col
	}

	values := make([]interface{}, len(columns))
	scanArgs := make([]interface{}, len(columns))
	for i := range values {
		scanArgs[i] = &values[i]
	}

	for rows.Next() {
		if sw == nil || rowCountInSheet >= MaxRowsPerSheet {
			if sw != nil {
				if err := sw.Flush(); err != nil {
					return fmt.Errorf("flush error: %v", err)
				}
			}

			sheetName := "Sheet" + strconv.Itoa(sheetCount)
			if sheetCount > 1 {
				f.NewSheet(sheetName)
			}

			var err error
			sw, err = f.NewStreamWriter(sheetName)
			if err != nil {
				return fmt.Errorf("stream writer error: %v", err)
			}

			// Write header to new sheet
			if err := sw.SetRow("A1", header); err != nil {
				return fmt.Errorf("header write error: %v", err)
			}

			sheetCount++
			rowCountInSheet = 1 // Already wrote header
		}

		if err := rows.Scan(scanArgs...); err != nil {
			return fmt.Errorf("scan error: %v", err)
		}

		rowValues := make([]interface{}, len(columns))
		for i, v := range values {
			switch t := v.(type) {
			case []byte:
				rowValues[i] = string(t)
			default:
				rowValues[i] = t
			}
		}

		cell, _ := excelize.CoordinatesToCellName(1, rowCountInSheet+1)
		if err := sw.SetRow(cell, rowValues); err != nil {
			return fmt.Errorf("row write error: %v", err)
		}

		rowCountInSheet++
		totalCount++

		fmt.Printf("\rExported %d rows...", totalCount)
	}

	fmt.Println() // New line after progress loop

	if sw != nil {
		if err := sw.Flush(); err != nil {
			return fmt.Errorf("flush error: %v", err)
		}
	}

	// Delete default Sheet1 if we created others and it's empty (though we used Sheet1 first)
	// In this implementation, Sheet1 is used first.

	if err := f.SaveAs(filename); err != nil {
		return fmt.Errorf("save error: %v", err)
	}

	log.Printf("Successfully exported %d rows in %v to %s", totalCount, time.Since(start), filename)
	return nil
}

func main() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: .env file not found, using system environment variables")
	}

	connStr := os.Getenv("DB_URL")
	if connStr == "" {
		log.Fatalf("DB_URL not set in environment")
	}

	// Generate output filename: export_result-datetime.xlsx
	timestamp := time.Now().Format("20060102150405")
	outputFile := fmt.Sprintf("export_result-%s.xlsx", timestamp)

	// Load SQL from statement.sql
	queryBytes, err := ioutil.ReadFile("statement.sql")
	if err != nil {
		log.Fatalf("Failed to read statement.sql: %v", err)
	}
	query := string(queryBytes)

	exporter, err := NewExporter(connStr)
	if err != nil {
		log.Fatalf("Failed to connect to Oracle: %v", err)
	}
	defer exporter.DB.Close()

	// Ping to verify connection
	if err := exporter.DB.Ping(); err != nil {
		log.Fatalf("Failed to ping Oracle: %v", err)
	}

	// Export to Excel
	err = exporter.ExportToExcel(query, outputFile)

	if err != nil {
		log.Fatalf("Export failed: %v", err)
	}
}
