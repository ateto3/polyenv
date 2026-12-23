package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManifestForms(t *testing.T) {
	manifest := `
[env]
FOO = "bar"

[tools]
terraform = "1.9.0"

[tools.jq]
version = "1.7.1"
sha256 = "abc123"

[tools.jq.platforms."linux-arm64"]
url = "https://example.com/jq-linux-arm64"
sha256 = "deadbeef"
`

	path := filepath.Join(t.TempDir(), "envlock.toml")
	if err := os.WriteFile(path, []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}

	jq := cfg.Tools["jq"]
	if jq == nil {
		t.Fatal("jq tool missing")
	}
	if got := jq.ForPlatform("linux-amd64"); got.Version != "1.7.1" || got.URL != "" || got.SHA256 != "abc123" {
		t.Fatalf("unexpected amd64 spec: %+v", got)
	}
	if got := jq.ForPlatform("linux-arm64"); got.URL != "https://example.com/jq-linux-arm64" || got.SHA256 != "deadbeef" {
		t.Fatalf("unexpected arm64 spec: %+v", got)
	}

	tf := cfg.Tools["terraform"]
	if tf == nil || tf.Version != "1.9.0" {
		t.Fatalf("unexpected terraform spec: %+v", tf)
	}
	if cfg.Env["FOO"] != "bar" {
		t.Fatalf("unexpected env: %+v", cfg.Env)
	}
}

func TestLoadDotEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env.local")
	content := "# comment\n\nFOO=bar\nexport BAZ=\"qux quux\"\nSINGLE='it'\nBADLINE\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	env, err := LoadDotEnv(path)
	if err != nil {
		t.Fatal(err)
	}
	if env["FOO"] != "bar" || env["BAZ"] != "qux quux" || env["SINGLE"] != "it" {
		t.Fatalf("unexpected env: %+v", env)
	}
	if _, ok := env["BADLINE"]; ok {
		t.Fatal("BADLINE should have been skipped")
	}

	// Missing file is not an error.
	env, err = LoadDotEnv(filepath.Join(t.TempDir(), "nope"))
	if err != nil || env != nil {
		t.Fatalf("expected nil env for missing file, got %v, %v", env, err)
	}
}
