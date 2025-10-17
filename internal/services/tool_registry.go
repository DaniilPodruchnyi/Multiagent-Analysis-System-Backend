package services

import (
	"fmt"
	"log"

	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/internal/tools"

	"github.com/ollama/ollama/api"
)

// ToolRegistry управляет всеми доступными инструментами
type ToolRegistry struct {
	tools map[string]tools.Tool
}

func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]tools.Tool),
	}
}

// Register регистрирует новый инструмент
func (r *ToolRegistry) Register(t tools.Tool) {
	name := t.Name()
	if _, exists := r.tools[name]; exists {
		log.Printf("⚠️  Инструмент '%s' уже зарегистрирован, перезапись", name)
	}
	r.tools[name] = t
	log.Printf("✅ Зарегистрирован инструмент: %s", name)
}

// Get возвращает инструмент по имени
func (r *ToolRegistry) Get(name string) (tools.Tool, error) {
	t, exists := r.tools[name]
	if !exists {
		return nil, fmt.Errorf("инструмент '%s' не найден", name)
	}
	return t, nil
}

// GetAll возвращает все зарегистрированные инструменты
func (r *ToolRegistry) GetAll() []tools.Tool {
	tools := make([]tools.Tool, 0, len(r.tools))
	for _, t := range r.tools {
		tools = append(tools, t)
	}
	return tools
}

// GetDefinitions возвращает определения всех инструментов для Ollama API
func (r *ToolRegistry) GetDefinitions() []api.Tool {
	definitions := make([]api.Tool, 0, len(r.tools))
	for _, t := range r.tools {
		definitions = append(definitions, t.GetDefinition())
	}
	return definitions
}

// Count возвращает количество зарегистрированных инструментов
func (r *ToolRegistry) Count() int {
	return len(r.tools)
}
