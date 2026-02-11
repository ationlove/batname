package batname

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Expression represents a parsed expression
type Expression struct {
	pattern    string
	braceRegex *regexp.Regexp
}

// NewExpression creates a new Expression
func NewExpression(pattern string) *Expression {
	return &Expression{
		pattern:    pattern,
		braceRegex: regexp.MustCompile(`\{[^}]*\}`),
	}
}

// Evaluate evaluates the expression with given index
func (e *Expression) Evaluate(index int) string {
	result := e.pattern
	now := time.Now()

	// Find all brace expressions
	matches := e.braceRegex.FindAllString(e.pattern, -1)

	for _, match := range matches {
		inner := match[1 : len(match)-1] // Remove { and }
		replacement := e.evaluateInner(inner, index, now)
		result = strings.Replace(result, match, replacement, 1)
	}

	return result
}

// EvaluateForSuffix evaluates expression for suffix (no index reset)
func (e *Expression) EvaluateForSuffix(index int) string {
	return e.Evaluate(index)
}

// evaluateInner evaluates the content inside braces
func (e *Expression) evaluateInner(inner string, index int, now time.Time) string {
	// Check for number pattern (zeros only)
	if isNumberPattern(inner) {
		return formatNumber(index, len(inner))
	}

	// Check for date/time shortcuts
	switch inner {
	case "date":
		return now.Format("2006-01-02")
	case "time":
		return now.Format("150405")
	case "datetime":
		return now.Format("2006-01-02 150405")
	case "ticks":
		return fmt.Sprintf("%d", now.UnixMilli())
	}

	// Check for time format patterns
	if hasTimePattern(inner) {
		return formatTime(inner, now)
	}

	// Check for mixed patterns (number + time)
	if hasMixedPattern(inner) {
		return formatMixed(inner, index, now)
	}

	// Return as-is if not recognized
	return "{" + inner + "}"
}

// isNumberPattern checks if inner is a number pattern (only zeros)
func isNumberPattern(inner string) bool {
	if len(inner) == 0 {
		return false
	}
	for _, c := range inner {
		if c != '0' {
			return false
		}
	}
	return true
}

// formatNumber formats the index with zero padding
func formatNumber(index int, width int) string {
	format := fmt.Sprintf("%%0%dd", width)
	return fmt.Sprintf(format, index)
}

// hasTimePattern checks if string contains time pattern characters
func hasTimePattern(inner string) bool {
	timePatterns := []string{"yyyy", "yy", "MM", "dd", "HH", "hh", "mm", "ss"}
	for _, p := range timePatterns {
		if strings.Contains(inner, p) {
			return true
		}
	}
	return false
}

// hasMixedPattern checks if string contains both time and number patterns
func hasMixedPattern(inner string) bool {
	return strings.Contains(inner, "0") && hasTimePattern(inner)
}

// formatTime formats time according to pattern
func formatTime(pattern string, now time.Time) string {
	result := pattern

	// Order matters - longer patterns first
	result = strings.ReplaceAll(result, "yyyy", now.Format("2006"))
	result = strings.ReplaceAll(result, "MM", now.Format("01"))
	result = strings.ReplaceAll(result, "dd", now.Format("02"))
	result = strings.ReplaceAll(result, "HH", now.Format("15"))
	result = strings.ReplaceAll(result, "hh", formatHour12(now))
	result = strings.ReplaceAll(result, "mm", now.Format("04"))
	result = strings.ReplaceAll(result, "ss", now.Format("05"))
	result = strings.ReplaceAll(result, "yy", now.Format("06"))

	return result
}

// formatHour12 formats hour in 12-hour format
func formatHour12(now time.Time) string {
	h := now.Hour()
	if h == 0 {
		return "12"
	}
	if h > 12 {
		h -= 12
	}
	return fmt.Sprintf("%02d", h)
}

// formatMixed formats patterns with both time and number
func formatMixed(pattern string, index int, now time.Time) string {
	// Extract number part (leading zeros)
	numStart := strings.Index(pattern, "0")
	if numStart == -1 {
		return formatTime(pattern, now)
	}

	// Find the end of zeros
	numEnd := numStart
	for numEnd < len(pattern) && pattern[numEnd] == '0' {
		numEnd++
	}

	numWidth := numEnd - numStart
	numStr := formatNumber(index, numWidth)

	// Replace number part and format time
	result := pattern[:numStart] + numStr + pattern[numEnd:]
	return formatTime(result, now)
}

// HasExpression checks if pattern contains any expression
func HasExpression(pattern string) bool {
	return strings.Contains(pattern, "{") && strings.Contains(pattern, "}")
}

// EvaluateSuffixExpression evaluates expression for suffix renaming
func EvaluateSuffixExpression(pattern string, index int) string {
	if !HasExpression(pattern) {
		return pattern
	}
	expr := NewExpression(pattern)
	return expr.EvaluateForSuffix(index)
}

// ParseNumberWidth parses the width from a number pattern like {000}
func ParseNumberWidth(pattern string) int {
	re := regexp.MustCompile(`\{(0+)\}`)
	matches := re.FindStringSubmatch(pattern)
	if len(matches) > 1 {
		return len(matches[1])
	}
	return 0
}

// ValidateExpression validates an expression pattern
func ValidateExpression(pattern string) error {
	// Check for balanced braces
	braceCount := 0
	for _, c := range pattern {
		if c == '{' {
			braceCount++
		} else if c == '}' {
			braceCount--
			if braceCount < 0 {
				return fmt.Errorf("unbalanced braces in expression")
			}
		}
	}
	if braceCount != 0 {
		return fmt.Errorf("unbalanced braces in expression")
	}
	return nil
}

// String returns the pattern string
func (e *Expression) String() string {
	return e.pattern
}

// SplitPath splits a filepath into directory, basename (without ext), and extension
func SplitPath(path string) (dir, name, ext string) {
	dir = filepath.Dir(path)
	fullName := filepath.Base(path)
	ext = filepath.Ext(fullName)
	name = fullName[:len(fullName)-len(ext)]
	return
}

// JoinPath joins directory, name and extension
func JoinPath(dir, name, ext string) string {
	return filepath.Join(dir, name+ext)
}

// IsNumericOnly checks if string is all zeros
func IsNumericOnly(s string) bool {
	for _, c := range s {
		if c != '0' {
			return false
		}
	}
	return len(s) > 0
}

// CountZeros counts leading zeros in pattern
func CountZeros(pattern string) int {
	count := 0
	for _, c := range pattern {
		if c == '0' {
			count++
		} else {
			break
		}
	}
	return count
}
