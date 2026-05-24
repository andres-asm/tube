package app

import (
	"os"
	"testing"
)

func TestDefaultConfigUploadDisclaimer(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.UploadDisclaimer == nil {
		t.Fatal("expected upload disclaimer to exist in default config")
	}
	if !cfg.UploadDisclaimer.Enabled {
		t.Fatal("expected upload disclaimer to be enabled by default")
	}
	if cfg.UploadDisclaimer.Content == "" {
		t.Fatal("expected upload disclaimer to have default content")
	}
}

func TestUploadDisclaimerCanBeOverridden(t *testing.T) {
	cfg := DefaultConfig()
	tmpFile, err := os.CreateTemp("", "tube-config-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	const override = `{
    "upload_disclaimer": {
        "enabled": false,
        "content": "Uploads are restricted."
    }
}`
	if _, err := tmpFile.WriteString(override); err != nil {
		t.Fatalf("failed to write config override: %v", err)
	}
	if err := tmpFile.Close(); err != nil {
		t.Fatalf("failed to close temp file: %v", err)
	}

	if err := cfg.ReadFile(tmpFile.Name()); err != nil {
		t.Fatalf("failed to read config override: %v", err)
	}

	if cfg.UploadDisclaimer == nil {
		t.Fatal("expected upload disclaimer to remain in config after override")
	}
	if cfg.UploadDisclaimer.Enabled {
		t.Fatal("expected upload disclaimer to be disabled by override")
	}
	if cfg.UploadDisclaimer.Content != "Uploads are restricted." {
		t.Fatalf("unexpected override content: %q", cfg.UploadDisclaimer.Content)
	}
}
