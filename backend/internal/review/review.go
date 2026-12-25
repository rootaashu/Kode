package review

import (
	"strings"
	"unicode/utf8"
)

type Finding struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	Title    string `json:"title"`
	Message  string `json:"message"`
	Line     int    `json:"line"`
}

type Result struct {
	Language string    `json:"language"`
	Lines    int       `json:"lines"`
	Findings []Finding `json:"findings"`
}

func Analyze(code, language string) Result {
	lines := strings.Split(code, "\n")

	result := Result{
		Language: language,
		Lines:    len(lines),
		Findings: []Finding{},
	}

	if !utf8.ValidString(code) {
		return result
	}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Rule 1: Detect long lines
		if len(line) > 120 {
			result.Findings = append(result.Findings, Finding{
				Rule:     "LONG_LINE",
				Severity: "info",
				Title:    "Long line",
				Message:  "Consider splitting this line to improve readability.",
				Line:     i + 1,
			})
		}

		// Rule 2: Detect namespace usage in C++
		if trimmed == "using namespace std;" &&
			strings.EqualFold(language, "cpp") {
			result.Findings = append(result.Findings, Finding{
				Rule:     "CPP_NAMESPACE",
				Severity: "info",
				Title:    "Namespace usage",
				Message:  "Consider using explicit std:: qualifiers in larger projects.",
				Line:     i + 1,
			})
		}

		// Rule 3: Detect non-standard C++ header
		if strings.Contains(trimmed, "bits/stdc++.h") &&
			strings.EqualFold(language, "cpp") {
			result.Findings = append(result.Findings, Finding{
				Rule:     "CPP_NON_STANDARD_HEADER",
				Severity: "warning",
				Title:    "Non-standard header",
				Message:  "bits/stdc++.h is compiler-specific. Prefer standard headers for portability.",
				Line:     i + 1,
			})
		}
	}

	return result
}
