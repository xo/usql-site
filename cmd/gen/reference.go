package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"unicode"

	"github.com/xo/usql/cmdline"
	"github.com/xo/usql/env"
	"github.com/xo/usql/metacmd/help"
)

// The files of the reference pages, from the repository root. The pages of
// src/pages/reference/ draw them.
const (
	optionsFile     = "src/data/generated/reference-options.json"
	commandsFile    = "src/data/generated/reference-commands.json"
	settingsFile    = "src/data/generated/reference-settings.json"
	environmentFile = "src/data/generated/reference-environment.json"
)

// referenceFiles returns the content of each file of the reference pages, by
// its path from the repository root. Each file holds the release of usql
// that go.mod pins, and an id for each item, which is the anchor of the item
// on its page.
func referenceFiles() (map[string][]byte, error) {
	version, err := moduleVersion("github.com/xo/usql")
	if err != nil {
		return nil, err
	}
	files := make(map[string][]byte)
	for name, v := range map[string]any{
		optionsFile:     optionsData(version),
		commandsFile:    commandsData(version),
		settingsFile:    settingsData(version),
		environmentFile: environmentData(version),
	} {
		buf, err := encode(v)
		if err != nil {
			return nil, fmt.Errorf("encoding %s: %w", name, err)
		}
		files[name] = buf
	}
	return files, nil
}

// optionsDoc is the content of reference-options.json.
type optionsDoc struct {
	Usql     string    `json:"usql"`
	Sections []section `json:"sections"`
	// Dump holds the hidden options that --dump takes.
	Dump []option `json:"dump"`
}

// section is a section of a page, with its id.
type section struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Options []option `json:"options"`
}

// option is an option of the command line. The fields have the meaning of
// the fields of cmdline.Option.
type option struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Short    string   `json:"short"`
	Aliases  []string `json:"aliases"`
	Type     string   `json:"type"`
	Value    string   `json:"value"`
	Optional bool     `json:"optional"`
	Default  string   `json:"default"`
	Valid    []value  `json:"valid"`
	Usage    string   `json:"usage"`
}

// value is a value that an option takes.
type value struct {
	Name  string `json:"name"`
	Usage string `json:"usage"`
}

// optionsData returns the content of reference-options.json. It leaves out
// the hidden options, except the options of --dump.
func optionsData(version string) optionsDoc {
	doc := optionsDoc{Usql: version, Dump: []option{}}
	for _, title := range cmdline.Sections() {
		doc.Sections = append(doc.Sections, section{ID: slug(title), Title: title, Options: []option{}})
	}
	for _, o := range cmdline.Options() {
		v := option{
			ID:       o.Name,
			Name:     o.Name,
			Short:    o.Short,
			Aliases:  nonNil(o.Aliases),
			Type:     o.Type,
			Value:    o.Value,
			Optional: o.Optional,
			Default:  o.Default,
			Valid:    []value{},
			Usage:    o.Usage,
		}
		for _, val := range o.Valid {
			v.Valid = append(v.Valid, value{Name: val.Name, Usage: val.Usage})
		}
		if o.Hidden {
			doc.Dump = append(doc.Dump, v)
			continue
		}
		for i := range doc.Sections {
			if doc.Sections[i].Title == o.Section {
				doc.Sections[i].Options = append(doc.Sections[i].Options, v)
			}
		}
	}
	return doc
}

// commandsDoc is the content of reference-commands.json.
type commandsDoc struct {
	Usql     string           `json:"usql"`
	Sections []commandSection `json:"sections"`
}

// commandSection is a section of the help of the meta commands.
type commandSection struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Note     string    `json:"note"`
	Commands []command `json:"commands"`
}

// command is one form of a meta command. The fields have the meaning of the
// fields of help.Command. ID is empty for a second form of a command, such
// as \c DRIVER PARAMS, whose anchor is the one of the first form.
type command struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Params     string `json:"params"`
	Desc       string `json:"desc"`
	Alias      bool   `json:"alias"`
	Deprecated bool   `json:"deprecated"`
}

// commandsData returns the content of reference-commands.json.
func commandsData(version string) commandsDoc {
	doc := commandsDoc{Usql: version}
	seen := make(map[string]bool)
	for _, s := range help.Sections() {
		cs := commandSection{ID: slug(s.Name), Name: s.Name, Note: s.Note, Commands: []command{}}
		for _, c := range s.Commands {
			id := commandID(c.Name)
			if seen[id] {
				id = ""
			} else {
				seen[id] = true
			}
			cs.Commands = append(cs.Commands, command{
				ID:         id,
				Name:       c.Name,
				Params:     c.Params,
				Desc:       c.Desc,
				Alias:      c.Hidden,
				Deprecated: c.Deprecated,
			})
		}
		doc.Sections = append(doc.Sections, cs)
	}
	return doc
}

// commandID returns the anchor of the meta command name. It keeps the
// letters and digits, starts a group of letters between brackets with a
// hyphen, and spells the signs that an anchor does not hold well: \? is
// question and \! is bang.
func commandID(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r == '[':
			b.WriteByte('-')
		case r == ']':
		case r == '+':
			b.WriteString("plus")
		case r == '?':
			b.WriteString("question")
		case r == '!':
			b.WriteString("bang")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// settingsDoc is the content of reference-settings.json.
type settingsDoc struct {
	Usql     string          `json:"usql"`
	Sections []configSection `json:"sections"`
}

// configSection is a section of the configuration, which is a key of
// config.yaml. The fields have the meaning of the fields of env.Section.
type configSection struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Title   string   `json:"title"`
	Usage   []string `json:"usage"`
	Entries []entry  `json:"entries"`
}

// entry is a name of a section or a variable of the environment, with its
// description. Key is the name of a setting in config.yaml and with -O, as
// in print.border.
type entry struct {
	ID    string   `json:"id"`
	Names []string `json:"names"`
	Key   string   `json:"key,omitempty"`
	Desc  string   `json:"desc"`
}

// settingsData returns the content of reference-settings.json.
func settingsData(version string) settingsDoc {
	doc := settingsDoc{Usql: version}
	for _, s := range env.HelpSections() {
		cs := configSection{
			ID:      s.Name,
			Name:    s.Name,
			Title:   s.Title,
			Usage:   nonNil(s.Usage),
			Entries: []entry{},
		}
		for _, e := range s.Entries {
			cs.Entries = append(cs.Entries, entry{
				ID:    s.Name + "-" + e.Name,
				Names: []string{e.Name},
				Key:   s.Name + "." + e.Name,
				Desc:  e.Desc,
			})
		}
		doc.Sections = append(doc.Sections, cs)
	}
	return doc
}

// environmentDoc is the content of reference-environment.json.
type environmentDoc struct {
	Usql      string  `json:"usql"`
	Variables []entry `json:"variables"`
}

// environmentData returns the content of reference-environment.json. An
// entry that names more than one variable, such as USQL_PAGER, PAGER, lists
// them in the order that usql reads them, and its id is the first.
func environmentData(version string) environmentDoc {
	doc := environmentDoc{Usql: version, Variables: []entry{}}
	for _, e := range env.HelpEnviron() {
		names := strings.Split(e.Name, ", ")
		doc.Variables = append(doc.Variables, entry{ID: names[0], Names: names, Desc: e.Desc})
	}
	return doc
}

// slug returns the anchor of a heading, as in input-output for
// Input/Output: the letters and digits in lower case, with a hyphen for each
// run of other characters.
func slug(s string) string {
	var b strings.Builder
	hyphen := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if hyphen && b.Len() != 0 {
				b.WriteByte('-')
			}
			b.WriteRune(unicode.ToLower(r))
			hyphen = false
			continue
		}
		hyphen = true
	}
	return b.String()
}

// encode returns v as indented JSON, as schemes.json is written.
func encode(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "    ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// moduleVersion returns the release of the module path that the program is
// built with, which is the one that go.mod pins. A module of a go.work file
// has the version (devel).
func moduleVersion(path string) (string, error) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "", errors.New("the program has no build information")
	}
	for _, dep := range info.Deps {
		if dep.Path == path {
			if dep.Replace != nil {
				return "", fmt.Errorf("go.mod replaces %s. Remove the replace directive", path)
			}
			return dep.Version, nil
		}
	}
	return "", fmt.Errorf("the build information does not name %s", path)
}
