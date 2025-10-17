package tools

import (
	"fmt"
	"log"
	"strings"

	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/github"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/jenkins"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/jenkins/rules"
	"github.com/ollama/ollama/api"
)

type JenkinsAnalyzerTool struct {
	githubToken string
}

func NewJenkinsAnalyzerTool(githubToken string) *JenkinsAnalyzerTool {
	return &JenkinsAnalyzerTool{
		githubToken: githubToken,
	}
}

func (t *JenkinsAnalyzerTool) Name() string {
	return "jenkins_analyzer"
}

func (t *JenkinsAnalyzerTool) Description() string {
	return "Анализирует ТОЛЬКО Jenkinsfile на безопасность. Используй когда пользователь ЯВНО просит проанализировать Jenkinsfile, Jenkins pipeline или CI/CD конфигурацию. Не используй для общих запросов типа 'проанализируй проект'."
}

func (t *JenkinsAnalyzerTool) GetDefinition() api.Tool {
	return api.Tool{
		Type: "function",
		Function: api.ToolFunction{
			Name:        t.Name(),
			Description: t.Description(),
			Parameters: api.ToolFunctionParameters{
				Type:     "object",
				Required: []string{},
				Properties: map[string]api.ToolProperty{
					"repository_url": {
						Type:        api.PropertyType{"string"},
						Description: "URL GitHub репозитория с Jenkinsfile",
					},
					"jenkinsfile_path": {
						Type:        api.PropertyType{"string"},
						Description: "Путь к Jenkinsfile в репозитории (по умолчанию: Jenkinsfile)",
					},
					"jenkinsfile_content": {
						Type:        api.PropertyType{"string"},
						Description: "Содержимое Jenkinsfile в виде текста",
					},
				},
			},
		},
	}
}

func (t *JenkinsAnalyzerTool) Execute(args map[string]interface{}) (string, error) {
	repoURL, hasRepoURL := args["repository_url"].(string)
	jenkinsfilePath, hasPath := args["jenkinsfile_path"].(string)
	jenkinsfileContent, hasContent := args["jenkinsfile_content"].(string)

	// Валидация
	if (!hasRepoURL || repoURL == "" || repoURL == "null") && (!hasContent || jenkinsfileContent == "") {
		return t.createHelpMessage(), nil
	}

	// Анализ из текста
	if hasContent && jenkinsfileContent != "" && jenkinsfileContent != "null" {
		log.Println("   📄 Анализ Jenkinsfile из переданного текста")
		return t.analyzeJenkinsfileContent(jenkinsfileContent, "Переданный Jenkinsfile")
	}

	// Проверка URL
	if repoURL == "" || repoURL == "null" {
		return t.createHelpMessage(), nil
	}

	// Анализ из репозитория
	log.Printf("   🔍 Анализ Jenkinsfile в репозитории: %s", repoURL)

	// Если указан конкретный путь - анализируем только его
	if hasPath && jenkinsfilePath != "" && jenkinsfilePath != "null" {
		log.Printf("   📄 Путь: %s", jenkinsfilePath)
		return t.analyzeSingleFile(repoURL, jenkinsfilePath)
	}

	// Иначе - автопоиск всех Jenkinsfile
	log.Println("   🔎 Автопоиск всех Jenkinsfile")
	return t.analyzeRepository(repoURL)
}

// analyzeSingleFile анализирует один конкретный файл
func (t *JenkinsAnalyzerTool) analyzeSingleFile(repoURL, jenkinsfilePath string) (string, error) {
	repo, err := github.ParseRepoURL(repoURL)
	if err != nil {
		return "", fmt.Errorf("неверный URL репозитория: %w", err)
	}

	githubClient := github.NewClient(t.githubToken)

	content, err := githubClient.GetFile(repo.Owner, repo.Name, jenkinsfilePath, repo.Branch)
	if err != nil {
		return "", fmt.Errorf("не удалось получить Jenkinsfile: %w", err)
	}

	return t.analyzeJenkinsfileContent(content, fmt.Sprintf("%s/%s", repo.String(), jenkinsfilePath))
}

// analyzeRepository анализирует все Jenkinsfile в репозитории
func (t *JenkinsAnalyzerTool) analyzeRepository(repoURL string) (string, error) {
	repo, err := github.ParseRepoURL(repoURL)
	if err != nil {
		return "", fmt.Errorf("неверный URL репозитория: %w", err)
	}

	githubClient := github.NewClient(t.githubToken)

	// Автоматический поиск всех Jenkinsfile
	jenkinsfiles, err := githubClient.FindJenkinsfiles(repo.Owner, repo.Name, repo.Branch)
	if err != nil {
		return "", fmt.Errorf("ошибка поиска Jenkinsfile: %w", err)
	}

	if len(jenkinsfiles) == 0 {
		return "⚠️ Jenkinsfile не найдены в репозитории", nil
	}

	var report strings.Builder
	report.WriteString(fmt.Sprintf("📦 Репозиторий: %s\n\n", repo.String()))
	report.WriteString(fmt.Sprintf("🔍 Найдено Jenkinsfile: %d\n\n", len(jenkinsfiles)))

	// Выводим список найденных файлов
	for i, path := range jenkinsfiles {
		report.WriteString(fmt.Sprintf("   %d. %s\n", i+1, path))
	}
	report.WriteString("\n")

	totalIssues := 0
	analyzedFiles := 0
	failedFiles := 0
	criticalFiles := []string{}

	// Анализируем каждый Jenkinsfile
	for _, path := range jenkinsfiles {
		report.WriteString(strings.Repeat("─", 50) + "\n")
		report.WriteString(fmt.Sprintf("📄 %s\n", path))
		report.WriteString(strings.Repeat("─", 50) + "\n\n")

		// Получаем содержимое файла
		content, err := githubClient.GetFile(repo.Owner, repo.Name, path, repo.Branch)
		if err != nil {
			report.WriteString(fmt.Sprintf("❌ Не удалось получить файл: %v\n\n", err))
			failedFiles++
			continue
		}

		// Создаем анализатор
		analyzer := jenkins.NewAnalyzer()
		analyzer.AddRule(rules.NewHardcodedCredentialsRule())
		analyzer.AddRule(rules.NewInsecureCheckoutRule())

		// Анализируем
		result, err := analyzer.Analyze(content)
		if err != nil {
			report.WriteString(fmt.Sprintf("❌ Ошибка анализа: %v\n\n", err))
			failedFiles++
			continue
		}

		// Добавляем результаты
		report.WriteString(result.FormatReport())
		report.WriteString("\n")

		if result.HasCriticalIssues() {
			criticalFiles = append(criticalFiles, path)
		}

		totalIssues += result.TotalIssues
		analyzedFiles++
	}

	// Итоговая статистика
	report.WriteString(strings.Repeat("═", 50) + "\n")
	report.WriteString("📊 ИТОГОВАЯ СТАТИСТИКА\n")
	report.WriteString(strings.Repeat("═", 50) + "\n")
	report.WriteString(fmt.Sprintf("🔍 Найдено Jenkinsfile: %d\n", len(jenkinsfiles)))
	report.WriteString(fmt.Sprintf("✅ Проанализировано: %d\n", analyzedFiles))
	if failedFiles > 0 {
		report.WriteString(fmt.Sprintf("❌ Не удалось проанализировать: %d\n", failedFiles))
	}
	report.WriteString(fmt.Sprintf("🚨 Всего найдено проблем: %d\n", totalIssues))

	if len(criticalFiles) > 0 {
		report.WriteString(fmt.Sprintf("\n🔴 Файлы с критическими проблемами (%d):\n", len(criticalFiles)))
		for _, path := range criticalFiles {
			report.WriteString(fmt.Sprintf("   • %s\n", path))
		}
	}

	report.WriteString(strings.Repeat("═", 50) + "\n")

	if totalIssues == 0 {
		report.WriteString("\n✨ Все проверки пройдены успешно!")
	} else {
		report.WriteString("\n⚠️ Обнаружены проблемы безопасности. Рекомендуется исправить.")
	}

	log.Printf("   ✅ Анализ завершен: %d проблем в %d файлах", totalIssues, analyzedFiles)
	return report.String(), nil
}

func (t *JenkinsAnalyzerTool) createHelpMessage() string {
	return `📋 Для анализа Jenkinsfile необходимо указать один из вариантов:

1️⃣ **Ссылка на GitHub репозиторий:**
   Пример: "Проанализируй Jenkinsfile в репозитории https://github.com/owner/repo"

2️⃣ **Текст Jenkinsfile:**
   Пример: "Проанализируй этот Jenkinsfile: pipeline { agent any ... }"

💡 Пожалуйста, укажите либо ссылку на репозиторий, либо содержимое Jenkinsfile для анализа.`
}

func (t *JenkinsAnalyzerTool) analyzeJenkinsfileContent(content, filename string) (string, error) {
	analyzer := jenkins.NewAnalyzer()
	analyzer.AddRule(rules.NewHardcodedCredentialsRule())
	analyzer.AddRule(rules.NewInsecureCheckoutRule())

	var report strings.Builder
	report.WriteString(fmt.Sprintf("📄 Анализ: %s\n", filename))
	report.WriteString(strings.Repeat("─", 50) + "\n\n")

	result, err := analyzer.Analyze(content)
	if err != nil {
		return "", fmt.Errorf("ошибка анализа Jenkinsfile: %w", err)
	}

	report.WriteString(result.FormatReport())
	report.WriteString("\n")
	report.WriteString(strings.Repeat("═", 50) + "\n")

	if result.TotalIssues == 0 {
		report.WriteString("\n✨ Все проверки пройдены успешно!")
	} else {
		report.WriteString("\n⚠️ Обнаружены проблемы безопасности. Рекомендуется исправить.")
	}

	log.Printf("   ✅ Анализ завершен: %d проблем", result.TotalIssues)
	return report.String(), nil
}
