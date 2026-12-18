package models

// APIResponse merepresentasikan struktur standar respons JSON untuk seluruh endpoint.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// AppInfo merepresentasikan informasi dasar aplikasi pada endpoint root.
type AppInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
	Language    string `json:"language"`
}

// Documentation merepresentasikan dokumentasi umum proyek dan topik API.
type Documentation struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Topics  []string `json:"topics"`
}

// Guide merepresentasikan satu item panduan dasar pengembangan backend.
type Guide struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// HTTPMethod merepresentasikan informasi metode HTTP dalam REST API.
type HTTPMethod struct {
	Method      string `json:"method"`
	Description string `json:"description"`
}

// StatusCode merepresentasikan informasi kode status HTTP.
type StatusCode struct {
	Code        int    `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// AboutInfo merepresentasikan informasi mengenai proyek dan teknologi yang digunakan.
type AboutInfo struct {
	Project      string  `json:"project"`
	Language     string  `json:"language"`
	Architecture string  `json:"architecture"`
	Database     *string `json:"database"`
	Framework    string  `json:"framework"`
	Storage      string  `json:"storage"`
}

