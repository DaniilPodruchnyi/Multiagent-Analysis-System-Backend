package tools

import "github.com/ollama/ollama/api"

// Tool - интерфейс для всех инструментов
type Tool interface {
	// Name возвращает уникальное имя инструмента
	Name() string

	// Description возвращает описание инструмента для LLM
	Description() string

	// GetDefinition возвращает определение инструмента для Ollama API
	GetDefinition() api.Tool

	// Execute выполняет инструмент с заданными аргументами
	Execute(args map[string]interface{}) (string, error)
}
