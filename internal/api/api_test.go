package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"prgo4/internal/model"
	"prgo4/internal/store"
)

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rd)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCRUDFlow(t *testing.T) {
	h := NewRouter(store.NewMemory())

	rec := do(h, http.MethodPost, "/api/v1/devices",
		`{"name":"Temp-Sensor-01","ip_address":"192.168.1.45","type":"sensor","status":"online"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST: очікувався 201, отримано %d", rec.Code)
	}
	var created model.Device
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("POST: некоректний JSON: %v", err)
	}
	if created.ID == "" {
		t.Fatal("POST: не згенеровано ID")
	}
	path := "/api/v1/devices/" + created.ID

	if rec := do(h, http.MethodGet, path, ""); rec.Code != http.StatusOK {
		t.Fatalf("GET by id: очікувався 200, отримано %d", rec.Code)
	}

	rec = do(h, http.MethodPut, path,
		`{"name":"Temp-Sensor-01-Updated","ip_address":"192.168.1.45","type":"sensor","status":"offline"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT: очікувався 200, отримано %d", rec.Code)
	}
	var updated model.Device
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	if updated.Status != "offline" || updated.ID != created.ID {
		t.Fatalf("PUT: некоректний результат %+v", updated)
	}

	rec = do(h, http.MethodGet, "/api/v1/devices", "")
	var list []model.Device
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if rec.Code != http.StatusOK || len(list) != 1 {
		t.Fatalf("GET list: код %d, елементів %d", rec.Code, len(list))
	}

	if rec := do(h, http.MethodDelete, path, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE: очікувався 204, отримано %d", rec.Code)
	}
	if rec := do(h, http.MethodGet, path, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("GET після DELETE: очікувався 404, отримано %d", rec.Code)
	}
}

func TestValidationAndNotFound(t *testing.T) {
	h := NewRouter(store.NewMemory())

	cases := []struct{ name, body string }{
		{"немає name", `{"ip_address":"10.0.0.1","type":"sensor"}`},
		{"некоректний IP", `{"name":"x","ip_address":"not-an-ip","type":"sensor"}`},
		{"невідомий статус", `{"name":"x","ip_address":"10.0.0.1","type":"sensor","status":"broken"}`},
		{"некоректний JSON", `{"name":`},
	}
	for _, c := range cases {
		if rec := do(h, http.MethodPost, "/api/v1/devices", c.body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: очікувався 400, отримано %d", c.name, rec.Code)
		}
	}

	rec := do(h, http.MethodPut, "/api/v1/devices/unknown",
		`{"name":"x","ip_address":"10.0.0.1","type":"sensor"}`)
	if rec.Code != http.StatusNotFound {
		t.Errorf("PUT невідомого ID: очікувався 404, отримано %d", rec.Code)
	}
	if rec := do(h, http.MethodDelete, "/api/v1/devices/unknown", ""); rec.Code != http.StatusNotFound {
		t.Errorf("DELETE невідомого ID: очікувався 404, отримано %d", rec.Code)
	}
}
