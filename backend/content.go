package main

import (
	"errors"
	"regexp"
	"strings"
)

var (
	hexColorPattern        = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)
	namedColorPattern      = regexp.MustCompile(`^[a-zA-Z]+$`)
	functionalColorPattern = regexp.MustCompile(`^(?:rgb|rgba|hsl|hsla|linear-gradient)\([0-9A-Za-z#,%.+\-\s()/]+\)$`)
)

func validCellColor(value string) bool {
	if value == "" {
		return true
	}
	if len(value) > 512 || strings.ContainsAny(value, "<>;\\") {
		return false
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	lower := strings.ToLower(value)
	for _, forbidden := range []string{"url(", "expression", "javascript:", "data:", "@import", "behavior", "-moz-binding"} {
		if strings.Contains(lower, forbidden) {
			return false
		}
	}
	return hexColorPattern.MatchString(value) || namedColorPattern.MatchString(value) || functionalColorPattern.MatchString(value)
}

func validRuleOperator(operator string) bool {
	switch operator {
	case "equals", "notEquals", "contains", "greater", "less":
		return true
	default:
		return false
	}
}

func validateTiptapValue(value any, depth int) error {
	if depth > 100 {
		return errors.New("content is nested too deeply")
	}
	switch node := value.(type) {
	case map[string]any:
		for key, child := range node {
			switch key {
			case "cellColor", "conditionalColor", "defaultColor", "defaultCellColor":
				if child != nil {
					color, ok := child.(string)
					if !ok || !validCellColor(color) {
						return errors.New("invalid color attribute")
					}
				}
			case "conditionalRules":
				if child != nil {
					rules, ok := child.([]any)
					if !ok {
						return errors.New("invalid conditional rules")
					}
					for _, rawRule := range rules {
						rule, ok := rawRule.(map[string]any)
						if !ok {
							return errors.New("invalid conditional rule")
						}
						color, ok := rule["color"].(string)
						if !ok || !validCellColor(color) {
							return errors.New("invalid conditional rule color")
						}
						operator, ok := rule["operator"].(string)
						if !ok || !validRuleOperator(operator) {
							return errors.New("invalid conditional rule operator")
						}
					}
				}
			}
			if err := validateTiptapValue(child, depth+1); err != nil {
				return err
			}
		}
	case []any:
		for _, child := range node {
			if err := validateTiptapValue(child, depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}
