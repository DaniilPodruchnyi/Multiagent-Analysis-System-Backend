package services

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/internal/client"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/internal/models"

	"github.com/ollama/ollama/api"
)

const defaultModel = "llama3.2:latest"

type Orchestrator struct {
	client       *client.OllamaClient
	toolRegistry *ToolRegistry
	model        string
}

func NewOrchestrator(client *client.OllamaClient, toolRegistry *ToolRegistry) *Orchestrator {
	return &Orchestrator{
		client:       client,
		toolRegistry: toolRegistry,
		model:        defaultModel,
	}
}

// SetModel устанавливает модель для использования
func (o *Orchestrator) SetModel(model string) {
	o.model = model
}

// Process обрабатывает сообщение пользователя
func (o *Orchestrator) Process(ctx context.Context, userMessage string) (*models.MessageResponse, error) {
	messages := []api.Message{
		{
			Role:    "user",
			Content: userMessage,
		},
	}

	req := &api.ChatRequest{
		Model:    o.model,
		Messages: messages,
		Tools:    o.toolRegistry.GetDefinitions(),
	}

	var finalResponse strings.Builder
	var usedTool string
	var assistantMessage api.Message

	log.Println("Отправка запроса к модели с определениями инструментов...")

	// Первый запрос к модели с определениями инструментов
	err := o.client.Chat(ctx, req, func(resp api.ChatResponse) error {
		assistantMessage = resp.Message

		// Если модель решила использовать инструмент
		if len(resp.Message.ToolCalls) > 0 {
			toolCall := resp.Message.ToolCalls[0]
			usedTool = toolCall.Function.Name

			log.Printf("Модель решила использовать инструмент: %s", usedTool)
			log.Printf("Аргументы: %v", toolCall.Function.Arguments)

			// Получаем инструмент из реестра
			tool, err := o.toolRegistry.Get(toolCall.Function.Name)
			if err != nil {
				return fmt.Errorf("инструмент не найден: %w", err)
			}

			// Выполняем инструмент
			result, err := tool.Execute(toolCall.Function.Arguments)
			if err != nil {
				return fmt.Errorf("ошибка выполнения инструмента %s: %w", toolCall.Function.Name, err)
			}

			// Специальная обработка для chat инструмента
			if toolCall.Function.Name == "chat" && result != "GENERATE_RESPONSE" {
				log.Printf("Готовый ответ от chat инструмента")
				finalResponse.WriteString(result)
				return nil
			}

			if toolCall.Function.Name != "chat" {
				log.Printf("Результат выполнения функции: %s", result)
			}

			// Добавляем ассистента с tool call и результат инструмента
			messages = append(messages, assistantMessage)
			messages = append(messages, api.Message{
				Role:    "tool",
				Content: result,
			})

			return nil
		}

		// Если модель ответила напрямую без использования инструментов
		log.Println("Модель ответила напрямую без использования инструментов")
		finalResponse.WriteString(resp.Message.Content)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("ошибка при первом запросе к модели: %w", err)
	}

	// Если уже есть финальный ответ (от chat инструмента), возвращаем его
	if finalResponse.Len() > 0 {
		return &models.MessageResponse{
			Response: finalResponse.String(),
			UsedTool: usedTool,
		}, nil
	}

	// Если был вызван инструмент, делаем второй запрос для финального ответа
	if usedTool != "" {
		log.Println("Отправка результата функции обратно в модель для финального ответа...")

		req.Messages = messages
		req.Tools = nil
		finalResponse.Reset()

		err = o.client.Chat(ctx, req, func(resp api.ChatResponse) error {
			finalResponse.WriteString(resp.Message.Content)
			return nil
		})

		if err != nil {
			return nil, fmt.Errorf("ошибка при получении финального ответа: %w", err)
		}

		log.Println("Получен финальный ответ от модели")
	}

	return &models.MessageResponse{
		Response: finalResponse.String(),
		UsedTool: usedTool,
	}, nil
}
