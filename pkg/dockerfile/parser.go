package dockerfile

import (
	"bufio"
	"strings"
)

// Instruction представляет одну инструкцию Dockerfile
type Instruction struct {
	Type    string // FROM, RUN, USER и т.д.
	Args    string // Аргументы инструкции
	Line    int    // Номер строки
	RawLine string // Исходная строка
}

// DockerfileContent содержит распарсенный Dockerfile
type DockerfileContent struct {
	Instructions []Instruction
	RawContent   string
}

// ParseDockerfile парсит содержимое Dockerfile
func ParseDockerfile(content string) *DockerfileContent {
	scanner := bufio.NewScanner(strings.NewReader(content))

	var instructions []Instruction
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())

		// Пропускаем пустые строки и комментарии
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Находим первый пробел для разделения команды и аргументов
		parts := strings.SplitN(line, " ", 2)
		if len(parts) < 1 {
			continue
		}

		instructionType := strings.ToUpper(parts[0])
		args := ""
		if len(parts) > 1 {
			args = strings.TrimSpace(parts[1])
		}

		instructions = append(instructions, Instruction{
			Type:    instructionType,
			Args:    args,
			Line:    lineNumber,
			RawLine: line,
		})
	}

	return &DockerfileContent{
		Instructions: instructions,
		RawContent:   content,
	}
}

// GetInstructionsByType возвращает все инструкции заданного типа
func (d *DockerfileContent) GetInstructionsByType(instructionType string) []Instruction {
	var result []Instruction
	for _, inst := range d.Instructions {
		if inst.Type == strings.ToUpper(instructionType) {
			result = append(result, inst)
		}
	}
	return result
}

// HasInstruction проверяет наличие инструкции
func (d *DockerfileContent) HasInstruction(instructionType string) bool {
	return len(d.GetInstructionsByType(instructionType)) > 0
}

// GetLastInstruction возвращает последнюю инструкцию заданного типа
func (d *DockerfileContent) GetLastInstruction(instructionType string) *Instruction {
	instructions := d.GetInstructionsByType(instructionType)
	if len(instructions) == 0 {
		return nil
	}
	return &instructions[len(instructions)-1]
}
