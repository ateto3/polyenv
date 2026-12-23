package catalog

import "testing"

func TestResolveKnownTool(t *testing.T) {
	url, err := Resolve("jq", "1.7.1", "linux-amd64")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "https://github.com/jqlang/jq/releases/download/jq-1.7.1/jq-linux-amd64"
	if url != want {
		t.Fatalf("got %q, want %q", url, want)
	}
}

func TestResolveUnknownTool(t *testing.T) {
	if _, err := Resolve("not-a-tool", "1.0.0", "linux-amd64"); err == nil {
		t.Fatal("expected error for unknown tool")
	}
}

func TestResolveUnknownPlatform(t *testing.T) {
	if _, err := Resolve("jq", "1.7.1", "windows-amd64"); err == nil {
		t.Fatal("expected error for unsupported platform")
	}
}

func TestHasAndList(t *testing.T) {
	if !Has("terraform") || Has("bogus") {
		t.Fatal("Has() returned unexpected result")
	}
	if len(List()) == 0 {
		t.Fatal("List() returned no tools")
	}
}
