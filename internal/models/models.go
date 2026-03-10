package models

import "fmt"

// LoginRequest is the payload for POST /api/accounts/login.
type LoginRequest struct {
	UserName string `json:"userName"`
	Password string `json:"password"`
}

// LoginResponse is the response from POST /api/accounts/login.
type LoginResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    int    `json:"expiresIn"`
}

// Site represents a charging site from GET /api/sites.
type Site struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ReportType describes one of the available report categories.
type ReportType struct {
	ID       int
	Name     string
	FileType string // "csv", "xlsx", or "pdf"
}

// Extension returns the lowercase file extension for this report type.
func (r ReportType) Extension() string {
	return r.FileType
}

// Label returns a human-readable label like "User Summary (CSV)".
func (r ReportType) Label() string {
	return fmt.Sprintf("%s (%s)", r.Name, r.FileType)
}

// ReportTypes is the full list of available report categories.
var ReportTypes = []ReportType{
	{0, "User Summary", "csv"},
	{1, "User Detailed", "csv"},
	{2, "Charger Summary", "csv"},
	{3, "Charger Detailed", "csv"},
	{4, "User Summary", "xlsx"},
	{5, "User Detailed", "xlsx"},
	{6, "Charger Summary", "xlsx"},
	{7, "Charger Detailed", "xlsx"},
	{8, "User Summary", "pdf"},
	{9, "User Detailed", "pdf"},
	{10, "Charger Summary", "pdf"},
	{11, "Charger Detailed", "pdf"},
	{12, "Easee Key Summary", "pdf"},
	{13, "Easee Key Detailed", "pdf"},
	{14, "Easee Key Summary", "csv"},
	{15, "Easee Key Detailed", "csv"},
	{16, "Easee Key Summary", "xlsx"},
	{17, "Easee Key Detailed", "xlsx"},
	{18, "Energy Summary", "csv"},
	{19, "Energy Summary", "pdf"},
	{20, "Energy Summary", "xlsx"},
}

// ReportTypeByID returns the ReportType for the given category ID, or false.
func ReportTypeByID(id int) (ReportType, bool) {
	for _, rt := range ReportTypes {
		if rt.ID == id {
			return rt, true
		}
	}
	return ReportType{}, false
}
