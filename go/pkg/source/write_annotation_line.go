//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 파일의 annotation 라인을 추가/갱신/제거
package source

import (
	"os"
	"strings"
)

// writeAnnotationLine updates or inserts a annotation line in a file.
// If value is empty, removes the existing line.
// Returns true if the file was modified.
func writeAnnotationLine(path string, marker string, key string, value string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}

	lines := strings.Split(string(data), "\n")
	prefix := marker + key + " "
	newLine := prefix + value
	if value == "" {
		newLine = ""
	}

	var result []string
	modified := false
	found := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		replacement, matched := replaceAnnotationLine(trimmed, prefix, key, newLine, value)
		if !matched {
			result = append(result, line)
			continue
		}
		found = true
		if replacement != trimmed {
			modified = true
		}
		if replacement != "" {
			result = append(result, replacement)
		}
	}

	if !found && value != "" {
		result = insertAfterAnnotations(result, newLine, marker)
		modified = true
	}

	if !modified {
		return false, nil
	}

	return true, os.WriteFile(path, []byte(strings.Join(result, "\n")), 0644)
}
