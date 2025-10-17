package dockerfile

import (
	"fmt"
	"log"
)

// Analyzer анализирует Dockerfile на соответствие правилам
type Analyzer struct {
	rules []Rule
}

// NewAnalyzer создает новый анализатор
func NewAnalyzer() *Analyzer {
	return &Analyzer{
		rules: make([]Rule, 0),
	}
}

// AddRule добавляет правило для проверки
func (a *Analyzer) AddRule(rule Rule) {
	a.rules = append(a.rules, rule)
	log.Printf("✅ Добавлено правило: %s", rule.Name())
}

// Analyze выполняет анализ Dockerfile
func (a *Analyzer) Analyze(content string) (*AnalysisResult, error) {
	if content == "" {
		return nil, fmt.Errorf("пустое содержимое Dockerfile")
	}

	// Парсим Dockerfile
	dockerfile := ParseDockerfile(content)

	// Применяем все правила
	var allViolations []Violation
	for _, rule := range a.rules {
		violations := rule.Check(dockerfile)
		allViolations = append(allViolations, violations...)
	}

	result := &AnalysisResult{
		TotalIssues: len(allViolations),
		Violations:  allViolations,
		Summary:     a.generateSummary(allViolations),
	}

	return result, nil
}

// AnalysisResult результат анализа
type AnalysisResult struct {
	TotalIssues int         `json:"total_issues"`
	Violations  []Violation `json:"violations"`
	Summary     Summary     `json:"summary"`
}

// Summary сводка по результатам анализа
type Summary struct {
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
	Info     int `json:"info"`
}

// generateSummary генерирует сводку по нарушениям
func (a *Analyzer) generateSummary(violations []Violation) Summary {
	summary := Summary{}

	for _, v := range violations {
		switch v.Severity {
		case SeverityError:
			summary.Errors++
		case SeverityWarning:
			summary.Warnings++
		case SeverityInfo:
			summary.Info++
		}
	}

	return summary
}

// HasCriticalIssues проверяет наличие критических проблем
func (r *AnalysisResult) HasCriticalIssues() bool {
	return r.Summary.Errors > 0
}

// FormatReport форматирует отчет в читаемый вид
func (r *AnalysisResult) FormatReport() string {
	if r.TotalIssues == 0 {
		return "✅ Не найдено проблем. Dockerfile соответствует всем правилам."
	}

	report := fmt.Sprintf("📊 Найдено проблем: %d (ошибок: %d, предупреждений: %d)\n\n",
		r.TotalIssues, r.Summary.Errors, r.Summary.Warnings)

	for i, v := range r.Violations {
		icon := "ℹ️"
		if v.Severity == SeverityError {
			icon = "❌"
		} else if v.Severity == SeverityWarning {
			icon = "⚠️"
		}

		report += fmt.Sprintf("%d. %s [%s] %s\n", i+1, icon, v.Rule, v.Message)

		if v.Line > 0 {
			report += fmt.Sprintf("   Строка: %d\n", v.Line)
		}

		if v.Instruction != "" {
			report += fmt.Sprintf("   Инструкция: %s\n", v.Instruction)
		}

		if v.Suggestion != "" {
			report += fmt.Sprintf("   💡 Рекомендация: %s\n", v.Suggestion)
		}

		report += "\n"
	}

	return report
}
