package models

// MessageRequest - запрос от клиента
type MessageRequest struct {
	Content string `json:"content"`
}

// MessageResponse - ответ клиенту
type MessageResponse struct {
	Response string `json:"response"`
	UsedTool string `json:"used_tool,omitempty"`
}

// ToolExecutionResult - результат выполнения инструмента
type ToolExecutionResult struct {
	Result string
	Error  error
}
