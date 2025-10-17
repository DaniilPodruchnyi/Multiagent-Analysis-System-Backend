package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/ollama/ollama/api"
)

const model = "llama3.2:latest"

type MessageRequest struct {
	Content string `json:"content"`
}

type MessageResponse struct {
	Response string `json:"response"`
	UsedTool string `json:"used_tool,omitempty"`
}

// Универсальная функция конвертации в float64
func toFloat64(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case int:
		return float64(val), true
	case int32:
		return float64(val), true
	case int64:
		return float64(val), true
	case uint:
		return float64(val), true
	case uint32:
		return float64(val), true
	case uint64:
		return float64(val), true
	case string:
		var f float64
		if _, err := fmt.Sscanf(val, "%f", &f); err == nil {
			return f, true
		}
	}
	return 0, false
}

// Определение доступных инструментов
func getToolDefinitions() []api.Tool {
	return []api.Tool{
		{
			Type: "function",
			Function: api.ToolFunction{
				Name:        "add",
				Description: "Складывает два числа. Используй ТОЛЬКО когда пользователь явно просит сложить или посчитать сумму конкретных чисел.",
				Parameters: api.ToolFunctionParameters{
					Type:     "object",
					Required: []string{"a", "b"},
					Properties: map[string]api.ToolProperty{
						"a": {
							Type:        api.PropertyType{"number"},
							Description: "Первое число",
						},
						"b": {
							Type:        api.PropertyType{"number"},
							Description: "Второе число",
						},
					},
				},
			},
		},
		{
			Type: "function",
			Function: api.ToolFunction{
				Name:        "multiply",
				Description: "Умножает два числа. Используй ТОЛЬКО когда пользователь явно просит умножить конкретные числа.",
				Parameters: api.ToolFunctionParameters{
					Type:     "object",
					Required: []string{"a", "b"},
					Properties: map[string]api.ToolProperty{
						"a": {
							Type:        api.PropertyType{"number"},
							Description: "Первое число",
						},
						"b": {
							Type:        api.PropertyType{"number"},
							Description: "Второе число",
						},
					},
				},
			},
		},
		{
			Type: "function",
			Function: api.ToolFunction{
				Name:        "chat",
				Description: "Дружелюбный помощник для общения. Используй для всех вопросов, приветствий, обсуждений и запросов, которые НЕ являются математическими вычислениями.",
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
		},
	}
}

// Функция сложения
func add(args map[string]interface{}) (string, error) {
	aVal, okA := args["a"]
	bVal, okB := args["b"]

	if !okA || !okB {
		return "", fmt.Errorf("missing arguments: a=%v, b=%v", aVal, bVal)
	}

	a, okA := toFloat64(aVal)
	b, okB := toFloat64(bVal)

	if !okA || !okB {
		return "", fmt.Errorf("cannot convert to numbers: a=%v, b=%v", aVal, bVal)
	}

	result := a + b
	log.Printf("   🧮 Вычисление: %.2f + %.2f = %.2f", a, b, result)
	return fmt.Sprintf("%.2f", result), nil
}

// Функция умножения
func multiply(args map[string]interface{}) (string, error) {
	aVal, okA := args["a"]
	bVal, okB := args["b"]

	if !okA || !okB {
		return "", fmt.Errorf("missing arguments: a=%v, b=%v", aVal, bVal)
	}

	a, okA := toFloat64(aVal)
	b, okB := toFloat64(bVal)

	if !okA || !okB {
		return "", fmt.Errorf("cannot convert to numbers: a=%v, b=%v", aVal, bVal)
	}

	result := a * b
	log.Printf("   🧮 Вычисление: %.2f * %.2f = %.2f", a, b, result)
	return fmt.Sprintf("%.2f", result), nil
}

// Функция обычного общения
func chat(args map[string]interface{}) (string, error) {
	// Пытаемся получить response из аргументов
	response, ok := args["response"].(string)
	if ok && response != "" {
		log.Printf("   💬 Ответ из инструмента: %s", response)
		return response, nil
	}

	// Если response нет, пытаемся получить message
	message, ok := args["message"].(string)
	if ok && message != "" {
		log.Printf("   💬 Получено сообщение: %s", message)
		return message, nil
	}

	// Возвращаем специальный маркер, чтобы модель сгенерировала ответ
	log.Println("   💬 Нет готового ответа, модель сгенерирует сама")
	return "GENERATE_RESPONSE", nil
}

// Оркестратор
func orchestrate(ctx context.Context, client *api.Client, userMessage string) (*MessageResponse, error) {
	messages := []api.Message{
		{
			Role:    "user",
			Content: userMessage,
		},
	}

	req := &api.ChatRequest{
		Model:    model,
		Messages: messages,
		Tools:    getToolDefinitions(),
	}

	var finalResponse strings.Builder
	var usedTool string
	var assistantMessage api.Message

	log.Println("📤 Отправка запроса к модели с определениями инструментов...")

	// Первый запрос к модели с определениями инструментов
	err := client.Chat(ctx, req, func(resp api.ChatResponse) error {
		assistantMessage = resp.Message

		// Если модель решила использовать инструмент
		if len(resp.Message.ToolCalls) > 0 {
			toolCall := resp.Message.ToolCalls[0]
			usedTool = toolCall.Function.Name

			log.Printf("🔧 Модель решила использовать инструмент: %s", usedTool)
			log.Printf("   Аргументы: %v", toolCall.Function.Arguments)

			var result string
			var err error

			switch toolCall.Function.Name {
			case "add":
				result, err = add(toolCall.Function.Arguments)
			case "multiply":
				result, err = multiply(toolCall.Function.Arguments)
			case "chat":
				result, err = chat(toolCall.Function.Arguments)
				// Если chat инструмент вернул готовый ответ, используем его
				if err == nil && result != "GENERATE_RESPONSE" {
					log.Printf("✅ Готовый ответ от chat инструмента: %s", result)
					finalResponse.WriteString(result)
					return nil // Завершаем без второго запроса
				}
			default:
				return fmt.Errorf("неизвестный инструмент: %s", toolCall.Function.Name)
			}

			if err != nil {
				return fmt.Errorf("ошибка выполнения функции %s: %w", toolCall.Function.Name, err)
			}

			if toolCall.Function.Name != "chat" {
				log.Printf("✅ Результат выполнения функции: %s", result)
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
		log.Println("💬 Модель ответила напрямую без использования инструментов")
		finalResponse.WriteString(resp.Message.Content)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("ошибка при первом запросе к модели: %w", err)
	}

	// Если уже есть финальный ответ (от chat инструмента), возвращаем его
	if finalResponse.Len() > 0 {
		return &MessageResponse{
			Response: finalResponse.String(),
			UsedTool: usedTool,
		}, nil
	}

	// Если был вызван инструмент, делаем второй запрос для финального ответа
	if usedTool != "" {
		log.Println("📤 Отправка результата функции обратно в модель для финального ответа...")

		req.Messages = messages
		req.Tools = nil // убираем инструменты для финального ответа
		finalResponse.Reset()

		err = client.Chat(ctx, req, func(resp api.ChatResponse) error {
			finalResponse.WriteString(resp.Message.Content)
			return nil
		})

		if err != nil {
			return nil, fmt.Errorf("ошибка при получении финального ответа: %w", err)
		}

		log.Println("✅ Получен финальный ответ от модели")
	}

	return &MessageResponse{
		Response: finalResponse.String(),
		UsedTool: usedTool,
	}, nil
}

// HTTP обработчик
func handleMessage(client *api.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req MessageRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf("Invalid JSON: %v", err), http.StatusBadRequest)
			return
		}

		if req.Content == "" {
			http.Error(w, "Content field is required", http.StatusBadRequest)
			return
		}

		log.Printf("\n========================================")
		log.Printf("📨 Новый запрос")
		log.Printf("   Сообщение: %s", req.Content)
		log.Printf("========================================")

		ctx := context.Background()
		response, err := orchestrate(ctx, client, req.Content)
		if err != nil {
			log.Printf("❌ Ошибка оркестрации: %v", err)
			http.Error(w, fmt.Sprintf("Orchestration error: %v", err), http.StatusInternalServerError)
			return
		}

		toolInfo := "нет"
		if response.UsedTool != "" {
			toolInfo = response.UsedTool
		}
		log.Printf("✅ Ответ готов (использован инструмент: %s)", toolInfo)
		log.Printf("   Ответ: %s", response.Response)
		log.Printf("========================================\n")

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}

func main() {
	client, err := api.ClientFromEnvironment()
	if err != nil {
		log.Fatalf("❌ Не удалось создать клиент Ollama: %v", err)
	}

	http.HandleFunc("/message", handleMessage(client))

	log.Println("╔════════════════════════════════════════════╗")
	log.Println("║  🚀 Сервер запущен на порту :8080         ║")
	log.Printf("║  📦 Используемая модель: %-17s║\n", model)
	log.Println("║  🛠️  Доступные инструменты:                ║")
	log.Println("║     • add      - сложение чисел           ║")
	log.Println("║     • multiply - умножение чисел          ║")
	log.Println("║     • chat     - общение                  ║")
	log.Println("╚════════════════════════════════════════════╝")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
