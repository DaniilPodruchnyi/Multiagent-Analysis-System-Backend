package rules

import (
	"strings"

	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/dockerfile"
)

// NoRootUserRule проверяет, что контейнер не запускается от root
type NoRootUserRule struct{}

func NewNoRootUserRule() *NoRootUserRule {
	return &NoRootUserRule{}
}

func (r *NoRootUserRule) Name() string {
	return "no-root-user"
}

func (r *NoRootUserRule) Description() string {
	return "Контейнер не должен запускаться от пользователя root"
}

func (r *NoRootUserRule) Check(input_dockerfile *dockerfile.DockerfileContent) []dockerfile.Violation {
	var violations []dockerfile.Violation

	// Проверяем наличие инструкции USER
	userInstructions := input_dockerfile.GetInstructionsByType("USER")

	if len(userInstructions) == 0 {
		violations = append(violations, dockerfile.Violation{
			Rule:       r.Name(),
			Severity:   dockerfile.SeverityError,
			Message:    "Отсутствует инструкция USER. Контейнер будет запущен от root пользователя",
			Line:       0,
			Suggestion: "Добавьте инструкцию: USER nonroot",
		})
		return violations
	}

	// Проверяем последнюю инструкцию USER
	lastUser := input_dockerfile.GetLastInstruction("USER")
	if lastUser != nil {
		username := strings.TrimSpace(lastUser.Args)

		// Проверяем опасные значения
		if username == "root" || username == "0" {
			violations = append(violations, dockerfile.Violation{
				Rule:        r.Name(),
				Severity:    dockerfile.SeverityError,
				Message:     "Контейнер явно запускается от пользователя root",
				Line:        lastUser.Line,
				Instruction: lastUser.RawLine,
				Suggestion:  "Создайте непривилегированного пользователя и используйте: USER nonroot",
			})
		}
	}

	return violations
}
