package utils

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var templatePattern = regexp.MustCompile(`\$\{([A-Za-z0-9_]+)\}`)

// SubstituteVars replaces ${KEY} placeholders from the provided vars map.
// It fails if any placeholder is unresolved.
func SubstituteVars(content string, vars map[string]string) (string, error) {
	matches := templatePattern.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		return content, nil
	}

	missing := map[string]struct{}{}
	for _, m := range matches {
		key := m[1]
		if _, ok := vars[key]; !ok {
			missing[key] = struct{}{}
		}
	}

	if len(missing) > 0 {
		keys := make([]string, 0, len(missing))
		for key := range missing {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		return "", fmt.Errorf("unresolved placeholders: %s", strings.Join(keys, ", "))
	}

	rendered := templatePattern.ReplaceAllStringFunc(content, func(token string) string {
		key := strings.TrimSuffix(strings.TrimPrefix(token, "${"), "}")
		return vars[key]
	})

	return rendered, nil
}
