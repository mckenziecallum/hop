package server

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/mckenziecallum/hop/db"
)

//go:embed templates/*
var templateFS embed.FS

var templates *template.Template

func Start(addr string) error {
	var err error
	templates, err = template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		return fmt.Errorf("parsing templates: %w", err)
	}

	mux := http.NewServeMux()

	// Redirect endpoint
	mux.HandleFunc("/s/", handleRedirect)

	// UI
	mux.HandleFunc("/ui/", handleUI)
	mux.HandleFunc("/ui/create", handleUICreate)

	// API
	mux.HandleFunc("/api/links", handleAPILinks)
	mux.HandleFunc("/api/links/", handleAPILink)
	mux.HandleFunc("/api/profiles", handleAPIProfiles)
	mux.HandleFunc("/api/profiles/", handleAPIProfile)
	mux.HandleFunc("/api/export", handleAPIExport)
	mux.HandleFunc("/api/import", handleAPIImport)

	// Root redirects to UI
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/ui/", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	})

	return http.ListenAndServe(addr, mux)
}

func handleRedirect(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimPrefix(r.URL.Path, "/s/")
	if query == "" {
		http.Redirect(w, r, "/ui/", http.StatusFound)
		return
	}

	// Split into keyword and params
	parts := strings.SplitN(query, " ", -1)
	// Also handle URL-encoded spaces (%20 or +)
	if len(parts) == 1 {
		parts = strings.SplitN(query, "+", -1)
	}
	if len(parts) == 1 {
		parts = strings.SplitN(query, "%20", -1)
	}

	keyword := parts[0]
	params := parts[1:]

	link, err := db.ResolveLink(keyword)
	if err != nil {
		log.Printf("error resolving link: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if link == nil {
		renderNotFound(w, keyword)
		return
	}

	url := link.URL
	// Substitute parameters
	for i, param := range params {
		url = strings.ReplaceAll(url, fmt.Sprintf("{%d}", i+1), param)
	}
	// If there are leftover {n} placeholders, replace with empty
	for i := len(params) + 1; i <= 9; i++ {
		url = strings.ReplaceAll(url, fmt.Sprintf("{%d}", i), "")
	}

	http.Redirect(w, r, url, http.StatusFound)
}

func renderNotFound(w http.ResponseWriter, keyword string) {
	similar, _ := db.SimilarLinks(keyword)
	profiles, _ := db.GetProfiles()

	data := map[string]interface{}{
		"Keyword":  keyword,
		"Similar":  similar,
		"Profiles": profiles,
	}

	w.WriteHeader(http.StatusNotFound)
	templates.ExecuteTemplate(w, "notfound.html", data)
}

func handleUI(w http.ResponseWriter, r *http.Request) {
	profileFilter := r.URL.Query().Get("profile")
	links, _ := db.ListLinks(profileFilter)
	profiles, _ := db.GetProfiles()

	data := map[string]interface{}{
		"Links":         links,
		"Profiles":      profiles,
		"ActiveProfile": profileFilter,
	}
	templates.ExecuteTemplate(w, "ui.html", data)
}

func handleUICreate(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		keyword := r.FormValue("keyword")
		url := r.FormValue("url")
		profileID, _ := strconv.ParseInt(r.FormValue("profile_id"), 10, 64)

		if keyword != "" && url != "" && profileID > 0 {
			db.CreateLink(keyword, url, profileID)
		}
		http.Redirect(w, r, "/ui/", http.StatusFound)
		return
	}

	profiles, _ := db.GetProfiles()
	data := map[string]interface{}{
		"Profiles": profiles,
		"Keyword":  r.URL.Query().Get("keyword"),
	}
	templates.ExecuteTemplate(w, "create.html", data)
}

func handleAPILinks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		profile := r.URL.Query().Get("profile")
		links, err := db.ListLinks(profile)
		if err != nil {
			jsonError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsonResponse(w, links)
	case http.MethodPost:
		var req struct {
			Keyword   string `json:"keyword"`
			URL       string `json:"url"`
			ProfileID int64  `json:"profile_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, "invalid request body", http.StatusBadRequest)
			return
		}
		link, err := db.CreateLink(req.Keyword, req.URL, req.ProfileID)
		if err != nil {
			jsonError(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		jsonResponse(w, link)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleAPILink(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/links/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonError(w, "invalid id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		var req struct {
			Keyword   string `json:"keyword"`
			URL       string `json:"url"`
			ProfileID int64  `json:"profile_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, "invalid request body", http.StatusBadRequest)
			return
		}
		if err := db.UpdateLink(id, req.Keyword, req.URL, req.ProfileID); err != nil {
			jsonError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]string{"status": "updated"})
	case http.MethodDelete:
		if err := db.DeleteLink(id); err != nil {
			jsonError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]string{"status": "deleted"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleAPIProfiles(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		profiles, err := db.GetProfiles()
		if err != nil {
			jsonError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsonResponse(w, profiles)
	case http.MethodPost:
		var req struct {
			Name     string `json:"name"`
			Priority int    `json:"priority"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, "invalid request body", http.StatusBadRequest)
			return
		}
		profile, err := db.CreateProfile(req.Name, req.Priority)
		if err != nil {
			jsonError(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		jsonResponse(w, profile)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleAPIProfile(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/profiles/")

	switch r.Method {
	case http.MethodPut:
		// Toggle profile
		if err := db.ToggleProfile(idStr); err != nil {
			jsonError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]string{"status": "toggled"})
	case http.MethodDelete:
		if err := db.DeleteProfile(idStr); err != nil {
			jsonError(w, err.Error(), http.StatusBadRequest)
			return
		}
		jsonResponse(w, map[string]string{"status": "deleted"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleAPIExport(w http.ResponseWriter, r *http.Request) {
	profileFilter := r.URL.Query().Get("profile")
	profiles, _ := db.GetProfiles()
	links, _ := db.ListLinks(profileFilter)

	type exportProfile struct {
		Name     string `json:"name"`
		Active   bool   `json:"active"`
		Priority int    `json:"priority"`
	}
	type exportLink struct {
		Keyword string `json:"keyword"`
		URL     string `json:"url"`
		Profile string `json:"profile"`
	}
	type exportData struct {
		Profiles []exportProfile `json:"profiles"`
		Links    []exportLink    `json:"links"`
	}

	data := exportData{}
	for _, p := range profiles {
		if profileFilter != "" && p.Name != profileFilter {
			continue
		}
		data.Profiles = append(data.Profiles, exportProfile{Name: p.Name, Active: p.Active, Priority: p.Priority})
	}
	for _, l := range links {
		data.Links = append(data.Links, exportLink{Keyword: l.Keyword, URL: l.URL, Profile: l.Profile})
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=hop-export.json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(data)
}

func handleAPIImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	profileOverride := r.URL.Query().Get("profile")

	type importLink struct {
		Keyword string `json:"keyword"`
		URL     string `json:"url"`
		Profile string `json:"profile"`
	}
	type importProfile struct {
		Name     string `json:"name"`
		Active   bool   `json:"active"`
		Priority int    `json:"priority"`
	}
	type importData struct {
		Profiles []importProfile `json:"profiles"`
		Links    []importLink    `json:"links"`
	}

	var data importData
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		jsonError(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	// Create profiles
	for _, p := range data.Profiles {
		existing, _ := db.GetProfileByName(p.Name)
		if existing == nil {
			db.CreateProfile(p.Name, p.Priority)
		}
	}

	imported := 0
	for _, l := range data.Links {
		targetProfile := l.Profile
		if profileOverride != "" {
			targetProfile = profileOverride
		}
		profile, _ := db.GetProfileByName(targetProfile)
		if profile == nil {
			profile, _ = db.CreateProfile(targetProfile, 0)
		}
		if profile == nil {
			continue
		}
		_, err := db.CreateLink(l.Keyword, l.URL, profile.ID)
		if err == nil {
			imported++
		}
	}

	jsonResponse(w, map[string]int{"imported": imported})
}

func jsonResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
