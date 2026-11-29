package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestReferenceIsCurrent checks that each committed file of the reference
// pages is what the program makes from the release of usql that go.mod pins.
func TestReferenceIsCurrent(t *testing.T) {
	t.Parallel()
	files, err := referenceFiles()
	if err != nil {
		t.Fatalf("referenceFiles: %v", err)
	}
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
		if err != nil {
			t.Errorf("reading %s: %v. Run go run ./cmd/gen", name, err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from what cmd/gen makes from usql. Run go run ./cmd/gen", name)
		}
	}
}

// TestReferenceIDsAreUnique checks that no two items of a page have the
// same anchor, and that each item that is not a second form of a command has
// one.
func TestReferenceIDsAreUnique(t *testing.T) {
	t.Parallel()
	version := "v0.0.0"
	pages := make(map[string][]string)
	opts := optionsData(version)
	for _, s := range opts.Sections {
		pages["options"] = append(pages["options"], s.ID)
		for _, o := range s.Options {
			pages["options"] = append(pages["options"], o.ID)
		}
	}
	for _, o := range opts.Dump {
		pages["options"] = append(pages["options"], o.ID)
	}
	for _, s := range commandsData(version).Sections {
		pages["commands"] = append(pages["commands"], s.ID)
		for _, c := range s.Commands {
			if c.ID != "" {
				pages["commands"] = append(pages["commands"], c.ID)
			}
		}
	}
	for _, s := range settingsData(version).Sections {
		pages["settings"] = append(pages["settings"], s.ID)
		for _, e := range s.Entries {
			pages["settings"] = append(pages["settings"], e.ID)
		}
	}
	for _, e := range environmentData(version).Variables {
		pages["environment"] = append(pages["environment"], e.ID)
	}
	for page, ids := range pages {
		seen := make(map[string]bool)
		for _, id := range ids {
			switch {
			case id == "":
				t.Errorf("an item of the page %s has no id", page)
			case seen[id]:
				t.Errorf("the page %s has the id %q twice", page, id)
			}
			seen[id] = true
		}
	}
}

func TestCommandID(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"copy":             "copy",
		"?":                "question",
		"!":                "bang",
		"d[Sx+]":           "d-Sxplus",
		"df[anptw][Sx+]":   "df-anptw-Sxplus",
		"include_relative": "include_relative",
	} {
		if got := commandID(name); got != want {
			t.Errorf("commandID(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestSlug(t *testing.T) {
	t.Parallel()
	for s, want := range map[string]string{
		"Input/Output":                 "input-output",
		"Operating System/Environment": "operating-system-environment",
		"General options":              "general-options",
	} {
		if got := slug(s); got != want {
			t.Errorf("slug(%q) = %q, want %q", s, got, want)
		}
	}
}
