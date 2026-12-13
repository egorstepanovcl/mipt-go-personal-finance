package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// Запускается явно против отдельного тестового стенда; сохраняет тестовые данные.
func TestContainerAPI(t *testing.T) {
	base := os.Getenv("CONTAINER_TEST_URL")
	if base == "" {
		t.Skip("set CONTAINER_TEST_URL for an isolated running gateway")
	}
	client := &http.Client{Timeout: 5 * time.Second}
	call := func(method, path, body string, status int) []byte {
		t.Helper()
		req, err := http.NewRequest(method, base+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			t.Fatalf("%s %s: %d %s", method, path, res.StatusCode, data)
		}
		return data
	}
	if string(call("GET", "/ping", "", 200)) != "pong" {
		t.Fatal("unexpected ping")
	}
	category := fmt.Sprintf("docker-%d", time.Now().UnixNano())
	call("POST", "/api/budgets", fmt.Sprintf(`{"category":%q,"limit":100}`, category), 201)
	if !bytes.Contains(call("GET", "/api/budgets", "", 200), []byte(category)) {
		t.Fatal("budget not saved")
	}
	tx := fmt.Sprintf(`{"category":%q,"amount":60,"date":"2042-01-01"}`, category)
	call("POST", "/api/transactions", tx, 201)
	call("POST", "/api/transactions", tx, 409)
	call("POST", "/api/transactions", fmt.Sprintf(`{"category":%q,"amount":0,"date":"2042-01-01"}`, category), 400)
	if !bytes.Contains(call("GET", "/api/transactions", "", 200), []byte(category)) {
		t.Fatal("transaction not saved")
	}
	valid := fmt.Sprintf(`{"category":%q,"amount":30,"date":"2042-01-01"}`, category)
	data := call("POST", "/api/transactions/bulk?workers=4", "["+valid+","+tx+"]", 200)
	var summary struct{ Accepted, Rejected int }
	if err := json.Unmarshal(data, &summary); err != nil {
		t.Fatal(err)
	}
	if summary.Accepted != 1 || summary.Rejected != 1 {
		t.Fatalf("bulk: %s", data)
	}
	data = call("GET", "/api/reports/summary?from=2042-01-01&to=2042-01-31", "", 200)
	var report struct{ Total int64 }
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if report.Total < 90 {
		t.Fatalf("unexpected report: %s", data)
	}
}
