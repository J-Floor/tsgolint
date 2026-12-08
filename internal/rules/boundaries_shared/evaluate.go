package boundaries_shared

import (
	"regexp"
)

// templatePattern matches {{ from.element.captured.name }} and its to. form.
var templatePattern = regexp.MustCompile(`\{\{\s*(from|to)\.element\.captured\.(\w+)\s*\}\}`)

// renderTemplate fills the captured-value templates. A missing capture renders
// as an empty string, as Handlebars does.
func renderTemplate(pattern string, from Entity, to Entity) string {
	return templatePattern.ReplaceAllStringFunc(pattern, func(token string) string {
		parts := templatePattern.FindStringSubmatch(token)
		side := from
		if parts[1] == "to" {
			side = to
		}
		return side.Element.Captured[parts[2]]
	})
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// matchSelector reports whether an entity satisfies every part of the selector.
// from and to are the two ends of the dependency, for the templates.
func matchSelector(selector Selector, entity Entity, from Entity, to Entity) bool {
	if element := selector.Element; element != nil {
		if len(element.Type) > 0 && !contains(element.Type, entity.Element.Type) {
			return false
		}
		if element.IsUnknown != nil && *element.IsUnknown != entity.Element.IsUnknown {
			return false
		}
		for name, pattern := range element.Captured {
			if !matchValue(renderTemplate(pattern, from, to), entity.Element.Captured[name]) {
				return false
			}
		}
	}
	if file := selector.File; file != nil {
		if len(file.Categories) > 0 && !anyOf(file.Categories, entity.File.Categories) {
			return false
		}
		if file.IsUnknown != nil && *file.IsUnknown != entity.File.IsUnknown {
			return false
		}
	}
	if module := selector.Module; module != nil && len(module.Origin) > 0 {
		if !contains(module.Origin, "*") && !contains(module.Origin, entity.Origin) {
			return false
		}
	}
	return true
}

func anyOf(wanted []string, have []string) bool {
	for _, value := range have {
		if contains(wanted, value) {
			return true
		}
	}
	return false
}

// Check evaluates one dependency from one file (from) to one target (to).
// The target's Origin must be set. Skips follow the plugin: a file that is
// ignored or belongs to no layer, a target that is not local, a local target
// that is ignored or unknown (unless CheckUnknownLocals), and an internal
// dependency inside one element.
func (m *Matcher) Check(from Entity, to Entity) Verdict {
	if from.File.IsIgnored || (from.File.IsUnknown && from.Element.IsUnknown) {
		return Verdict{}
	}
	local := to.Origin == OriginLocal
	if local && to.File.IsIgnored {
		return Verdict{}
	}
	if !local {
		return Verdict{}
	}
	if to.File.IsUnknown && to.Element.IsUnknown && !m.options.CheckUnknownLocals {
		return Verdict{}
	}
	if !from.Element.IsUnknown && !to.Element.IsUnknown && from.Element.Path == to.Element.Path {
		return Verdict{}
	}
	result := m.evaluate(from, to)
	if result.allowed {
		return Verdict{Checked: true, Allowed: true}
	}
	return Verdict{Checked: true, Message: m.message(result, from, to)}
}

// decision is the outcome of the policies for one dependency. policyIndex is -1
// when no policy decided and Default applied. from and to are the selectors of
// the deciding policy that matched, nil when they are not set.
type decision struct {
	allowed     bool
	policyIndex int
	from        *Selector
	to          *Selector
}

// evaluate runs the policies in order, as the plugin does. A policy whose From
// matches may disallow (which wins over its own allow) or allow. The last policy
// that decides sets the outcome. With no decision, Default applies.
func (m *Matcher) evaluate(from Entity, to Entity) decision {
	result := decision{policyIndex: -1}
	decided := false
	for index, policy := range m.options.Policies {
		fromSelector, fromMatched := matchingFrom(policy, from, to)
		if !fromMatched {
			continue
		}
		if entry, matched := matchingEntry(policy.Disallow, from, to); matched {
			result = decision{allowed: false, policyIndex: index, from: fromSelector, to: entry}
			decided = true
			continue
		}
		if entry, matched := matchingEntry(policy.Allow, from, to); matched {
			result = decision{allowed: true, policyIndex: index, from: fromSelector, to: entry}
			decided = true
		}
	}
	if !decided {
		result.allowed = m.options.Default == "allow"
	}
	return result
}

// matchingFrom returns the selector of the policy's From that matches the source.
// A policy without From applies to every source.
func matchingFrom(policy Policy, from Entity, to Entity) (*Selector, bool) {
	if len(policy.From) == 0 {
		return nil, true
	}
	for index := range policy.From {
		if matchSelector(policy.From[index], from, from, to) {
			return &policy.From[index], true
		}
	}
	return nil, false
}

// matchingEntry returns the "to" selector of the first entry that matches the target.
func matchingEntry(entries []Entry, from Entity, to Entity) (*Selector, bool) {
	for index := range entries {
		if matchSelector(entries[index].To, to, from, to) {
			return &entries[index].To, true
		}
	}
	return nil, false
}
