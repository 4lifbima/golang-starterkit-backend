package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"golang-starterkit-backend/internal/models"
)

const expectedContentType = "application/json; charset=utf-8"

type typedResponse[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

func performRequest(handler http.Handler, method, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func assertStatusAndContentType(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status code = %d, want %d (body: %s)", rec.Code, wantStatus, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != expectedContentType {
		t.Fatalf("Content-Type = %q, want %q", got, expectedContentType)
	}
}

func assertKeyIsNull(t *testing.T, raw []byte, key string) {
	t.Helper()
	var obj map[string]interface{}
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("gagal decode JSON object: %v", err)
	}
	val, exists := obj[key]
	if !exists {
		t.Fatalf("field %q tidak ditemukan pada JSON: %s", key, string(raw))
	}
	if val != nil {
		t.Fatalf("field %q = %#v, want nil", key, val)
	}
}

func TestGetRoot(t *testing.T) {
	router := NewRouter()
	rec := performRequest(router, http.MethodGet, "/")
	assertStatusAndContentType(t, rec, http.StatusOK)

	var got typedResponse[models.AppInfo]
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("gagal decode respons JSON: %v", err)
	}

	want := typedResponse[models.AppInfo]{
		Success: true,
		Message: "Selamat datang di Golang Starter Kit Backend",
		Data: models.AppInfo{
			Name:        "golang-starterkit-backend",
			Description: "REST API dokumentasi dan panduan backend menggunakan Golang",
			Version:     "1.0.0",
			Language:    "Go",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("respons = %+v, want %+v", got, want)
	}
}

func TestGetDocs(t *testing.T) {
	router := NewRouter()
	rec := performRequest(router, http.MethodGet, "/api/v1/docs")
	assertStatusAndContentType(t, rec, http.StatusOK)

	var got typedResponse[models.Documentation]
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("gagal decode respons JSON: %v", err)
	}

	want := typedResponse[models.Documentation]{
		Success: true,
		Message: "Dokumentasi API berhasil diambil",
		Data: models.Documentation{
			Title:   "Dokumentasi Golang Backend",
			Content: "API merupakan antarmuka yang memungkinkan komunikasi antar aplikasi.",
			Topics: []string{
				"REST API",
				"HTTP Methods",
				"HTTP Status Codes",
				"JSON Response",
			},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("respons = %+v, want %+v", got, want)
	}
}

func TestGetGuides(t *testing.T) {
	router := NewRouter()
	rec := performRequest(router, http.MethodGet, "/api/v1/guides")
	assertStatusAndContentType(t, rec, http.StatusOK)

	var got typedResponse[[]models.Guide]
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("gagal decode respons JSON: %v", err)
	}

	want := typedResponse[[]models.Guide]{
		Success: true,
		Message: "Panduan berhasil diambil",
		Data: []models.Guide{
			{
				ID:      1,
				Title:   "Pengenalan REST API",
				Content: "REST API merupakan arsitektur komunikasi berbasis HTTP.",
			},
			{
				ID:      2,
				Title:   "Pengenalan Golang",
				Content: "Golang merupakan bahasa pemrograman yang dikembangkan oleh Google.",
			},
			{
				ID:      3,
				Title:   "Struktur Backend",
				Content: "Struktur backend membantu mengorganisasi kode agar lebih mudah dikelola.",
			},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("respons = %+v, want %+v", got, want)
	}
}

func TestGetHTTPMethods(t *testing.T) {
	router := NewRouter()
	rec := performRequest(router, http.MethodGet, "/api/v1/http-methods")
	assertStatusAndContentType(t, rec, http.StatusOK)

	var got typedResponse[[]models.HTTPMethod]
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("gagal decode respons JSON: %v", err)
	}

	want := typedResponse[[]models.HTTPMethod]{
		Success: true,
		Message: "HTTP methods berhasil diambil",
		Data: []models.HTTPMethod{
			{Method: "GET", Description: "Mengambil atau membaca data."},
			{Method: "POST", Description: "Mengirim atau membuat data baru."},
			{Method: "PUT", Description: "Memperbarui seluruh representasi data."},
			{Method: "PATCH", Description: "Memperbarui sebagian data."},
			{Method: "DELETE", Description: "Menghapus data."},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("respons = %+v, want %+v", got, want)
	}
}

func TestGetStatusCodes(t *testing.T) {
	router := NewRouter()
	rec := performRequest(router, http.MethodGet, "/api/v1/status-codes")
	assertStatusAndContentType(t, rec, http.StatusOK)

	var got typedResponse[[]models.StatusCode]
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("gagal decode respons JSON: %v", err)
	}

	want := typedResponse[[]models.StatusCode]{
		Success: true,
		Message: "HTTP status codes berhasil diambil",
		Data: []models.StatusCode{
			{Code: 200, Name: "OK", Description: "Permintaan berhasil diproses."},
			{Code: 201, Name: "Created", Description: "Resource berhasil dibuat."},
			{Code: 400, Name: "Bad Request", Description: "Permintaan tidak valid."},
			{Code: 401, Name: "Unauthorized", Description: "Autentikasi diperlukan."},
			{Code: 403, Name: "Forbidden", Description: "Akses ditolak."},
			{Code: 404, Name: "Not Found", Description: "Resource tidak ditemukan."},
			{Code: 500, Name: "Internal Server Error", Description: "Terjadi kesalahan pada server."},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("respons = %+v, want %+v", got, want)
	}
}

func TestGetAbout(t *testing.T) {
	router := NewRouter()
	rec := performRequest(router, http.MethodGet, "/api/v1/about")
	assertStatusAndContentType(t, rec, http.StatusOK)

	var got typedResponse[models.AboutInfo]
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("gagal decode respons JSON: %v", err)
	}

	want := typedResponse[models.AboutInfo]{
		Success: true,
		Message: "Informasi proyek berhasil diambil",
		Data: models.AboutInfo{
			Project:      "Golang Starter Kit Backend",
			Language:     "Go",
			Architecture: "REST API",
			Database:     nil,
			Framework:    "net/http",
			Storage:      "Static Content",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("respons = %+v, want %+v", got, want)
	}

	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("gagal decode envelope JSON: %v", err)
	}
	assertKeyIsNull(t, envelope.Data, "database")
}

func TestNotFound(t *testing.T) {
	router := NewRouter()
	cases := []struct {
		method string
		path   string
	}{
		{method: http.MethodGet, path: "/tidak-ada"},
		{method: http.MethodGet, path: "/api/v1"},
		{method: http.MethodGet, path: "/api/v1/tidak-ada"},
		{method: http.MethodGet, path: "/api/v1/docs/"},
		{method: http.MethodPost, path: "/api/v1/tidak-ada"},
	}

	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			rec := performRequest(router, tc.method, tc.path)
			assertStatusAndContentType(t, rec, http.StatusNotFound)

			var got models.APIResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("gagal decode respons JSON: %v", err)
			}
			if got.Success {
				t.Fatalf("success = true, want false")
			}
			if got.Message != "Endpoint tidak ditemukan" {
				t.Fatalf("message = %q, want %q", got.Message, "Endpoint tidak ditemukan")
			}
			assertKeyIsNull(t, rec.Body.Bytes(), "data")
		})
	}
}

func TestMethodNotAllowed(t *testing.T) {
	router := NewRouter()
	paths := []string{
		"/",
		"/api/v1/docs",
		"/api/v1/guides",
		"/api/v1/http-methods",
		"/api/v1/status-codes",
		"/api/v1/about",
	}
	methods := []string{
		http.MethodPost,
		http.MethodPut,
		http.MethodPatch,
		http.MethodDelete,
	}

	for _, path := range paths {
		for _, method := range methods {
			t.Run(method+" "+path, func(t *testing.T) {
				rec := performRequest(router, method, path)
				assertStatusAndContentType(t, rec, http.StatusMethodNotAllowed)

				if allow := rec.Header().Get("Allow"); allow != http.MethodGet {
					t.Fatalf("Allow header = %q, want %q", allow, http.MethodGet)
				}

				var got models.APIResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("gagal decode respons JSON: %v", err)
				}
				if got.Success {
					t.Fatalf("success = true, want false")
				}
				if got.Message != "Method tidak didukung" {
					t.Fatalf("message = %q, want %q", got.Message, "Method tidak didukung")
				}
				assertKeyIsNull(t, rec.Body.Bytes(), "data")
			})
		}
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	handler := loggingMiddleware(recoveryMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("detail sensitif internal")
	})))

	rec := performRequest(handler, http.MethodGet, "/panic")
	assertStatusAndContentType(t, rec, http.StatusInternalServerError)

	body := rec.Body.String()
	if strings.Contains(body, "detail sensitif internal") {
		t.Fatalf("respons membocorkan detail panic internal: %s", body)
	}

	var got models.APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("gagal decode respons JSON: %v", err)
	}
	if got.Success {
		t.Fatalf("success = true, want false")
	}
	if got.Message != "Terjadi kesalahan pada server" {
		t.Fatalf("message = %q, want %q", got.Message, "Terjadi kesalahan pada server")
	}
	assertKeyIsNull(t, rec.Body.Bytes(), "data")
}

