package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"learnmysql/internal/handler"
)

func TestMakeProductCreateRoute(t *testing.T) {
	for _, id := range []string{"", "42"} {
		t.Run("id="+id, func(t *testing.T) {
			output, err := exec.Command("make", "-n", "prod-create", "sku=sku001", "name=apple", "category_id=1", "price_cents=10000", "stock=100", "id="+id, "BASE_URL=http://127.0.0.1:8080").CombinedOutput()
			if err != nil {
				t.Fatalf("make prod-create: %v\n%s", err, output)
			}
			match := regexp.MustCompile(`-X POST (\S+)`).FindSubmatch(output)
			if len(match) != 2 {
				t.Fatalf("missing POST URL:\n%s", output)
			}
			mux := http.NewServeMux()
			handler.RegisteProductRoutes(mux, nil)
			// Resolve the real route without executing a database write.
			_, pattern := mux.Handler(httptest.NewRequest(http.MethodPost, string(match[1]), nil))
			if pattern != "POST /products" {
				t.Fatalf("POST %s matched %q, want POST /products (unmatched requests return 404)", match[1], pattern)
			}
		})
	}
}

func TestMakeTransferRequest(t *testing.T) {
	output, err := exec.Command("make", "-n", "transfer", "1", "2", "100").CombinedOutput()
	if err != nil {
		t.Fatalf("make transfer: %v\n%s", err, output)
	}
	match := regexp.MustCompile(`-d '([^']+)'`).FindSubmatch(output)
	if len(match) != 2 {
		t.Fatalf("missing JSON payload in command:\n%s", output)
	}
	var input TransferInput
	if err := json.Unmarshal(match[1], &input); err != nil {
		t.Fatalf("decode transfer request: %v", err)
	}
	if input != (TransferInput{FromID: 1, ToID: 2, Cents: 100}) {
		t.Fatalf("unexpected transfer input: %+v", input)
	}
	if strings.Count(string(output), "curl ") != 1 {
		t.Fatalf("transfer arguments triggered extra requests:\n%s", output)
	}
}
