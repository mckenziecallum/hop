package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func DefaultDBPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".hop", "data.db")
}

func Open(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating data directory: %w", err)
	}

	var err error
	DB, err = sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}

	return migrate()
}

func Close() {
	if DB != nil {
		DB.Close()
	}
}

func migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS profiles (
		id INTEGER PRIMARY KEY,
		name TEXT UNIQUE NOT NULL,
		active BOOLEAN NOT NULL DEFAULT 1,
		priority INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS links (
		id INTEGER PRIMARY KEY,
		keyword TEXT NOT NULL,
		url TEXT NOT NULL,
		profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(keyword, profile_id)
	);

	CREATE INDEX IF NOT EXISTS idx_links_keyword ON links(keyword);
	`
	_, err := DB.Exec(schema)
	if err != nil {
		return fmt.Errorf("running migrations: %w", err)
	}

	// Ensure default profile exists
	_, err = DB.Exec(`INSERT OR IGNORE INTO profiles (name, active, priority) VALUES ('default', 1, 0)`)
	return err
}

type Profile struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Active   bool   `json:"active"`
	Priority int    `json:"priority"`
}

type Link struct {
	ID        int64  `json:"id"`
	Keyword   string `json:"keyword"`
	URL       string `json:"url"`
	ProfileID int64  `json:"profile_id"`
	Profile   string `json:"profile"`
	CreatedAt string `json:"created_at"`
}

func ResolveLink(keyword string) (*Link, error) {
	row := DB.QueryRow(`
		SELECT l.id, l.keyword, l.url, l.profile_id, p.name, l.created_at
		FROM links l
		JOIN profiles p ON l.profile_id = p.id
		WHERE l.keyword = ? AND p.active = 1
		ORDER BY p.priority DESC
		LIMIT 1
	`, keyword)

	var link Link
	err := row.Scan(&link.ID, &link.Keyword, &link.URL, &link.ProfileID, &link.Profile, &link.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &link, nil
}

func SimilarLinks(keyword string) ([]Link, error) {
	rows, err := DB.Query(`
		SELECT l.id, l.keyword, l.url, l.profile_id, p.name, l.created_at
		FROM links l
		JOIN profiles p ON l.profile_id = p.id
		WHERE p.active = 1 AND l.keyword LIKE ?
		ORDER BY l.keyword
		LIMIT 10
	`, "%"+keyword+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []Link
	for rows.Next() {
		var link Link
		if err := rows.Scan(&link.ID, &link.Keyword, &link.URL, &link.ProfileID, &link.Profile, &link.CreatedAt); err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	return links, nil
}

func CreateLink(keyword, url string, profileID int64) (*Link, error) {
	result, err := DB.Exec(`INSERT INTO links (keyword, url, profile_id) VALUES (?, ?, ?)`, keyword, url, profileID)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &Link{ID: id, Keyword: keyword, URL: url, ProfileID: profileID}, nil
}

func UpdateLink(id int64, keyword, url string, profileID int64) error {
	_, err := DB.Exec(`UPDATE links SET keyword = ?, url = ?, profile_id = ? WHERE id = ?`, keyword, url, profileID, id)
	return err
}

func DeleteLink(id int64) error {
	_, err := DB.Exec(`DELETE FROM links WHERE id = ?`, id)
	return err
}

func ListLinks(profileName string) ([]Link, error) {
	var rows *sql.Rows
	var err error

	if profileName == "" {
		rows, err = DB.Query(`
			SELECT l.id, l.keyword, l.url, l.profile_id, p.name, l.created_at
			FROM links l
			JOIN profiles p ON l.profile_id = p.id
			ORDER BY l.keyword
		`)
	} else {
		rows, err = DB.Query(`
			SELECT l.id, l.keyword, l.url, l.profile_id, p.name, l.created_at
			FROM links l
			JOIN profiles p ON l.profile_id = p.id
			WHERE p.name = ?
			ORDER BY l.keyword
		`, profileName)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []Link
	for rows.Next() {
		var link Link
		if err := rows.Scan(&link.ID, &link.Keyword, &link.URL, &link.ProfileID, &link.Profile, &link.CreatedAt); err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	return links, nil
}

func GetProfiles() ([]Profile, error) {
	rows, err := DB.Query(`SELECT id, name, active, priority FROM profiles ORDER BY priority DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var profiles []Profile
	for rows.Next() {
		var p Profile
		if err := rows.Scan(&p.ID, &p.Name, &p.Active, &p.Priority); err != nil {
			return nil, err
		}
		profiles = append(profiles, p)
	}
	return profiles, nil
}

func GetProfileByName(name string) (*Profile, error) {
	var p Profile
	err := DB.QueryRow(`SELECT id, name, active, priority FROM profiles WHERE name = ?`, name).
		Scan(&p.ID, &p.Name, &p.Active, &p.Priority)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func CreateProfile(name string, priority int) (*Profile, error) {
	result, err := DB.Exec(`INSERT INTO profiles (name, active, priority) VALUES (?, 1, ?)`, name, priority)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &Profile{ID: id, Name: name, Active: true, Priority: priority}, nil
}

func ToggleProfile(name string) error {
	_, err := DB.Exec(`UPDATE profiles SET active = NOT active WHERE name = ?`, name)
	return err
}

func DeleteProfile(name string) error {
	if strings.ToLower(name) == "default" {
		return fmt.Errorf("cannot delete the default profile")
	}
	_, err := DB.Exec(`DELETE FROM profiles WHERE name = ?`, name)
	return err
}

func GetDefaultProfile() (*Profile, error) {
	return GetProfileByName("default")
}
