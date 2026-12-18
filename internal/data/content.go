package data

import (
	"slices"

	"golang-starterkit-backend/internal/models"
)

var (
	appInfo = models.AppInfo{
		Name:        "golang-starterkit-backend",
		Description: "REST API dokumentasi dan panduan backend menggunakan Golang",
		Version:     "1.0.0",
		Language:    "Go",
	}

	documentation = models.Documentation{
		Title:   "Dokumentasi Golang Backend",
		Content: "API merupakan antarmuka yang memungkinkan komunikasi antar aplikasi.",
		Topics: []string{
			"REST API",
			"HTTP Methods",
			"HTTP Status Codes",
			"JSON Response",
		},
	}

	guides = []models.Guide{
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
	}

	httpMethods = []models.HTTPMethod{
		{
			Method:      "GET",
			Description: "Mengambil atau membaca data.",
		},
		{
			Method:      "POST",
			Description: "Mengirim atau membuat data baru.",
		},
		{
			Method:      "PUT",
			Description: "Memperbarui seluruh representasi data.",
		},
		{
			Method:      "PATCH",
			Description: "Memperbarui sebagian data.",
		},
		{
			Method:      "DELETE",
			Description: "Menghapus data.",
		},
	}

	statusCodes = []models.StatusCode{
		{
			Code:        200,
			Name:        "OK",
			Description: "Permintaan berhasil diproses.",
		},
		{
			Code:        201,
			Name:        "Created",
			Description: "Resource berhasil dibuat.",
		},
		{
			Code:        400,
			Name:        "Bad Request",
			Description: "Permintaan tidak valid.",
		},
		{
			Code:        401,
			Name:        "Unauthorized",
			Description: "Autentikasi diperlukan.",
		},
		{
			Code:        403,
			Name:        "Forbidden",
			Description: "Akses ditolak.",
		},
		{
			Code:        404,
			Name:        "Not Found",
			Description: "Resource tidak ditemukan.",
		},
		{
			Code:        500,
			Name:        "Internal Server Error",
			Description: "Terjadi kesalahan pada server.",
		},
	}

	aboutInfo = models.AboutInfo{
		Project:      "Golang Starter Kit Backend",
		Language:     "Go",
		Architecture: "REST API",
		Database:     nil,
		Framework:    "net/http",
		Storage:      "Static Content",
	}
)

// GetAppInfo mengembalikan salinan informasi dasar aplikasi.
func GetAppInfo() models.AppInfo {
	return appInfo
}

// GetDocumentation mengembalikan salinan dokumentasi umum proyek.
func GetDocumentation() models.Documentation {
	doc := documentation
	doc.Topics = slices.Clone(documentation.Topics)
	return doc
}

// GetGuides mengembalikan salinan daftar panduan dasar backend development.
func GetGuides() []models.Guide {
	return slices.Clone(guides)
}

// GetHTTPMethods mengembalikan salinan daftar informasi HTTP methods.
func GetHTTPMethods() []models.HTTPMethod {
	return slices.Clone(httpMethods)
}

// GetStatusCodes mengembalikan salinan daftar informasi HTTP status codes.
func GetStatusCodes() []models.StatusCode {
	return slices.Clone(statusCodes)
}

// GetAboutInfo mengembalikan salinan informasi proyek dan teknologi yang digunakan.
func GetAboutInfo() models.AboutInfo {
	return aboutInfo
}

