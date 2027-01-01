package managementdb

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func storeTestDB(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "management.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE settings (key TEXT PRIMARY KEY NOT NULL, value TEXT NOT NULL, updated_at INTEGER NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConfiguredProposalModelDefaultsAndSettings(t *testing.T) {
	dbPath := storeTestDB(t)
	proposal, err := ConfiguredProposalModel(dbPath)
	if err != nil {
		t.Fatalf("ConfiguredProposalModel default: %v", err)
	}
	if proposal.Key() != DefaultProposalModelKey {
		t.Fatalf("default proposal model = %q, want %q", proposal.Key(), DefaultProposalModelKey)
	}
	defaultModel, err := ConfiguredDefaultModel(dbPath)
	if err != nil {
		t.Fatalf("ConfiguredDefaultModel default: %v", err)
	}
	if defaultModel.Key() != DefaultModelKey {
		t.Fatalf("default model = %q, want %q", defaultModel.Key(), DefaultModelKey)
	}

	if err := WriteSetting(dbPath, "proposal_model", "  "); err != nil {
		t.Fatal(err)
	}
	proposal, err = ConfiguredProposalModel(dbPath)
	if err != nil {
		t.Fatalf("ConfiguredProposalModel blank: %v", err)
	}
	if proposal.Key() != DefaultProposalModelKey {
		t.Fatalf("blank proposal model = %q, want fallback %q", proposal.Key(), DefaultProposalModelKey)
	}

	if err := WriteSetting(dbPath, "proposal_model", "openrouter/proposer"); err != nil {
		t.Fatal(err)
	}
	if err := WriteSetting(dbPath, "default_model", "openrouter/session"); err != nil {
		t.Fatal(err)
	}
	proposal, err = ConfiguredProposalModel(dbPath)
	if err != nil {
		t.Fatalf("ConfiguredProposalModel custom: %v", err)
	}
	if proposal.Key() != "openrouter/proposer" {
		t.Fatalf("proposal model = %q, want custom setting", proposal.Key())
	}
	defaultModel, err = ConfiguredDefaultModel(dbPath)
	if err != nil {
		t.Fatalf("ConfiguredDefaultModel custom: %v", err)
	}
	if defaultModel.Key() != "openrouter/session" {
		t.Fatalf("default model = %q, want custom setting", defaultModel.Key())
	}
}

func TestConfiguredProposalModelPreservesInvalidModelError(t *testing.T) {
	dbPath := storeTestDB(t)
	if err := WriteSetting(dbPath, "proposal_model", "invalid"); err != nil {
		t.Fatal(err)
	}
	_, err := ConfiguredProposalModel(dbPath)
	if err == nil || err.Error() != "Invalid configured OpenCode model `invalid`." {
		t.Fatalf("ConfiguredProposalModel invalid error = %v", err)
	}
	if err := WriteSetting(dbPath, "default_model", "invalid"); err != nil {
		t.Fatal(err)
	}
	_, err = ConfiguredDefaultModel(dbPath)
	if err == nil || err.Error() != "Invalid configured OpenCode model `invalid`." {
		t.Fatalf("ConfiguredDefaultModel invalid error = %v", err)
	}
}
