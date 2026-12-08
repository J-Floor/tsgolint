// Package boundaries_shared holds the checker-free core of the boundaries rules:
// the options, the glob matching, the element and file description, and the
// policy evaluation. The rule packages resolve each import with the type checker
// and hand the result here.
//
// Port of eslint-plugin-boundaries' element, file and policy logic (MIT License,
// Copyright (c) 2020 Javier Brea), in the subset J-OS configures: element
// patterns with captures, file categories, the module origin, the policies with
// allow and disallow entries, default, custom messages, and the unknown checks.
package boundaries_shared

import (
	"encoding/json"
	"fmt"
)

// StringList is a JSON string or an array of strings.
type StringList []string

func (list *StringList) UnmarshalJSON(data []byte) error {
	var one string
	if err := json.Unmarshal(data, &one); err == nil {
		*list = StringList{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(data, &many); err != nil {
		return fmt.Errorf("expected a string or an array of strings: %w", err)
	}
	*list = many
	return nil
}

// SelectorList is a JSON object or an array of objects.
type SelectorList []Selector

func (list *SelectorList) UnmarshalJSON(data []byte) error {
	var one Selector
	if err := json.Unmarshal(data, &one); err == nil {
		*list = SelectorList{one}
		return nil
	}
	var many []Selector
	if err := json.Unmarshal(data, &many); err != nil {
		return fmt.Errorf("expected a selector or an array of selectors: %w", err)
	}
	*list = many
	return nil
}

// Element names a layer by the folder pattern that matches its files.
type Element struct {
	Type    string     `json:"type"`
	Pattern StringList `json:"pattern"`
	// Capture names the wildcard values of the pattern, in order.
	Capture []string `json:"capture,omitempty"`
}

// File gives a category to the files that match its pattern.
type File struct {
	Category string     `json:"category"`
	Pattern  StringList `json:"pattern"`
}

// ElementSelector matches an element. Captured values are glob patterns; a
// leading "!" negates them. Templates like {{ from.element.captured.name }} are
// rendered first.
type ElementSelector struct {
	Type      StringList        `json:"type,omitempty"`
	Captured  map[string]string `json:"captured,omitempty"`
	IsUnknown *bool             `json:"isUnknown,omitempty"`
}

// FileSelector matches a file by its category.
type FileSelector struct {
	Categories StringList `json:"categories,omitempty"`
	IsUnknown  *bool      `json:"isUnknown,omitempty"`
}

// ModuleSelector matches the origin of a dependency: "local", "external",
// "core", or "*" for any.
type ModuleSelector struct {
	Origin StringList `json:"origin,omitempty"`
}

// Selector is the AND of its present parts.
type Selector struct {
	Element *ElementSelector `json:"element,omitempty"`
	File    *FileSelector    `json:"file,omitempty"`
	Module  *ModuleSelector  `json:"module,omitempty"`
}

// Entry is one allow or disallow line of a policy: it names the target.
type Entry struct {
	To Selector `json:"to"`
}

// Policy applies its allow and disallow entries to the dependencies whose
// source matches one of From. Within a policy, disallow wins over allow.
type Policy struct {
	From     SelectorList `json:"from"`
	Allow    []Entry      `json:"allow,omitempty"`
	Disallow []Entry      `json:"disallow,omitempty"`
	Message  string       `json:"message,omitempty"`
}

// Options is the rule option. It replaces the plugin's settings, since tsgolint
// has none.
type Options struct {
	// Root is the absolute path of the project. Ignore, Include, the element and
	// file patterns are relative to it. The runner sets it, since the type
	// checker's current directory is the tsconfig's folder.
	Root     string    `json:"root"`
	Elements []Element `json:"elements"`
	Files    []File    `json:"files,omitempty"`
	// Ignore and Include are glob patterns on the project-relative path. A file
	// outside Include, or inside Ignore, is ignored.
	Ignore             StringList `json:"ignore,omitempty"`
	Include            StringList `json:"include,omitempty"`
	CheckUnknownLocals bool       `json:"checkUnknownLocals,omitempty"`
	// Default is "allow" or "disallow". Empty means "disallow".
	Default  string   `json:"default,omitempty"`
	Policies []Policy `json:"policies,omitempty"`
	// Message replaces the default message of every violation without its own.
	Message string `json:"message,omitempty"`
}
