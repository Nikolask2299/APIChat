package server

import (
	"apichat/Service/chats/internal/app"
	"apichat/Service/chats/internal/models"
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockChatApp struct {
	mock.Mock
}

func (m *MockChatApp) CreateNewChat(title string) (*models.Chat, error) {
	args := m.Called(title)
	return args.Get(0).(*models.Chat), args.Error(1)
}

func (m *MockChatApp) CreateNewMessage(chatId int, text string) (*models.Message, error) {
	args := m.Called(chatId, text)
	return args.Get(0).(*models.Message), args.Error(1)
}

func (m *MockChatApp) GetChatMessage(chatId int, limit int) (*models.Chat, error) {
	args := m.Called(chatId, limit)
	return args.Get(0).(*models.Chat), args.Error(1)
}

func (m *MockChatApp) DeleteChatAll(chatId int) error {
	args := m.Called(chatId)
	return args.Error(0)
}

func newTestServer(mockApp app.ChatApp) *chatServer {
	logger := slog.Default()
	return &chatServer{
		lg: *logger,
		app: mockApp,
	}
}

func TestCreateChat_Success(t *testing.T) {
	mockApp := new(MockChatApp)
	server := newTestServer(mockApp)

	expectedChat := &models.Chat{
		ID:        1,
		Title:     "Test Chat",
		CreatedAt: time.Now(),
	}

	mockApp.On("CreateNewChat", "Test Chat").Return(expectedChat, nil)

	req := httptest.NewRequest(http.MethodPost, "/chats/", bytes.NewBufferString("title=Test+Chat"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	server.CreateChat(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp models.Chat
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, expectedChat.ID, resp.ID)
	assert.Equal(t, expectedChat.Title, resp.Title)
}