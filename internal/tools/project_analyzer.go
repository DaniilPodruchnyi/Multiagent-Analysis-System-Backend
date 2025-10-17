package tools

import (
	"fmt"
	"log"
	"strings"

	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/dockerfile"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/dockerfile/rules"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/github"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/jenkins"
	jenkinsRules "github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/jenkins/rules"
	"github.com/ollama/ollama/api"
)

type ProjectAnalyzerTool struct {
	githubToken string
}

func NewProjectAnalyzerTool(githubToken string) *ProjectAnalyzerTool {
	return &ProjectAnalyzerTool{
		githubToken: githubToken,
	}
}

func (t *ProjectAnalyzerTool) Name() string {
	return "project_analyzer"
}

func (t *ProjectAnalyzerTool) Description() string {
	return "Комплексный анализ всего проекта в GitHub репозитории. Автоматически находит и анализирует ВСЕ Dockerfile и Jenkinsfile в репозитории. Используй когда пользователь просит 'проанализировать проект', 'проверить репозиторий' или подобные общие запросы без указания конкретного типа файлов."
}

func (t *ProjectAnalyzerTool) GetDefinition() api.Tool {
	return api.Tool{
		Type: "function",
		Function: api.ToolFunction{
			Name:        t.Name(),
			Description: t.Description(),
			Parameters: api.ToolFunctionParameters{
				Type:     "object",
				Required: []string{"repository_url"},
				Properties: map[string]api.ToolProperty{
					"repository_url": {
						Type:        api.PropertyType{"string"},
						Description: "URL GitHub репозитория для комплексного анализа",
					},
				},
			},
		},
	}
}

func (t *ProjectAnalyzerTool) Execute(args map[string]interface{}) (string, error) {
	repoURL, ok := args["repository_url"].(string)
	if !ok || repoURL == "" || repoURL == "null" {
		return t.createHelpMessage(), nil
	}

	log.Printf("   🔍 Комплексный анализ проекта: %s", repoURL)

	// Парсим URL репозитория
	repo, err := github.ParseRepoURL(repoURL)
	if err != nil {
		return "", fmt.Errorf("неверный URL репозитория: %w", err)
	}

	githubClient := github.NewClient(t.githubToken)

	var report strings.Builder
	report.WriteString("╔════════════════════════════════════════════════════╗\n")
	report.WriteString("║        🔍 КОМПЛЕКСНЫЙ АНАЛИЗ ПРОЕКТА              ║\n")
	report.WriteString("╚════════════════════════════════════════════════════╝\n\n")
	report.WriteString(fmt.Sprintf("📦 Репозиторий: %s\n\n", repo.String()))

	totalIssues := 0
	totalFiles := 0

	// ==================== АНАЛИЗ DOCKERFILE ====================
	log.Println("   📄 Поиск и анализ Dockerfile...")
	report.WriteString(strings.Repeat("═", 60) + "\n")
	report.WriteString("🐳 АНАЛИЗ DOCKERFILE\n")
	report.WriteString(strings.Repeat("═", 60) + "\n\n")

	dockerfiles, err := githubClient.FindDockerfiles(repo.Owner, repo.Name, repo.Branch)
	if err != nil {
		report.WriteString(fmt.Sprintf("⚠️  Ошибка поиска Dockerfile: %v\n\n", err))
	} else if len(dockerfiles) == 0 {
		report.WriteString("ℹ️  Dockerfile не найдены в репозитории\n\n")
	} else {
		report.WriteString(fmt.Sprintf("✅ Найдено Dockerfile: %d\n\n", len(dockerfiles)))

		dockerAnalyzer := dockerfile.NewAnalyzer()
		dockerAnalyzer.AddRule(rules.NewNoRootUserRule())
		dockerAnalyzer.AddRule(rules.NewPinVersionsRule())

		for _, path := range dockerfiles {
			report.WriteString(strings.Repeat("─", 60) + "\n")
			report.WriteString(fmt.Sprintf("📄 %s\n", path))
			report.WriteString(strings.Repeat("─", 60) + "\n\n")

			content, err := repo.GetDockerfile(githubClient, path)
			if err != nil {
				report.WriteString(fmt.Sprintf("❌ Не удалось получить файл: %v\n\n", err))
				continue
			}

			result, err := dockerAnalyzer.Analyze(content)
			if err != nil {
				report.WriteString(fmt.Sprintf("❌ Ошибка анализа: %v\n\n", err))
				continue
			}

			report.WriteString(result.FormatReport())
			report.WriteString("\n")

			totalIssues += result.TotalIssues
			totalFiles++
		}
	}

	// ==================== АНАЛИЗ JENKINSFILE ====================
	log.Println("   🔧 Поиск и анализ Jenkinsfile...")
	report.WriteString(strings.Repeat("═", 60) + "\n")
	report.WriteString("🔧 АНАЛИЗ JENKINSFILE\n")
	report.WriteString(strings.Repeat("═", 60) + "\n\n")

	jenkinsfiles, err := githubClient.FindJenkinsfiles(repo.Owner, repo.Name, repo.Branch)
	if err != nil {
		report.WriteString(fmt.Sprintf("⚠️  Ошибка поиска Jenkinsfile: %v\n\n", err))
	} else if len(jenkinsfiles) == 0 {
		report.WriteString("ℹ️  Jenkinsfile не найдены в репозитории\n\n")
	} else {
		report.WriteString(fmt.Sprintf("✅ Найдено Jenkinsfile: %d\n\n", len(jenkinsfiles)))

		jenkinsAnalyzer := jenkins.NewAnalyzer()
		jenkinsAnalyzer.AddRule(jenkinsRules.NewHardcodedCredentialsRule())
		jenkinsAnalyzer.AddRule(jenkinsRules.NewInsecureCheckoutRule())

		for _, path := range jenkinsfiles {
			report.WriteString(strings.Repeat("─", 60) + "\n")
			report.WriteString(fmt.Sprintf("📄 %s\n", path))
			report.WriteString(strings.Repeat("─", 60) + "\n\n")

			content, err := githubClient.GetFile(repo.Owner, repo.Name, path, repo.Branch)
			if err != nil {
				report.WriteString(fmt.Sprintf("❌ Не удалось получить файл: %v\n\n", err))
				continue
			}

			result, err := jenkinsAnalyzer.Analyze(content)
			if err != nil {
				report.WriteString(fmt.Sprintf("❌ Ошибка анализа: %v\n\n", err))
				continue
			}

			report.WriteString(result.FormatReport())
			report.WriteString("\n")

			totalIssues += result.TotalIssues
			totalFiles++
		}
	}

	// ==================== ИТОГОВАЯ СТАТИСТИКА ====================
	report.WriteString(strings.Repeat("═", 60) + "\n")
	report.WriteString("📊 ИТОГОВАЯ СТАТИСТИКА ПРОЕКТА\n")
	report.WriteString(strings.Repeat("═", 60) + "\n")
	report.WriteString(fmt.Sprintf("📦 Репозиторий: %s\n", repo.String()))
	report.WriteString(fmt.Sprintf("📄 Всего проанализировано файлов: %d\n", totalFiles))
	report.WriteString(fmt.Sprintf("   • Dockerfile: %d\n", len(dockerfiles)))
	report.WriteString(fmt.Sprintf("   • Jenkinsfile: %d\n", len(jenkinsfiles)))
	report.WriteString(fmt.Sprintf("🚨 Всего найдено проблем: %d\n", totalIssues))
	report.WriteString(strings.Repeat("═", 60) + "\n\n")

	if totalIssues == 0 {
		report.WriteString("✨ Отлично! Проект прошел все проверки безопасности.\n")
	} else if totalIssues < 5 {
		report.WriteString("⚠️  Обнаружены некоторые проблемы. Рекомендуется исправить.\n")
	} else {
		report.WriteString("🔴 Обнаружено множество проблем безопасности. Требуется немедленное исправление.\n")
	}

	log.Printf("   ✅ Комплексный анализ завершен: %d проблем в %d файлах", totalIssues, totalFiles)
	return report.String(), nil
}

func (t *ProjectAnalyzerTool) createHelpMessage() string {
	return `📋 Для комплексного анализа проекта необходимо указать URL репозитория:

Пример: "Проанализируй проект https://github.com/owner/repo"

💡 Будут автоматически найдены и проанализированы:
   • Все Dockerfile
   • Все Jenkinsfile
   
🔍 Для анализа конкретного типа файлов используйте специализированные инструменты.`
}
