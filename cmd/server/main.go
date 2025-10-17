package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/internal/client"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/internal/handlers"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/internal/server"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/internal/services"
	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/internal/tools"
)

func main() {
	log.Println("Запуск LLM Orchestrator...")

	// Инициализация Ollama клиента
	ollamaClient, err := client.NewOllamaClient()
	if err != nil {
		log.Fatalf("Не удалось создать Ollama клиент: %v", err)
	}

	// Создание реестра инструментов
	toolRegistry := services.NewToolRegistry()

	// Регистрация инструментов
	toolRegistry.Register(tools.NewMathAddTool())
	toolRegistry.Register(tools.NewMathMultiplyTool())
	toolRegistry.Register(tools.NewChatTool())
	toolRegistry.Register(tools.NewProjectAnalyzerTool(""))
	toolRegistry.Register(tools.NewDockerfileAnalyzerTool(""))
	toolRegistry.Register(tools.NewJenkinsAnalyzerTool(""))

	log.Printf("Зарегистрировано инструментов: %d", toolRegistry.Count())

	// Создание сервиса оркестрации
	orchestrator := services.NewOrchestrator(ollamaClient, toolRegistry)

	// Создание HTTP handler
	messageHandler := handlers.NewMessageHandler(orchestrator)

	// Создание и запуск сервера
	srv := server.NewServer(":8080", messageHandler)

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan
		log.Println("\nПолучен сигнал остановки, завершение работы...")
		srv.Shutdown()
		os.Exit(0)
	}()

	log.Println("Сервер запущен на порту :8080")
	if err := srv.Start(); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}
