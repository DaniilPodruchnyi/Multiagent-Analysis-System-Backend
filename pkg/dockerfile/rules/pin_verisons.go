package rules

import (
	"strings"

	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/dockerfile"
)

// PinVersionsRule проверяет, что версии базовых образов и пакетов зафиксированы
type PinVersionsRule struct{}

func NewPinVersionsRule() *PinVersionsRule {
	return &PinVersionsRule{}
}

func (r *PinVersionsRule) Name() string {
	return "pin-versions"
}

func (r *PinVersionsRule) Description() string {
	return "Версии базовых образов и пакетов должны быть явно указаны"
}

func (r *PinVersionsRule) Check(input_dockerfile *dockerfile.DockerfileContent) []dockerfile.Violation {
	var violations []dockerfile.Violation

	// Проверяем инструкции FROM
	fromInstructions := input_dockerfile.GetInstructionsByType("FROM")
	for _, from := range fromInstructions {
		if !r.hasVersionTag(from.Args) {
			violations = append(violations, dockerfile.Violation{
				Rule:        r.Name(),
				Severity:    dockerfile.SeverityWarning,
				Message:     "Базовый образ использует тег 'latest' или не имеет явной версии",
				Line:        from.Line,
				Instruction: from.RawLine,
				Suggestion:  "Используйте конкретную версию образа, например: alpine:3.18",
			})
		}
	}

	// Проверяем инструкции RUN с установкой пакетов
	runInstructions := input_dockerfile.GetInstructionsByType("RUN")
	for _, run := range runInstructions {
		if r.hasPackageInstall(run.Args) && !r.hasVersionPin(run.Args) {
			violations = append(violations, dockerfile.Violation{
				Rule:        r.Name(),
				Severity:    dockerfile.SeverityWarning,
				Message:     "Установка пакетов без указания версий",
				Line:        run.Line,
				Instruction: run.RawLine,
				Suggestion:  "Укажите конкретные версии пакетов, например: curl=7.68.0-1ubuntu2",
			})
		}
	}

	return violations
}

// hasVersionTag проверяет наличие тега версии в образе
func (r *PinVersionsRule) hasVersionTag(image string) bool {
	// Пропускаем алиасы (FROM ... AS ...)
	if strings.Contains(strings.ToUpper(image), " AS ") {
		parts := strings.Split(image, " ")
		image = parts[0]
	}

	// Проверяем наличие двоеточия с версией
	if !strings.Contains(image, ":") {
		return false
	}

	// Проверяем, что это не :latest
	parts := strings.Split(image, ":")
	if len(parts) < 2 {
		return false
	}

	tag := strings.TrimSpace(parts[len(parts)-1])
	return tag != "latest" && tag != ""
}

// hasPackageInstall проверяет, есть ли в команде установка пакетов
func (r *PinVersionsRule) hasPackageInstall(cmd string) bool {
	cmdLower := strings.ToLower(cmd)
	packageManagers := []string{"apt-get install", "apt install", "apk add", "yum install", "dnf install", "pip install", "npm install"}

	for _, pm := range packageManagers {
		if strings.Contains(cmdLower, pm) {
			return true
		}
	}
	return false
}

// hasVersionPin проверяет, есть ли фиксация версий в команде
func (r *PinVersionsRule) hasVersionPin(cmd string) bool {
	// Простая эвристика: проверяем наличие символов версионирования
	versionIndicators := []string{"=", "==", "@"}

	for _, indicator := range versionIndicators {
		if strings.Contains(cmd, indicator) {
			return true
		}
	}
	return false
}
