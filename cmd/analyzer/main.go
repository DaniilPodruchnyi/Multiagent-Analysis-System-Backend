package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/dockerfile"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/dockerfile/rules"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/github"
)

func main() {
	repoURL := flag.String("repo", "", "URL GitHub репозитория (обязательно)")
	token := flag.String("token", "", "GitHub токен (опционально)")
	flag.Parse()

	if *repoURL == "" {
		fmt.Println("❌ Ошибка: необходимо указать URL репозитория")
		fmt.Println("\nИспользование:")
		fmt.Println("  go run cmd/analyzer_auto/main.go -repo https://github.com/owner/repo")
		fmt.Println("  go run cmd/analyzer_auto/main.go -repo owner/repo -token YOUR_GITHUB_TOKEN")
		os.Exit(1)
	}

	fmt.Println("╔═══════════════════════════════════════════════════════╗")
	fmt.Println("║   🐳 Dockerfile Auto-Discovery Security Analyzer    ║")
	fmt.Println("╚═══════════════════════════════════════════════════════╝")
	fmt.Println()

	repo, err := github.ParseRepoURL(*repoURL)
	if err != nil {
		log.Fatalf("❌ Ошибка парсинга URL репозитория: %v", err)
	}

	fmt.Printf("📦 Репозиторий: %s\n", repo.String())
	fmt.Println()

	githubClient := github.NewClient(*token)

	// Автоматический поиск всех Dockerfile
	fmt.Println("🔍 Поиск Dockerfile в репозитории...")
	dockerfiles, err := githubClient.FindDockerfiles(repo.Owner, repo.Name, repo.Branch)
	if err != nil {
		log.Fatalf("❌ Ошибка поиска Dockerfile: %v", err)
	}

	if len(dockerfiles) == 0 {
		fmt.Println("⚠️  Dockerfile не найдены в репозитории")
		os.Exit(0)
	}

	fmt.Printf("✅ Найдено Dockerfile: %d\n\n", len(dockerfiles))
	for i, path := range dockerfiles {
		fmt.Printf("   %d. %s\n", i+1, path)
	}
	fmt.Println()

	// Создаем анализатор
	analyzer := dockerfile.NewAnalyzer()
	analyzer.AddRule(rules.NewNoRootUserRule())
	analyzer.AddRule(rules.NewPinVersionsRule())

	fmt.Println("🔍 Зарегистрированные правила:")
	fmt.Println("   • no-root-user: Проверка использования непривилегированного пользователя")
	fmt.Println("   • pin-versions: Проверка фиксации версий образов и пакетов")
	fmt.Println()

	totalIssues := 0
	analyzedFiles := 0
	failedFiles := 0
	criticalFiles := []string{}

	// Анализируем каждый Dockerfile
	for _, path := range dockerfiles {
		fmt.Println(strings.Repeat("═", 60))
		fmt.Printf("📄 Анализ: %s\n", path)
		fmt.Println(strings.Repeat("═", 60))

		content, err := repo.GetDockerfile(githubClient, path)
		if err != nil {
			fmt.Printf("❌ Не удалось получить файл: %v\n\n", err)
			failedFiles++
			continue
		}

		fmt.Printf("✅ Файл получен (%d байт)\n\n", len(content))

		result, err := analyzer.Analyze(content)
		if err != nil {
			fmt.Printf("❌ Ошибка анализа: %v\n\n", err)
			failedFiles++
			continue
		}

		fmt.Println(result.FormatReport())

		if result.HasCriticalIssues() {
			criticalFiles = append(criticalFiles, path)
		}

		totalIssues += result.TotalIssues
		analyzedFiles++
		fmt.Println()
	}

	// Итоговая статистика
	fmt.Println(strings.Repeat("═", 60))
	fmt.Println("📊 ИТОГОВАЯ СТАТИСТИКА")
	fmt.Println(strings.Repeat("═", 60))
	fmt.Printf("🔍 Найдено Dockerfile: %d\n", len(dockerfiles))
	fmt.Printf("✅ Проанализировано: %d\n", analyzedFiles)
	fmt.Printf("❌ Не удалось проанализировать: %d\n", failedFiles)
	fmt.Printf("🚨 Всего найдено проблем: %d\n", totalIssues)

	if len(criticalFiles) > 0 {
		fmt.Printf("\n🔴 Файлы с критическими проблемами (%d):\n", len(criticalFiles))
		for _, path := range criticalFiles {
			fmt.Printf("   • %s\n", path)
		}
	}

	fmt.Println(strings.Repeat("═", 60))

	if totalIssues > 0 {
		fmt.Println("\n⚠️  Обнаружены проблемы безопасности. Рекомендуется исправить.")
		os.Exit(1)
	} else {
		fmt.Println("\n✨ Все проверки пройдены успешно!")
	}
}
