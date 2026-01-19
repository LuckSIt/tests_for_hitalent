package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"chat-api/database"
	"chat-api/models"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	dsn := "host=localhost port=5432 user=postgres password=postgres dbname=chatdb_test sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("Skipping test: cannot connect to test database: %v", err)
	}

	db.Migrator().DropTable(&models.Message{}, &models.Chat{})
	db.AutoMigrate(&models.Chat{}, &models.Message{})

	return db
}

func TestCreateChat(t *testing.T) {
	db := setupTestDB(t)
	database.DB = db
	defer db.Migrator().DropTable(&models.Message{}, &models.Chat{})

	tests := []struct {
		name           string
		requestBody    map[string]string
		expectedStatus int
		validateFunc   func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "Valid chat creation",
			requestBody: map[string]string{
				"title": "Test Chat",
			},
			expectedStatus: http.StatusCreated,
			validateFunc: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response CreateChatResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, "Test Chat", response.Title)
				assert.NotZero(t, response.ID)
			},
		},
		{
			name: "Empty title",
			requestBody: map[string]string{
				"title": "",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Title too long",
			requestBody: map[string]string{
				"title": string(make([]byte, 201)),
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/chats/", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			CreateChat(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.validateFunc != nil {
				tt.validateFunc(t, w)
			}
		})
	}
}

func TestGetChat(t *testing.T) {
	db := setupTestDB(t)
	database.DB = db
	defer db.Migrator().DropTable(&models.Message{}, &models.Chat{})

	chat := models.Chat{
		Title: "Test Chat",
	}
	db.Create(&chat)

	for i := 1; i <= 5; i++ {
		message := models.Message{
			ChatID: chat.ID,
			Text:   fmt.Sprintf("Message %d", i),
		}
		db.Create(&message)
	}

	req := httptest.NewRequest(http.MethodGet, "/chats/1", nil)
	w := httptest.NewRecorder()

	GetChat(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.Chat
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, chat.ID, response.ID)
	assert.Equal(t, 5, len(response.Messages))
}

func TestDeleteChat(t *testing.T) {
	db := setupTestDB(t)
	database.DB = db
	defer db.Migrator().DropTable(&models.Message{}, &models.Chat{})

	chat := models.Chat{
		Title: "Test Chat",
	}
	db.Create(&chat)

	message := models.Message{
		ChatID: chat.ID,
		Text:   "Test Message",
	}
	db.Create(&message)

	req := httptest.NewRequest(http.MethodDelete, "/chats/1", nil)
	w := httptest.NewRecorder()

	DeleteChat(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)

	var deletedChat models.Chat
	err := db.First(&deletedChat, chat.ID).Error
	assert.Error(t, err)

	var deletedMessage models.Message
	err = db.First(&deletedMessage, message.ID).Error
	assert.Error(t, err)
}
