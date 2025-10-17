package jenkins

// Severity уровень серьезности нарушения
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

// Violation представляет нарушение правила в Jenkinsfile
type Violation struct {
	Rule        string   `json:"rule"`
	Severity    Severity `json:"severity"`
	Message     string   `json:"message"`
	Line        int      `json:"line"`
	Stage       string   `json:"stage,omitempty"`
	Suggestion  string   `json:"suggestion,omitempty"`
	CodeSnippet string   `json:"code_snippet,omitempty"`
}

func (v *Violation) String() string {
	return v.Message
}
