package db

import (
	"os"
	"path/filepath"
	"testing"
)

func setupTestDB(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	if err := Open(path); err != nil {
		t.Fatalf("opening test db: %v", err)
	}
	t.Cleanup(func() {
		Close()
		os.Remove(path)
	})
}

func TestDefaultProfileCreated(t *testing.T) {
	setupTestDB(t)

	p, err := GetProfileByName("default")
	if err != nil {
		t.Fatal(err)
	}
	if p == nil {
		t.Fatal("expected default profile to exist")
	}
	if !p.Active {
		t.Error("expected default profile to be active")
	}
}

func TestCreateAndResolveLink(t *testing.T) {
	setupTestDB(t)

	defaultProfile, _ := GetDefaultProfile()
	link, err := CreateLink("travel", "https://travel.example.com", defaultProfile.ID)
	if err != nil {
		t.Fatal(err)
	}
	if link.Keyword != "travel" {
		t.Errorf("expected keyword 'travel', got %q", link.Keyword)
	}

	resolved, err := ResolveLink("travel")
	if err != nil {
		t.Fatal(err)
	}
	if resolved == nil {
		t.Fatal("expected to resolve link")
	}
	if resolved.URL != "https://travel.example.com" {
		t.Errorf("expected URL 'https://travel.example.com', got %q", resolved.URL)
	}
}

func TestResolveLinkRespectsActiveProfile(t *testing.T) {
	setupTestDB(t)

	defaultProfile, _ := GetDefaultProfile()
	CreateLink("mail", "https://default-mail.com", defaultProfile.ID)

	workProfile, _ := CreateProfile("work", 10)
	CreateLink("mail", "https://work-mail.com", workProfile.ID)

	// Both active: higher priority wins
	resolved, _ := ResolveLink("mail")
	if resolved.URL != "https://work-mail.com" {
		t.Errorf("expected work mail (higher priority), got %q", resolved.URL)
	}

	// Toggle work off
	ToggleProfile("work")
	resolved, _ = ResolveLink("mail")
	if resolved.URL != "https://default-mail.com" {
		t.Errorf("expected default mail after toggling work off, got %q", resolved.URL)
	}
}

func TestResolveLinkNotFound(t *testing.T) {
	setupTestDB(t)

	resolved, err := ResolveLink("nonexistent")
	if err != nil {
		t.Fatal(err)
	}
	if resolved != nil {
		t.Error("expected nil for nonexistent keyword")
	}
}

func TestSimilarLinks(t *testing.T) {
	setupTestDB(t)

	defaultProfile, _ := GetDefaultProfile()
	CreateLink("travel", "https://travel.example.com", defaultProfile.ID)
	CreateLink("translate", "https://translate.example.com", defaultProfile.ID)
	CreateLink("mail", "https://mail.example.com", defaultProfile.ID)

	similar, err := SimilarLinks("tra")
	if err != nil {
		t.Fatal(err)
	}
	if len(similar) != 2 {
		t.Errorf("expected 2 similar links (travel, translate), got %d", len(similar))
	}

	similar, err = SimilarLinks("mail")
	if err != nil {
		t.Fatal(err)
	}
	if len(similar) != 1 {
		t.Errorf("expected 1 similar link, got %d", len(similar))
	}
}

func TestDeleteProfile(t *testing.T) {
	setupTestDB(t)

	err := DeleteProfile("default")
	if err == nil {
		t.Error("expected error when deleting default profile")
	}

	CreateProfile("temp", 0)
	err = DeleteProfile("temp")
	if err != nil {
		t.Fatal(err)
	}

	p, _ := GetProfileByName("temp")
	if p != nil {
		t.Error("expected temp profile to be deleted")
	}
}

func TestListLinksFilterByProfile(t *testing.T) {
	setupTestDB(t)

	defaultProfile, _ := GetDefaultProfile()
	workProfile, _ := CreateProfile("work", 10)

	CreateLink("home", "https://home.example.com", defaultProfile.ID)
	CreateLink("jira", "https://jira.example.com", workProfile.ID)

	all, _ := ListLinks("")
	if len(all) != 2 {
		t.Errorf("expected 2 links total, got %d", len(all))
	}

	workLinks, _ := ListLinks("work")
	if len(workLinks) != 1 {
		t.Errorf("expected 1 work link, got %d", len(workLinks))
	}
	if workLinks[0].Keyword != "jira" {
		t.Errorf("expected 'jira', got %q", workLinks[0].Keyword)
	}
}
