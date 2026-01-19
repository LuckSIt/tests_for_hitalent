package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"chat-api/database"
	"chat-api/handlers"
)

func main() {
	// Получаем параметры подключения к БД из переменных окружения
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "chatdb")

	// Инициализируем подключение к базе данных
	if err := database.InitDB(dbHost, dbPort, dbUser, dbPassword, dbName); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Настраиваем маршруты
	http.HandleFunc("/chats/", handleChatRoutes)
	http.HandleFunc("/chats", handleChatRoutes)

	port := getEnv("PORT", "8080")
	log.Printf("Server starting on port %s", port)
	log.Printf("API endpoints:")
	log.Printf("  POST   /chats/              - Create chat")
	log.Printf("  POST   /chats/{id}/messages/ - Create message")
	log.Printf("  GET    /chats/{id}          - Get chat with messages")
	log.Printf("  DELETE /chats/{id}          - Delete chat")
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// handleChatRoutes обрабатывает маршруты для чатов и сообщений
func handleChatRoutes(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	// POST /chats/ - создать чат
	if path == "/chats" || path == "/chats/" {
		if r.Method == http.MethodPost {
			handlers.CreateChat(w, r)
			return
		}
	}

	// POST /chats/{id}/messages/ - создать сообщение
	if strings.Contains(path, "/messages") && r.Method == http.MethodPost {
		handlers.CreateMessage(w, r)
		return
	}

	// GET /chats/{id} - получить чат
	if !strings.Contains(path, "/messages") && r.Method == http.MethodGet {
		handlers.GetChat(w, r)
		return
	}

	// DELETE /chats/{id} - удалить чат
	if !strings.Contains(path, "/messages") && r.Method == http.MethodDelete {
		handlers.DeleteChat(w, r)
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// getEnv получает переменную окружения или возвращает значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
