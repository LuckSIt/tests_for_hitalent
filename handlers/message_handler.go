package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"chat-api/database"
	"chat-api/models"

	"gorm.io/gorm"
)

type CreateMessageRequest struct {
	Text string `json:"text"`
}

type CreateMessageResponse struct {
	ID        uint      `json:"id"`
	ChatID    uint      `json:"chat_id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

func CreateMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/chats/")
	path = strings.TrimSuffix(path, "/messages/")
	parts := strings.Split(path, "/")
	if len(parts) < 1 {
		http.Error(w, "Invalid chat ID", http.StatusBadRequest)
		return
	}

	chatID, err := strconv.ParseUint(parts[0], 10, 32)
	if err != nil {
		http.Error(w, "Invalid chat ID", http.StatusBadRequest)
		return
	}

	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			http.Error(w, "Chat not found", http.StatusNotFound)
			return
		}
		log.Printf("Error fetching chat: %v", err)
		http.Error(w, "Failed to fetch chat", http.StatusInternalServerError)
		return
	}

	var req CreateMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	req.Text = strings.TrimSpace(req.Text)
	if req.Text == "" || len(req.Text) < 1 || len(req.Text) > 5000 {
		http.Error(w, "Text must be between 1 and 5000 characters", http.StatusBadRequest)
		return
	}

	message := models.Message{
		ChatID:    uint(chatID),
		Text:      req.Text,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := database.DB.Create(&message).Error; err != nil {
		log.Printf("Error creating message: %v", err)
		http.Error(w, "Failed to create message", http.StatusInternalServerError)
		return
	}

	response := CreateMessageResponse{
		ID:        message.ID,
		ChatID:    message.ChatID,
		Text:      message.Text,
		CreatedAt: message.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
