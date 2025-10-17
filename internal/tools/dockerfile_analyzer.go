package tools

import (
	"fmt"
	"log"
	"strings"

	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/dockerfile"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/dockerfile/rules"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/github"
	"github.com/ollama/ollama/api"
)

type DockerfileAnalyzerTool struct {
	githubToken string
}

func NewDockerfileAnalyzerTool(githubToken string) *DockerfileAnalyzerTool {
	return &DockerfileAnalyzerTool{
		githubToken: githubToken,
	}
}

func (t *DockerfileAnalyzerTool) Name() string {
	return "dockerfile_analyzer"
}

func (t *DockerfileAnalyzerTool) Description() string {
	return "Анализирует безопасность Dockerfile. Может работать двумя способами: 1) Анализировать Dockerfile из GitHub репозитория по ссылке, 2) Анализировать содержимое Dockerfile, переданное текстом. Используй когда пользователь просит проанализировать Dockerfile или проверить безопасность контейнеров."
}

func (t *DockerfileAnalyzerTool) GetDefinition() api.Tool {
	return api.Tool{
		Type: "function",
		Function: api.ToolFunction{
			Name:        t.Name(),
			Description: t.Description(),
			Parameters: api.ToolFunctionParameters{
				Type:     "object",
				Required: []string{}, // Ничего не обязательно - либо URL, либо content
				Properties: map[string]api.ToolProperty{
					"repository_url": {
						Type:        api.PropertyType{"string"},
						Description: "URL GitHub репозитория (например: https://github.com/owner/repo или owner/repo). Используй если пользователь указал ссылку на репозиторий.",
					},
					"dockerfile_path": {
						Type:        api.PropertyType{"string"},
						Description: "Опциональный путь к конкретному Dockerfile в репозитории (например: docker/Dockerfile). Работает только вместе с repository_url.",
					},
					"dockerfile_content": {
						Type:        api.PropertyType{"string"},
						Description: "Содержимое Dockerfile в виде текста. Используй если пользователь прикрепил содержимое Dockerfile или скопировал его в сообщение.",
					},
				},
			},
		},
	}
}

func (t *DockerfileAnalyzerTool) Execute(args map[string]interface{}) (string, error) {
	// Получаем параметры
	repoURL, hasRepoURL := args["repository_url"].(string)
	dockerfilePath, _ := args["dockerfile_path"].(string)
	dockerfileContent, hasContent := args["dockerfile_content"].(string)

	// Валидация: должен быть либо URL, либо content
	if (!hasRepoURL || repoURL == "" || repoURL == "null") && (!hasContent || dockerfileContent == "") {
		return t.createHelpMessage(), nil
	}

	// Если есть содержимое Dockerfile - анализируем его напрямую
	if hasContent && dockerfileContent != "" && dockerfileContent != "null" {
		log.Println("   📄 Анализ Dockerfile из переданного текста")
		return t.analyzeDockerfileContent(dockerfileContent, "Переданный Dockerfile")
	}

	// Проверяем, что URL не null и не пустой
	if repoURL == "" || repoURL == "null" {
		return t.createHelpMessage(), nil
	}

	// Если есть URL - анализируем репозиторий
	log.Printf("   🔍 Анализ Dockerfile в репозитории: %s", repoURL)
	if dockerfilePath != "" {
		log.Printf("   📄 Путь: %s", dockerfilePath)
	} else {
		log.Println("   🔎 Автопоиск всех Dockerfile")
	}

	return t.analyzeRepository(repoURL, dockerfilePath)
}

// createHelpMessage создает сообщение с инструкцией для пользователя
func (t *DockerfileAnalyzerTool) createHelpMessage() string {
	return `📋 Для анализа Dockerfile необходимо указать один из вариантов:

1️⃣ **Ссылка на GitHub репозиторий:**
   Пример: "Проанализируй Dockerfile в репозитории https://github.com/owner/repo"

2️⃣ **Текст Dockerfile:**
   Пример: "Проанализируй этот Dockerfile: FROM alpine:3.18..."

💡 Пожалуйста, укажите либо ссылку на репозиторий, либо содержимое Dockerfile для анализа.`
}

// analyzeDockerfileContent анализирует содержимое Dockerfile напрямую
func (t *DockerfileAnalyzerTool) analyzeDockerfileContent(content, filename string) (string, error) {
	// Создаем анализатор с правилами
	analyzer := dockerfile.NewAnalyzer()
	analyzer.AddRule(rules.NewNoRootUserRule())
	analyzer.AddRule(rules.NewPinVersionsRule())

	var report strings.Builder
	report.WriteString(fmt.Sprintf("📄 Анализ: %s\n", filename))
	report.WriteString(strings.Repeat("─", 50) + "\n\n")

	// Анализируем
	result, err := analyzer.Analyze(content)
	if err != nil {
		return "", fmt.Errorf("ошибка анализа Dockerfile: %w", err)
	}

	// Добавляем результаты в отчет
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

// analyzeRepository анализирует Dockerfile в GitHub репозитории
func (t *DockerfileAnalyzerTool) analyzeRepository(repoURL, dockerfilePath string) (string, error) {
	// Парсим URL репозитория
	repo, err := github.ParseRepoURL(repoURL)
	if err != nil {
		return "", fmt.Errorf("неверный URL репозитория: %w", err)
	}

	// Создаем GitHub клиент
	githubClient := github.NewClient(t.githubToken)

	// Создаем анализатор с правилами
	analyzer := dockerfile.NewAnalyzer()
	analyzer.AddRule(rules.NewNoRootUserRule())
	analyzer.AddRule(rules.NewPinVersionsRule())

	var report strings.Builder
	report.WriteString(fmt.Sprintf("📦 Репозиторий: %s\n\n", repo.String()))

	// Определяем список файлов для анализа
	var dockerfilePaths []string
	if dockerfilePath != "" {
		// Анализируем конкретный файл
		dockerfilePaths = []string{dockerfilePath}
	} else {
		// Автоматический поиск всех Dockerfile
		foundFiles, err := githubClient.FindDockerfiles(repo.Owner, repo.Name, repo.Branch)
		if err != nil {
			return "", fmt.Errorf("ошибка поиска Dockerfile: %w", err)
		}
		if len(foundFiles) == 0 {
			return "⚠️ Dockerfile не найдены в репозитории", nil
		}
		dockerfilePaths = foundFiles
		report.WriteString(fmt.Sprintf("🔍 Найдено Dockerfile: %d\n\n", len(foundFiles)))
	}

	totalIssues := 0
	analyzedFiles := 0
	failedFiles := 0
	criticalFiles := []string{}

	// Анализируем каждый Dockerfile
	for _, path := range dockerfilePaths {
		report.WriteString(strings.Repeat("─", 50) + "\n")
		report.WriteString(fmt.Sprintf("📄 %s\n", path))
		report.WriteString(strings.Repeat("─", 50) + "\n\n")

		// Получаем содержимое файла
		content, err := repo.GetDockerfile(githubClient, path)
		if err != nil {
			report.WriteString(fmt.Sprintf("❌ Не удалось получить файл: %v\n\n", err))
			failedFiles++
			continue
		}

		// Анализируем
		result, err := analyzer.Analyze(content)
		if err != nil {
			report.WriteString(fmt.Sprintf("❌ Ошибка анализа: %v\n\n", err))
			failedFiles++
			continue
		}

		// Добавляем результаты в отчет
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
