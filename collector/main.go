package main

import (
    "bytes"
    "database/sql"
    "encoding/binary"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
    "path/filepath"
    "strconv"
    "strings"
    "time"

    _ "github.com/go-sql-driver/mysql"
    "github.com/goburrow/modbus"
)

type voltagePayload struct {
    UPSID     int     `json:"ups_id"`
    Voltage   float32 `json:"voltage"`
    Timestamp string  `json:"timestamp"`
}

func getenv(key, def string) string {
    v := os.Getenv(key)
    if v == "" {
        return def
    }
    return v
}

func mustAtoi(name, v string) int {
    n, err := strconv.Atoi(v)
    if err != nil {
        log.Fatalf("invalid %s: %v", name, err)
    }
    return n
}

func setupLogger(logPath string) {
    if logPath == "" {
        log.SetFlags(log.LstdFlags | log.Lmicroseconds)
        return
    }
    if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
        log.Fatalf("failed to create log dir: %v", err)
    }
    f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
    if err != nil {
        log.Fatalf("failed to open log file: %v", err)
    }
    log.SetOutput(f)
    log.SetFlags(log.LstdFlags | log.Lmicroseconds)
}

func main() {
    modbusHost := getenv("MODBUS_HOST", "host.docker.internal")
    modbusPort := getenv("MODBUS_PORT", "502")
    upsIDsRaw := getenv("UPS_IDS", "1,2,3")
    apiURL := getenv("API_URL", "")
    intervalSec := mustAtoi("INTERVAL", getenv("INTERVAL", "5"))
    logPath := getenv("LOG_PATH", "")
    dbHost := getenv("DB_HOST", "db")
    dbPort := getenv("DB_PORT", "3306")
    dbName := getenv("DB_NAME", "upsdb")
    dbUser := getenv("DB_USER", "ups")
    dbPass := getenv("DB_PASS", "upspassword")

    setupLogger(logPath)
    log.Printf("collector starting: modbus=%s:%s ids=%s interval=%ds api=%s db=%s:%s/%s", modbusHost, modbusPort, upsIDsRaw, intervalSec, apiURL, dbHost, dbPort, dbName)

    // Parse UPS IDs
    var upsIDs []int
    for _, s := range strings.Split(upsIDsRaw, ",") {
        s = strings.TrimSpace(s)
        if s == "" {
            continue
        }
        upsIDs = append(upsIDs, mustAtoi("UPS_IDS item", s))
    }
    if len(upsIDs) == 0 {
        log.Fatalf("no UPS IDs provided")
    }

    // Setup Modbus TCP handler
    address := fmt.Sprintf("%s:%s", modbusHost, modbusPort)
    handler := modbus.NewTCPClientHandler(address)
    handler.Timeout = 2 * time.Second
    // TCP keepalive improves stability over flaky connections
    handler.IdleTimeout = 30 * time.Second

    // Do not exit on initial connection failure; we'll attempt to connect per cycle
    // This makes the service resilient to late Modbus server startup
    _ = handler.Connect()
    defer handler.Close()

    client := modbus.NewClient(handler)
    httpClient := &http.Client{Timeout: 3 * time.Second}

    // Prepare MySQL connection (optional if API_URL empty or failing)
    dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci", dbUser, dbPass, dbHost, dbPort, dbName)
    db, err := sql.Open("mysql", dsn)
    if err != nil {
        log.Printf("mysql open error: %v", err)
    } else {
        db.SetConnMaxLifetime(5 * time.Minute)
        db.SetMaxOpenConns(5)
        db.SetMaxIdleConns(5)
    }

    ticker := time.NewTicker(time.Duration(intervalSec) * time.Second)
    defer ticker.Stop()

    // Do an immediate cycle before waiting for the first tick
    readAndSendCycle(client, handler, upsIDs, httpClient, apiURL, db)

    for range ticker.C {
        readAndSendCycle(client, handler, upsIDs, httpClient, apiURL, db)
    }
}

func readAndSendCycle(client modbus.Client, handler *modbus.TCPClientHandler, upsIDs []int, httpClient *http.Client, apiURL string, db *sql.DB) {
    for _, id := range upsIDs {
        handler.SlaveId = byte(id)
        // Ensure connection (safe to call repeatedly)
        if err := handler.Connect(); err != nil {
            log.Printf("[UPS %d] modbus connect error: %v", id, err)
            // force reconnect on next attempt
            _ = handler.Close()
            continue
        }
        // Read 1 holding register at address 0
        results, err := client.ReadHoldingRegisters(0, 1)
        if err != nil {
            log.Printf("[UPS %d] modbus read error: %v", id, err)
            // drop connection so the next cycle reconnects cleanly
            _ = handler.Close()
            continue
        }
        if len(results) < 2 {
            log.Printf("[UPS %d] unexpected result length: %d", id, len(results))
            continue
        }
        raw := binary.BigEndian.Uint16(results)
        voltage := float32(raw) / 10.0

        // Prefer direct MySQL insert; fallback to API if configured
        inserted := false
        if db != nil {
            if _, err := db.Exec("INSERT INTO voltages (ups_id, voltage, timestamp) VALUES (?, ?, ?)", id, voltage, time.Now().UTC()); err != nil {
                log.Printf("[UPS %d] mysql insert error: %v", id, err)
            } else {
                log.Printf("[UPS %d] sent to MySQL voltage=%.1fV", id, voltage)
                inserted = true
            }
        }

        if !inserted && apiURL != "" {
            payload := voltagePayload{
                UPSID:     id,
                Voltage:   voltage,
                Timestamp: time.Now().UTC().Format(time.RFC3339),
            }

            buf := new(bytes.Buffer)
            if err := json.NewEncoder(buf).Encode(payload); err != nil {
                log.Printf("[UPS %d] json encode error: %v", id, err)
                continue
            }

            req, err := http.NewRequest(http.MethodPost, apiURL, buf)
            if err != nil {
                log.Printf("[UPS %d] create request error: %v", id, err)
                continue
            }
            req.Header.Set("Content-Type", "application/json")

            resp, err := httpClient.Do(req)
            if err != nil {
                log.Printf("[UPS %d] http post error: %v", id, err)
                continue
            }
            _ = resp.Body.Close()

            if resp.StatusCode < 200 || resp.StatusCode >= 300 {
                log.Printf("[UPS %d] api responded with status %s", id, resp.Status)
                continue
            }
            log.Printf("[UPS %d] sent via API voltage=%.1fV", id, voltage)
        }
    }
}


