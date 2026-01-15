package app

import (
	"apichat/Service/chats/internal/models"
	"errors"
	"log/slog"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ChatApp interface {
	CreateNewChat(title string) (*models.Chat, error)
	CreateNewMessage(chatId int, text string) (*models.Message, error)
	GetChatMessage(chatId int, limit int) (*models.Chat, error)
	DeleteChatAll(chatId int) error
}

type chatApp struct {
	lg *slog.Logger
	db gorm.DB
}

func NewChatApp(lg *slog.Logger, db gorm.DB) ChatApp {
	return &chatApp{
		lg: lg,
		db: db,
	}
}

func (a *chatApp) CreateNewChat(title string) (*models.Chat, error) {
	title = strings.TrimSpace(title)
	if len(title) > 200 {
		a.lg.Error("title too long")
		return nil, errors.New("title too long")
	}
	
	nwChat := &models.Chat{
		Title: title,
		CreatedAt: time.Now(),
	}

	if err := a.db.Create(nwChat).Error; err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			a.lg.Error("chat already exists", slog.String("title", title))
			return nil, errors.New("chat already exists")
		} else {
			a.lg.Error("error creating chat", slog.String("error", err.Error()))
			return nil, errors.New("error creating chat")
		}
	}

	return nwChat, nil
}

func (a *chatApp) CreateNewMessage(chatId int, text string) (*models.Message, error) {
	text = strings.TrimSpace(text)
	if len(text) > 5000 {
		a.lg.Error("message too long")
		return nil, errors.New("message too long")
	}

	newMsg := &models.Message{
		ChatId: chatId,
		Text: text,
		CreatedAt: time.Now(),
	}

	chat := &models.Chat{
		ID: chatId,
	}

	if err := a.db.First(chat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			a.lg.Error("chat not found", slog.Int("chatId", chatId))
			return nil, errors.New("chat not found")
		} else {
			a.lg.Error("error finding chat", slog.String("error", err.Error()))
			return nil, errors.New("error finding chat")
		}
	}

	if err := a.db.Create(newMsg).Error; err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			a.lg.Error("message already exists", slog.Int("chatId", chatId), slog.String("text", text))
			return nil, errors.New("message already exists")
		} else {
			a.lg.Error("error creating message", slog.String("error", err.Error()))
			return nil, errors.New("error creating message")
		}
	}

	return newMsg, nil
}

func (a *chatApp) GetChatMessage(chatId int, limit int) (*models.Chat, error) {

	chat := &models.Chat{
		ID: chatId,
	}

	if err := a.db.Preload("Messages", func (db *gorm.DB) *gorm.DB {
		return db.Order("messages.created_at DESC").Limit(limit)
	}).Find(chat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			a.lg.Error("chat not found", slog.Int("chatId", chatId))
			return nil, errors.New("chat not found")
		} else {
			a.lg.Error("error finding chat", slog.String("error",  err.Error()))
			return nil, errors.New("error finding chat")
		}
	}

	return chat, nil
}

func (a *chatApp) DeleteChatAll(chatId int) error {
	chat := &models.Chat{
		ID: chatId,
	}

	
	if err := a.db.Select("Messages").Delete(chat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			a.lg.Error("chat not found", slog.Int("chatId", chatId))
			return errors.New("chat not found")
		} else {
			a.lg.Error("error deleting chat", slog.String("error", err.Error()))
			return errors.New("error deleting chat")
		}
	}
	
	return nil
}
