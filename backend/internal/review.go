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


