package boundaries_shared

import (
	"sort"
	"strconv"
	"strings"
)

// The messages follow eslint-plugin-boundaries' @boundaries/policies message
// builders (MIT License, Copyright (c) 2020 Javier Brea), so a violation reads the
// same under either linter.

const (
	noRuleMessage     = "There is no policy allowing dependencies"
	messageIssuesLink = "Not able to create a message for this violation. Please report this at: https://github.com/javierbrea/eslint-plugin-boundaries/issues"
)

// message is the text of a violation: the custom message of the deciding policy,
// else the rule's custom message, else the default for the case.
func (m *Matcher) message(result decision, from Entity, to Entity) string {
	if result.policyIndex >= 0 && m.options.Policies[result.policyIndex].Message != "" {
		return m.options.Policies[result.policyIndex].Message
	}
	if m.options.Message != "" {
		return m.options.Message
	}
	if result.policyIndex < 0 {
		return noPolicyMessage(from, to)
	}
	return matchedPolicyMessage(result, from, to)
}

func quote(value string) string {
	return `"` + value + `"`
}

// joinWithCommasAndAnd is "a", "a and b" or "a, b and c".
func joinWithCommasAndAnd(parts []string) string {
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	case 2:
		return parts[0] + " and " + parts[1]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}

func capitalize(message string) string {
	if message == "" {
		return message
	}
	return strings.ToUpper(message[:1]) + message[1:]
}

// noPolicyMessage describes a dependency that no policy decided, from the
// descriptions of its two ends.
func noPolicyMessage(from Entity, to Entity) string {
	fromDescription := noPolicyEntity(from)
	toEntityDescription := noPolicyEntity(to)
	targetModule := "module with origin " + quote(to.Origin)
	if to.Source != "" {
		targetModule += " and module source " + quote(to.Source)
	}
	toDescription := toEntityDescription
	if toDescription == "" {
		toDescription = "entities of " + targetModule
	}
	if toEntityDescription != "" && to.Origin == OriginExternal {
		toDescription = "entities of " + targetModule + " being " + toEntityDescription
	}
	dependencyDescription := ""
	if to.Source == "" && to.Specifier != "" {
		dependencyDescription = "source " + quote(to.Specifier)
	}
	return noRuleSentence(fromDescription, toDescription, dependencyDescription)
}

func noRuleSentence(from string, to string, dependency string) string {
	switch {
	case from != "" && to != "":
		return noRuleMessage + " from " + from + " to " + to
	case from != "" && dependency != "":
		return noRuleMessage + " from " + from + " with " + dependency
	case to != "" && dependency != "":
		return noRuleMessage + " to " + to + " with " + dependency
	case from != "":
		return noRuleMessage + " from " + from
	case to != "":
		return noRuleMessage + " to " + to
	case dependency != "":
		return noRuleMessage + " with " + dependency
	}
	return messageIssuesLink
}

// noPolicyEntity describes a file, its element and its captured values, as the
// plugin does when no policy applies. An unknown element or file adds nothing.
func noPolicyEntity(entity Entity) string {
	elementPart := ""
	if !entity.Element.IsUnknown {
		fragments := []string{"type " + quote(entity.Element.Type)}
		var captured []string
		for _, name := range entity.Element.CaptureNames {
			if value, ok := entity.Element.Captured[name]; ok {
				captured = append(captured, name+"="+quote(value))
			}
		}
		if len(captured) > 0 {
			fragments = append(fragments, "captured values: "+strings.Join(captured, ", "))
		}
		elementPart = "elements of " + joinWithCommasAndAnd(fragments)
	}
	filePart := ""
	if len(entity.File.Categories) > 0 {
		filePart = "file of " + categoriesFragment(entity.File.Categories)
	}
	if filePart != "" && elementPart != "" {
		return filePart + " belonging to " + elementPart
	}
	if filePart != "" {
		return filePart
	}
	return elementPart
}

// categoriesFragment is `category "x"`, or `categories "x", "y"` for several.
func categoriesFragment(categories []string) string {
	quoted := make([]string, len(categories))
	for index, category := range categories {
		quoted[index] = quote(category)
	}
	label := "category"
	if len(categories) > 1 {
		label = "categories"
	}
	return label + " " + strings.Join(quoted, ", ")
}

// matchedPolicyMessage describes a dependency that a policy disallowed, from the
// selectors that matched. Without a custom message, the plugin reports it this way.
func matchedPolicyMessage(result decision, from Entity, to Entity) string {
	fromPart := ""
	if result.from != nil {
		fromPart = selectorEntityMessage(from, *result.from, true)
	}
	toPart := ""
	if result.to != nil {
		toPart = selectorEntityMessage(to, *result.to, false)
		if toPart == "" && result.to.Module != nil && len(result.to.Module.Origin) > 0 {
			toPart = "entities of module with origin " + quote(to.Origin)
		}
	}
	return capitalize(selectedDependencyMessage(toPart, fromPart)) + ". Denied by policy at index " + strconv.Itoa(result.policyIndex)
}

func selectedDependencyMessage(toPart string, fromPart string) string {
	switch {
	case toPart != "" && fromPart != "":
		return "Dependencies to " + toPart + " are not allowed in " + fromPart
	case toPart != "":
		return "Dependencies to " + toPart + " are not allowed"
	case fromPart != "":
		return "Dependencies are not allowed in " + fromPart
	}
	return messageIssuesLink
}

// selectorEntityMessage describes the parts of an entity that a selector names.
func selectorEntityMessage(entity Entity, selector Selector, includeModule bool) string {
	elementPart := selectorElementMessage(entity.Element, selector.Element)
	filePart := selectorFileMessage(entity.File, selector.File)
	modulePart := ""
	if includeModule {
		modulePart = selectorModuleMessage(entity.Origin, selector.Module)
	}
	mainPart := filePart
	if filePart != "" && elementPart != "" {
		mainPart = filePart + " belonging to " + elementPart
	} else if mainPart == "" {
		mainPart = elementPart
	}
	switch {
	case mainPart != "" && modulePart != "":
		return mainPart + " and " + modulePart
	case mainPart != "":
		return mainPart
	}
	return modulePart
}

// selectorElementMessage names the element properties a selector sets. A missing
// value is "null", as the plugin renders it when it describes a selector.
func selectorElementMessage(element ElementDesc, selector *ElementSelector) string {
	if selector == nil {
		return ""
	}
	var fragments []string
	if len(selector.Type) > 0 {
		value := element.Type
		if element.IsUnknown {
			value = "null"
		}
		fragments = append(fragments, "type "+quote(value))
	}
	if selector.Captured != nil {
		keys := make([]string, 0, len(selector.Captured))
		for key := range selector.Captured {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		if element.IsUnknown || len(element.Captured) == 0 {
			fragments = append(fragments, "captured "+quote("null"))
		} else {
			var captured []string
			for _, key := range keys {
				if value, ok := element.Captured[key]; ok {
					captured = append(captured, key+"="+quote(value))
				}
			}
			if len(captured) > 0 {
				fragments = append(fragments, "captured values: "+strings.Join(captured, ", "))
			}
		}
	}
	if selector.IsUnknown != nil {
		fragments = append(fragments, "isUnknown "+quote(strconv.FormatBool(element.IsUnknown)))
	}
	if len(fragments) == 0 {
		return ""
	}
	return "elements of " + joinWithCommasAndAnd(fragments)
}

// selectorFileMessage names the file properties a selector sets.
func selectorFileMessage(file FileDesc, selector *FileSelector) string {
	if selector == nil {
		return ""
	}
	var fragments []string
	if len(selector.Categories) > 0 {
		if len(file.Categories) == 0 {
			fragments = append(fragments, "category "+quote("null"))
		} else {
			fragments = append(fragments, categoriesFragment(file.Categories))
		}
	}
	if selector.IsUnknown != nil {
		fragments = append(fragments, "isUnknown "+quote(strconv.FormatBool(file.IsUnknown)))
	}
	if len(fragments) == 0 {
		return ""
	}
	return "file of " + joinWithCommasAndAnd(fragments)
}

// selectorModuleMessage names the module origin when a selector sets it.
func selectorModuleMessage(origin string, selector *ModuleSelector) string {
	if selector == nil || len(selector.Origin) == 0 {
		return ""
	}
	return "module with origin " + quote(origin)
}
