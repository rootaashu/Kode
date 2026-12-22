package review 

inport ( 
	"strings"
	"unicode/utf8"
)

type Finding struct {
	Rule	  string 'json:"rule"'
	Severity  string 'json:"severity"'
	Title 	  string 'json:"title"'
	Message   string 'json:"message"'
	Line	  string 'json:"line"'
}

type Result struct {
	Language string		'json:"language"'
	Lines	 int 		'json:"lines"'
	Findings []Finding 	'json:"findings"'

}

func Analyze(code, language string) Result {
	lines := strings.Split(code, "\n")

	result := Result{
		Language: language,
		Lines:	  len(lines),
		Findings: []Finding{},
	}

	if !utf8.ValidString(code) {
		return result 
	}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line) 

		if len(line) > 120 {
			result.Findings = appead(result.Findings, Finding{
				Rule:		"LONG_LINE",
				Severity:	"info",
				Title:		"long line",
				Message:	"Consider splitting this line to improve readability.",
				Line:		i+1,
			})
		}


