package downloader

import (
	"os"
	"path/filepath"
	"testing"
)

const (
	hashA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	hashB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	hashC = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
)

func TestParseChecksumFile(t *testing.T) {
	body := hashA + "  terraform_1.9.0_linux_amd64.zip\n" +
		hashB + " *terraform_1.9.0_darwin_arm64.zip\n" +
		"# comment line\n" +
		"not-a-hash  file.bin\n" +
		hashC + "\n"

	entries := parseChecksumFile([]byte(body))
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}
	if entries[0].filename != "terraform_1.9.0_linux_amd64.zip" {
		t.Fatalf("unexpected filename: %q", entries[0].filename)
	}
	if entries[1].filename != "terraform_1.9.0_darwin_arm64.zip" {
		t.Fatalf("unexpected filename: %q", entries[1].filename)
	}
	if entries[2].filename != "" || entries[2].hash != hashC {
		t.Fatalf("bare hash entry parsed incorrectly: %+v", entries[2])
	}
}

func TestSelectChecksumExactMatch(t *testing.T) {
	entries := []checksumEntry{
		{hash: hashA, filename: "tool_linux_amd64.tar.gz"},
		{hash: hashB, filename: "tool_linux_arm64.tar.gz"},
	}
	got, err := selectChecksum(entries, "tool_linux_arm64.tar.gz")
	if err != nil {
		t.Fatal(err)
	}
	if got != hashB {
		t.Fatalf("expected %s, got %s", hashB, got)
	}
}

func TestSelectChecksumScoredMatch(t *testing.T) {
	// No exact match: the arm64 filename shares more tokens with the artifact.
	entries := []checksumEntry{
		{hash: hashA, filename: "pkg-v1.0.0-x86_64-unknown-linux-gnu.tar.gz"},
		{hash: hashB, filename: "pkg-v1.0.0-aarch64-unknown-linux-gnu.tar.gz"},
	}
	got, err := selectChecksum(entries, "pkg-v1.0.0-aarch64-apple-darwin")
	if err != nil {
		t.Fatal(err)
	}
	if got != hashB {
		t.Fatalf("expected %s, got %s", hashB, got)
	}
}

func TestSelectChecksumBareManifest(t *testing.T) {
	entries := []checksumEntry{{hash: hashA}}
	got, err := selectChecksum(entries, "anything")
	if err != nil {
		t.Fatal(err)
	}
	if got != hashA {
		t.Fatalf("expected %s, got %s", hashA, got)
	}
}

func TestSelectChecksumNoMatch(t *testing.T) {
	entries := []checksumEntry{
		{hash: hashA, filename: "other_tool_linux_amd64"},
		{hash: hashB, filename: "another_thing_darwin_arm64"},
	}
	if _, err := selectChecksum(entries, "mytool-v9.9.9-plan9-mips"); err == nil {
		t.Fatal("expected error for unmatched artifact")
	}
}

func TestVerifyArtifactChecksum(t *testing.T) {
	// Real file whose sha256 we compute, served back via a local manifest.
	dir := t.TempDir()
	artifact := filepath.Join(dir, "tool_linux_amd64")
	if err := os.WriteFile(artifact, []byte("fake-binary"), 0644); err != nil {
		t.Fatal(err)
	}
	sum, err := CalculateSHA256(artifact)
	if err != nil {
		t.Fatal(err)
	}

	manifest := filepath.Join(dir, "SHA256SUMS")
	content := sum + "  tool_linux_amd64\n" + hashA + "  other_file\n"
	if err := os.WriteFile(manifest, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// file:// URLs are not supported by http.Client; test the pieces instead.
	entries := parseChecksumFile([]byte(content))
	got, err := selectChecksum(entries, "tool_linux_amd64")
	if err != nil {
		t.Fatal(err)
	}
	if got != sum {
		t.Fatalf("expected %s, got %s", sum, got)
	}
}
