package dockerfile

// Severity уровень серьезности нарушения
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

// Violation представляет нарушение правила в Dockerfile
type Violation struct {
	Rule        string   `json:"rule"`
	Severity    Severity `json:"severity"`
	Message     string   `json:"message"`
	Line        int      `json:"line"`
	Instruction string   `json:"instruction,omitempty"`
	Suggestion  string   `json:"suggestion,omitempty"`
}

func (v *Violation) String() string {
	return v.Message
}
