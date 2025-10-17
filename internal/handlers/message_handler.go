package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/internal/models"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/internal/services"
)

type MessageHandler struct {
	orchestrator *services.Orchestrator
}

func NewMessageHandler(orchestrator *services.Orchestrator) *MessageHandler {
	return &MessageHandler{
		orchestrator: orchestrator,
	}
}

func (h *MessageHandler) HandleMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.MessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid JSON: %v", err), http.StatusBadRequest)
		return
	}

	if req.Content == "" {
		http.Error(w, "Content field is required", http.StatusBadRequest)
		return
	}

	log.Printf("\n========================================")
	log.Printf("Новый запрос")
	log.Printf("Сообщение: %s", req.Content)
	log.Printf("========================================")

	ctx := context.Background()
	response, err := h.orchestrator.Process(ctx, req.Content)
	if err != nil {
		log.Printf("Ошибка оркестрации: %v", err)
		http.Error(w, fmt.Sprintf("Orchestration error: %v", err), http.StatusInternalServerError)
		return
	}

	toolInfo := "нет"
	if response.UsedTool != "" {
		toolInfo = response.UsedTool
	}
	log.Printf("Ответ готов (использован инструмент: %s)", toolInfo)
	log.Printf("Ответ: %s", response.Response)
	log.Printf("========================================\n")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
