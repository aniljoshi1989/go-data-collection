package main

import (
    "database/sql"
    "fmt"
    "log"
    "os"
    "strings"
    "time"

    _ "github.com/go-sql-driver/mysql"
)

func main() {
    // Replace with your actual MySQL connection string
    dsn := "root:Root@1234@tcp(127.0.0.1:3306)/mysql"

    // Connect to the database
    db, err := sql.Open("mysql", dsn)
    if err != nil {
        log.Fatalf("Failed to connect to the database: %v", err)
    }
    defer db.Close()

    // Verify the connection
    if err = db.Ping(); err != nil {
        log.Fatalf("Could not ping the database: %v", err)
    }

    fmt.Println("Successfully connected to MySQL! Starting data collection...")

    // Define the total duration for the data collection (1 minute)
    duration := 1 * time.Minute
    // Define the interval for each data point (every 1 second)
    interval := 1 * time.Second

    // Start a ticker for the interval and a timer for the total duration
    ticker := time.NewTicker(interval)
    defer ticker.Stop()
    done := time.After(duration)

    // Loop for the specified duration
Loop:
    for {
        select {
        case <-done:
            break Loop // Exit the loop when the duration is over
        case t := <-ticker.C:
            // Query all global status variables
            rows, err := db.Query("SHOW GLOBAL STATUS")
            if err != nil {
                log.Printf("Failed to query status: %v", err)
                continue
            }
            defer rows.Close()

            // Build the data string for this snapshot
            var sb strings.Builder
            sb.WriteString(fmt.Sprintf("--- Snapshot at %s ---\n", t.Format(time.RFC3339)))

            for rows.Next() {
                var variableName string
                var value string
                if err := rows.Scan(&variableName, &value); err != nil {
                    log.Printf("Failed to scan row: %v", err)
                    continue
                }
                sb.WriteString(fmt.Sprintf("%s = %s\n", variableName, value))
            }

            // Generate a unique filename with a timestamp
            timestamp := t.Format("2006-01-02_15-04-05")
            filename := fmt.Sprintf("mysql_status_%s.txt", timestamp)

            // Create and write to the file immediately
            file, err := os.Create(filename)
            if err != nil {
                log.Printf("Failed to create file %s: %v", filename, err)
                continue
            }
            defer file.Close() // Make sure the file is closed

            _, err = file.WriteString(sb.String())
            if err != nil {
                log.Printf("Failed to write to file %s: %v", filename, err)
            }
            fmt.Printf("Data snapshot saved to %s\n", filename)
        }
    }

    fmt.Printf("\nData collection finished. Total files created: %d\n", int(duration.Seconds()))
}