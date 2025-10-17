package rules

import (
	"regexp"
	"strings"

	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/jenkins"
)

// HardcodedCredentialsRule проверяет наличие жестко заданных credentials
type HardcodedCredentialsRule struct{}

func NewHardcodedCredentialsRule() *HardcodedCredentialsRule {
	return &HardcodedCredentialsRule{}
}

func (r *HardcodedCredentialsRule) Name() string {
	return "hardcoded-credentials"
}

func (r *HardcodedCredentialsRule) Description() string {
	return "Credentials не должны быть жестко заданы в коде"
}

func (r *HardcodedCredentialsRule) Check(jenkinsfile *jenkins.JenkinsfileContent) []jenkins.Violation {
	var violations []jenkins.Violation

	// Паттерны для поиска hardcoded credentials
	patterns := []struct {
		regex      *regexp.Regexp
		name       string
		suggestion string
	}{
		{
			regex:      regexp.MustCompile(`(?i)(password|passwd|pwd)\s*[:=]\s*['"]([^'"]+)['"]`),
			name:       "Hardcoded password",
			suggestion: "Используйте credentials() или environment variables",
		},
		{
			regex:      regexp.MustCompile(`(?i)(api[_-]?key|apikey)\s*[:=]\s*['"]([^'"]+)['"]`),
			name:       "Hardcoded API key",
			suggestion: "Используйте credentials() для хранения API ключей",
		},
		{
			regex:      regexp.MustCompile(`(?i)(token|auth[_-]?token)\s*[:=]\s*['"]([^'"]+)['"]`),
			name:       "Hardcoded token",
			suggestion: "Используйте credentials() для хранения токенов",
		},
		{
			regex:      regexp.MustCompile(`(?i)(username|user)\s*[:=]\s*['"]([^'"]+)['"].*(?i)(password|passwd)\s*[:=]\s*['"]([^'"]+)['"]`),
			name:       "Hardcoded username/password pair",
			suggestion: "Используйте usernamePassword credentials",
		},
		{
			regex:      regexp.MustCompile(`https?://[^:]+:[^@]+@`),
			name:       "Credentials in URL",
			suggestion: "Не включайте credentials в URL, используйте Jenkins credentials",
		},
	}

	for _, pattern := range patterns {
		for i, line := range jenkinsfile.Lines {
			// Пропускаем комментарии
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") {
				continue
			}

			if pattern.regex.MatchString(line) {
				// Проверяем, что это не использование credentials()
				if !strings.Contains(strings.ToLower(line), "credentials(") {
					violations = append(violations, jenkins.Violation{
						Rule:        r.Name(),
						Severity:    jenkins.SeverityError,
						Message:     pattern.name + " обнаружен в коде",
						Line:        i + 1,
						CodeSnippet: line,
						Suggestion:  pattern.suggestion,
					})
				}
			}
		}
	}

	// Проверяем использование environment variables
	if !jenkinsfile.ContainsPattern("credentials(") {
		// Проверяем есть ли явные упоминания паролей/ключей
		sensitiveKeywords := []string{"password", "token", "api_key", "apikey", "secret"}
		for _, keyword := range sensitiveKeywords {
			lines := jenkinsfile.FindLinesWithPattern(keyword)
			if len(lines) > 0 {
				violations = append(violations, jenkins.Violation{
					Rule:       r.Name(),
					Severity:   jenkins.SeverityWarning,
					Message:    "Обнаружены упоминания sensitive данных, но не используется credentials()",
					Line:       lines[0],
					Suggestion: "Используйте Jenkins credentials и функцию credentials() для безопасного хранения",
				})
				break
			}
		}
	}

	return violations
}
