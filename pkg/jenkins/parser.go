package jenkins

import (
	"bufio"
	"regexp"
	"strings"
)

// Stage представляет один stage в Jenkinsfile
type Stage struct {
	Name    string
	Steps   []string
	Line    int
	Content string
}

// JenkinsfileContent содержит распарсенный Jenkinsfile
type JenkinsfileContent struct {
	Stages      []Stage
	RawContent  string
	Lines       []string
	HasPipeline bool
}

// ParseJenkinsfile парсит содержимое Jenkinsfile
func ParseJenkinsfile(content string) *JenkinsfileContent {
	scanner := bufio.NewScanner(strings.NewReader(content))

	var lines []string
	var stages []Stage
	hasPipeline := false

	lineNumber := 0
	var currentStage *Stage
	inStage := false
	braceLevel := 0

	stageRegex := regexp.MustCompile(`stage\s*\(\s*['"](.+?)['"]\s*\)`)

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		lines = append(lines, line)

		trimmedLine := strings.TrimSpace(line)

		// Проверяем наличие pipeline
		if strings.Contains(trimmedLine, "pipeline") && strings.Contains(trimmedLine, "{") {
			hasPipeline = true
		}

		// Ищем stage
		if matches := stageRegex.FindStringSubmatch(line); len(matches) > 1 {
			// Сохраняем предыдущий stage
			if currentStage != nil {
				stages = append(stages, *currentStage)
			}

			currentStage = &Stage{
				Name: matches[1],
				Line: lineNumber,
			}
			inStage = true
			braceLevel = 0
		}

		// Отслеживаем вложенность скобок
		if inStage {
			braceLevel += strings.Count(line, "{")
			braceLevel -= strings.Count(line, "}")

			if currentStage != nil {
				currentStage.Content += line + "\n"
				if trimmedLine != "" && !strings.HasPrefix(trimmedLine, "//") {
					currentStage.Steps = append(currentStage.Steps, trimmedLine)
				}
			}

			// Если закончился stage
			if braceLevel == 0 && currentStage != nil && len(currentStage.Content) > 0 {
				stages = append(stages, *currentStage)
				currentStage = nil
				inStage = false
			}
		}
	}

	// Добавляем последний stage если есть
	if currentStage != nil {
		stages = append(stages, *currentStage)
	}

	return &JenkinsfileContent{
		Stages:      stages,
		RawContent:  content,
		Lines:       lines,
		HasPipeline: hasPipeline,
	}
}

// GetStageByName возвращает stage по имени
func (j *JenkinsfileContent) GetStageByName(name string) *Stage {
	for _, stage := range j.Stages {
		if stage.Name == name {
			return &stage
		}
	}
	return nil
}

// HasStage проверяет наличие stage
func (j *JenkinsfileContent) HasStage(name string) bool {
	return j.GetStageByName(name) != nil
}

// ContainsPattern проверяет наличие паттерна в содержимом
func (j *JenkinsfileContent) ContainsPattern(pattern string) bool {
	return strings.Contains(strings.ToLower(j.RawContent), strings.ToLower(pattern))
}

// FindLinesWithPattern находит номера строк содержащих паттерн
func (j *JenkinsfileContent) FindLinesWithPattern(pattern string) []int {
	var lineNumbers []int
	pattern = strings.ToLower(pattern)

	for i, line := range j.Lines {
		if strings.Contains(strings.ToLower(line), pattern) {
			lineNumbers = append(lineNumbers, i+1)
		}
	}
	return lineNumbers
}
