// Package catalog provides a built-in registry of recipes for popular
// tools, so users can declare `name = "version"` in envlock.toml without
// writing download URLs by hand.
package catalog

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

// Recipe describes how to obtain a tool for a given platform.
type Recipe struct {
	Description string `json:"description"`
	Platforms   map[string]struct {
		URL         string `json:"url"`
		ChecksumURL string `json:"checksum_url"`
	} `json:"platforms"`
}

//go:embed catalog.json
var catalogJSON []byte

var recipes map[string]Recipe

func init() {
	recipes = make(map[string]Recipe)
	if err := json.Unmarshal(catalogJSON, &recipes); err != nil {
		panic("invalid embedded catalog: " + err.Error())
	}
}

// Has reports whether the catalog knows a recipe for name.
func Has(name string) bool {
	_, ok := recipes[name]
	return ok
}

// List returns the names of all known tools.
func List() []string {
	names := make([]string, 0, len(recipes))
	for name := range recipes {
		names = append(names, name)
	}
	return names
}

// Resolve returns the download URL for name@version on platform,
// substituting {version} in the recipe template. Returns an error if the
// tool or platform is unknown.
func Resolve(name, version, platform string) (string, error) {
	recipe, ok := recipes[name]
	if !ok {
		return "", fmt.Errorf("tool %q is not in the polyenv catalog", name)
	}
	p, ok := recipe.Platforms[platform]
	if !ok {
		return "", fmt.Errorf("tool %q has no recipe for platform %s", name, platform)
	}
	if strings.TrimSpace(p.URL) == "" {
		return "", fmt.Errorf("tool %q has an empty URL for platform %s", name, platform)
	}
	return strings.ReplaceAll(p.URL, "{version}", version), nil
}

// ChecksumURL returns the URL of the upstream checksum manifest for
// name@version on platform (a sha256sum-style file covering the download
// artifact), or "" if the recipe does not publish one. {version} is
// substituted just like in Resolve.
func ChecksumURL(name, version, platform string) string {
	recipe, ok := recipes[name]
	if !ok {
		return ""
	}
	p, ok := recipe.Platforms[platform]
	if !ok {
		return ""
	}
	return strings.ReplaceAll(p.ChecksumURL, "{version}", version)
}
