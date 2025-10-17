package rules

import (
	"regexp"
	"strings"

	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/jenkins"
)

// InsecureCheckoutRule проверяет безопасность checkout операций
type InsecureCheckoutRule struct{}

func NewInsecureCheckoutRule() *InsecureCheckoutRule {
	return &InsecureCheckoutRule{}
}

func (r *InsecureCheckoutRule) Name() string {
	return "insecure-checkout"
}

func (r *InsecureCheckoutRule) Description() string {
	return "Git checkout должен быть выполнен безопасно"
}

func (r *InsecureCheckoutRule) Check(jenkinsfile *jenkins.JenkinsfileContent) []jenkins.Violation {
	var violations []jenkins.Violation

	// Проверяем использование HTTP вместо HTTPS для git
	httpGitRegex := regexp.MustCompile(`git.*http://`)
	for i, line := range jenkinsfile.Lines {
		if httpGitRegex.MatchString(strings.ToLower(line)) {
			violations = append(violations, jenkins.Violation{
				Rule:        r.Name(),
				Severity:    jenkins.SeverityError,
				Message:     "Использование HTTP для Git clone вместо HTTPS",
				Line:        i + 1,
				CodeSnippet: line,
				Suggestion:  "Используйте HTTPS URL для Git репозиториев",
			})
		}
	}

	// Проверяем checkout без credentialsId
	checkoutRegex := regexp.MustCompile(`(?i)git\s+.*url.*['"]https?://`)
	credentialsRegex := regexp.MustCompile(`(?i)credentialsId`)

	for i, line := range jenkinsfile.Lines {
		if checkoutRegex.MatchString(line) {
			// Проверяем следующие несколько строк на наличие credentialsId
			hasCredentials := false
			for j := i; j < len(jenkinsfile.Lines) && j < i+5; j++ {
				if credentialsRegex.MatchString(jenkinsfile.Lines[j]) {
					hasCredentials = true
					break
				}
			}

			if !hasCredentials && !strings.Contains(strings.ToLower(line), "credentialsid") {
				violations = append(violations, jenkins.Violation{
					Rule:        r.Name(),
					Severity:    jenkins.SeverityWarning,
					Message:     "Git checkout без явного указания credentialsId",
					Line:        i + 1,
					CodeSnippet: line,
					Suggestion:  "Явно укажите credentialsId для Git операций",
				})
			}
		}
	}

	// Проверяем использование checkout без stage
	if jenkinsfile.HasPipeline && len(jenkinsfile.Stages) == 0 {
		if jenkinsfile.ContainsPattern("checkout") || jenkinsfile.ContainsPattern("git") {
			violations = append(violations, jenkins.Violation{
				Rule:       r.Name(),
				Severity:   jenkins.SeverityInfo,
				Message:    "Checkout выполняется вне stages",
				Suggestion: "Рекомендуется выполнять checkout в отдельном stage для лучшей читаемости",
			})
		}
	}

	// Проверяем shallow clone без защиты
	shallowCloneRegex := regexp.MustCompile(`(?i)clone.*--depth\s*1`)
	for i, line := range jenkinsfile.Lines {
		if shallowCloneRegex.MatchString(line) {
			violations = append(violations, jenkins.Violation{
				Rule:        r.Name(),
				Severity:    jenkins.SeverityInfo,
				Message:     "Использование shallow clone может привести к проблемам с некоторыми операциями",
				Line:        i + 1,
				CodeSnippet: line,
				Suggestion:  "Убедитесь, что shallow clone подходит для вашего workflow",
			})
		}
	}

	return violations
}
