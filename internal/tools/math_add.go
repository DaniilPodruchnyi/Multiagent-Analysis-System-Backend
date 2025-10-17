package tools

import (
	"fmt"
	"log"

	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/pkg/utils"

	"github.com/ollama/ollama/api"
)

type MathAddTool struct{}

func NewMathAddTool() *MathAddTool {
	return &MathAddTool{}
}

func (t *MathAddTool) Name() string {
	return "add"
}

func (t *MathAddTool) Description() string {
	return "Складывает два числа. Используй ТОЛЬКО когда пользователь явно просит сложить или посчитать сумму конкретных чисел."
}

func (t *MathAddTool) GetDefinition() api.Tool {
	return api.Tool{
		Type: "function",
		Function: api.ToolFunction{
			Name:        t.Name(),
			Description: t.Description(),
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
	}
}

func (t *MathAddTool) Execute(args map[string]interface{}) (string, error) {
	aVal, okA := args["a"]
	bVal, okB := args["b"]

	if !okA || !okB {
		return "", fmt.Errorf("missing arguments: a=%v, b=%v", aVal, bVal)
	}

	a, okA := utils.ToFloat64(aVal)
	b, okB := utils.ToFloat64(bVal)

	if !okA || !okB {
		return "", fmt.Errorf("cannot convert to numbers: a=%v, b=%v", aVal, bVal)
	}

	result := a + b
	log.Printf("Вычисление: %.2f + %.2f = %.2f", a, b, result)
	return fmt.Sprintf("%.2f", result), nil
}
