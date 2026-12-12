package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"coraza-lab/internal/api"
	"coraza-lab/internal/examples"
	"coraza-lab/internal/model"
)

func TestAPI(t *testing.T) {
	router := api.New(fstest.MapFS{
		"index.html": {Data: []byte("<title>Coraza Lab</title>")},
		"styles.css": {Data: []byte("body {}")},
		"js/app.js":  {Data: []byte("export {}")},
	})
	call := func(method, path, content string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(content))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	for path, text := range map[string]string{
		"/": "<title>Coraza Lab</title>", "/styles.css": "body {}", "/js/app.js": "export {}",
		"/api/meta": `"defaults"`, "/api/examples": `"method-policy"`, "/healthz": `"status":"ok"`,
	} {
		w := call(http.MethodGet, path, "")
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), text) {
			t.Errorf("GET %s => %d %s", path, w.Code, w.Body)
		}
	}
	for _, test := range []struct {
		name string
		path string
		body string
		want int
	}{
		{"malformed json", "/api/validate", "{", http.StatusBadRequest},
		{"trailing json", "/api/validate", `{"config":{"mode":"custom"}} {}`, http.StatusBadRequest},
		{"config only", "/api/validate", `{"config":{"mode":"custom","directives":"SecRuleEngine On"}}`, http.StatusOK},
		{"invalid config", "/api/validate", `{"config":{"mode":"custom","directives":"SecNotReal On"}}`, http.StatusUnprocessableEntity},
		{"missing request", "/api/evaluate", `{"config":{"mode":"custom"}}`, http.StatusBadRequest},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := call(http.MethodPost, test.path, test.body)
			if w.Code != test.want {
				t.Fatalf("got %d, want %d: %s", w.Code, test.want, w.Body)
			}
		})
	}
	input := examples.Defaults()
	input.Request.Method = "PROPFIND"
	w := call(http.MethodPost, "/api/evaluate", encode(t, input))
	var result model.Result
	if err := json.NewDecoder(bytes.NewReader(w.Body.Bytes())).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || result.Outcome != "blocked" || result.Interruption == nil || result.Interruption.Status != http.StatusForbidden {
		t.Fatalf("expected API 200 with WAF 403, got %d %s", w.Code, w.Body)
	}
	input.Request.Body = model.Body{Encoding: "base64", Content: "not base64"}
	w = call(http.MethodPost, "/api/evaluate", encode(t, input))
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "request.body.content") {
		t.Fatalf("expected Base64 input error, got %d %s", w.Code, w.Body)
	}
}

func encode(t *testing.T, value any) string {
	t.Helper()
	b, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
