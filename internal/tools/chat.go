package tools

import (
	"log"

	"github.com/ollama/ollama/api"
)

type ChatTool struct{}

func NewChatTool() *ChatTool {
	return &ChatTool{}
}

func (t *ChatTool) Name() string {
	return "chat"
}

func (t *ChatTool) Description() string {
	return "Дружелюбный помощник для общения. Используй для всех вопросов, приветствий, обсуждений и запросов, которые НЕ являются математическими вычислениями."
}

func (t *ChatTool) GetDefinition() api.Tool {
	return api.Tool{
		Type: "function",
		Function: api.ToolFunction{
			Name:        t.Name(),
			Description: t.Description(),
			Parameters: api.ToolFunctionParameters{
				Type:     "object",
				Required: []string{"response"},
				Properties: map[string]api.ToolProperty{
					"response": {
						Type:        api.PropertyType{"string"},
						Description: "Ответ на сообщение пользователя",
					},
				},
			},
		},
	}
}

func (t *ChatTool) Execute(args map[string]interface{}) (string, error) {
	// Пытаемся получить response из аргументов
	response, ok := args["response"].(string)
	if ok && response != "" {
		log.Printf("Ответ из инструмента: %s", response)
		return response, nil
	}

	// Если response нет, пытаемся получить message
	message, ok := args["message"].(string)
	if ok && message != "" {
		log.Printf("Получено сообщение: %s", message)
		return message, nil
	}

	// Возвращаем специальный маркер
	log.Println("Нет готового ответа, модель сгенерирует сама")
	return "GENERATE_RESPONSE", nil
}
