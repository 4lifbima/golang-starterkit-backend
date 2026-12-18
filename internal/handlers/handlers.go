package handlers

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"

	"golang-starterkit-backend/internal/data"
	"golang-starterkit-backend/internal/models"
)

const (
	contentTypeJSON   = "application/json; charset=utf-8"
	fallbackErrorBody = `{"success":false,"message":"Terjadi kesalahan pada server","data":null}` + "\n"
)

// GetRoot menangani GET / dan mengembalikan informasi dasar aplikasi.
func GetRoot(w http.ResponseWriter, _ *http.Request) {
	writeSuccess(w, http.StatusOK, "Selamat datang di Golang Starter Kit Backend", data.GetAppInfo())
}

// GetDocs menangani GET /api/v1/docs dan mengembalikan dokumentasi umum API.
func GetDocs(w http.ResponseWriter, _ *http.Request) {
	writeSuccess(w, http.StatusOK, "Dokumentasi API berhasil diambil", data.GetDocumentation())
}

// GetGuides menangani GET /api/v1/guides dan mengembalikan kumpulan panduan backend.
func GetGuides(w http.ResponseWriter, _ *http.Request) {
	writeSuccess(w, http.StatusOK, "Panduan berhasil diambil", data.GetGuides())
}

// GetHTTPMethods menangani GET /api/v1/http-methods dan mengembalikan daftar HTTP methods.
func GetHTTPMethods(w http.ResponseWriter, _ *http.Request) {
	writeSuccess(w, http.StatusOK, "HTTP methods berhasil diambil", data.GetHTTPMethods())
}

// GetStatusCodes menangani GET /api/v1/status-codes dan mengembalikan daftar HTTP status codes.
func GetStatusCodes(w http.ResponseWriter, _ *http.Request) {
	writeSuccess(w, http.StatusOK, "HTTP status codes berhasil diambil", data.GetStatusCodes())
}

// GetAbout menangani GET /api/v1/about dan mengembalikan informasi proyek.
func GetAbout(w http.ResponseWriter, _ *http.Request) {
	writeSuccess(w, http.StatusOK, "Informasi proyek berhasil diambil", data.GetAboutInfo())
}

// BadRequest mengembalikan respons JSON 400 Bad Request.
func BadRequest(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusBadRequest, "Permintaan tidak valid")
}

// NotFound mengembalikan respons JSON 404 Not Found untuk endpoint yang tidak terdaftar.
func NotFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "Endpoint tidak ditemukan")
}

// MethodNotAllowed mengembalikan respons JSON 405 Method Not Allowed untuk method yang tidak didukung.
func MethodNotAllowed(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Allow", http.MethodGet)
	writeError(w, http.StatusMethodNotAllowed, "Method tidak didukung")
}

// InternalServerError mengembalikan respons JSON 500 Internal Server Error tanpa detail internal.
func InternalServerError(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusInternalServerError, "Terjadi kesalahan pada server")
}

func writeSuccess(w http.ResponseWriter, statusCode int, message string, payload interface{}) {
	writeJSON(w, statusCode, models.APIResponse{
		Success: true,
		Message: message,
		Data:    payload,
	})
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, models.APIResponse{
		Success: false,
		Message: message,
		Data:    nil,
	})
}

func writeJSON(w http.ResponseWriter, statusCode int, response models.APIResponse) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(response); err != nil {
		log.Printf("gagal melakukan encoding respons JSON: %v", err)
		w.Header().Set("Content-Type", contentTypeJSON)
		w.WriteHeader(http.StatusInternalServerError)
		if _, writeErr := w.Write([]byte(fallbackErrorBody)); writeErr != nil {
			log.Printf("gagal menulis respons error fallback: %v", writeErr)
		}
		return
	}

	w.Header().Set("Content-Type", contentTypeJSON)
	w.WriteHeader(statusCode)
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Printf("gagal menulis respons JSON: %v", err)
	}
}

