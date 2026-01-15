package server

import (
	"apichat/Service/chats/internal/app"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
)

// Server represents the server interface
// @Description Server interface for interacting with the serv
type ChatServer interface {
	CreateChat(w http.ResponseWriter, r *http.Request)
	CreateMessage(w http.ResponseWriter, r *http.Request)
	ChatGetOrDelete(w http.ResponseWriter, r *http.Request)
}

type chatServer struct {
	app app.ChatApp
	lg slog.Logger
}

func NewChatServer(app app.ChatApp, lg slog.Logger) ChatServer {
	return &chatServer{
		app: app,
		lg:  lg,
	}
}

// CreateChat godoc
// @Summary      Create chat
// @Description  create chat from database
// @Tags         create
// @Accept       json
// @Produce      json
// @Param        title formData string true "Title"
// @Success      201 {object} models.Chat
// @Failure      400  "Bad request error"
// @Failure      404 "Not found error"
// @Failure      405 "Method not allowed"
// @Failure      500  "Internal server error"
// @Router       /chats/ [post]
func (s *chatServer) CreateChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.lg.Error("method not allowed", slog.String("method", r.Method), slog.String("url", r.URL.String()))
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	} 	

	if r.Body == nil {
		s.lg.Error("body is empty", slog.String("method", r.Method), slog.String("url", r.URL.String()))
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	
	if err := r.ParseForm(); err != nil {
		s.lg.Error("error parsing form", slog.String("error", err.Error()))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if r.FormValue("title") == ""  {
		s.lg.Error("title is empty", slog.String("method", r.Method), slog.String("url", r.URL.String()))
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	
	chat, err := s.app.CreateNewChat(r.FormValue("title"))
	if err != nil {
		if err.Error() == "title is too long" {
			s.lg.Error("title is too long", slog.String("error", err.Error()), slog.String("method", r.Method), slog.String("url", r.URL.String()))
			w.WriteHeader(http.StatusBadRequest)
		} else {
			s.lg.Error("error creating chat", slog.String("error", err.Error()), slog.String("method", r.Method), slog.String("url", r.URL.String()))
			w.WriteHeader(http.StatusInternalServerError)
		}	
		return
	}

	
	if err = json.NewEncoder(w).Encode(chat); err != nil {
		s.lg.Error("error encoding chat", slog.String("error", err.Error()))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	
	w.WriteHeader(http.StatusCreated)
}

// CreateMessage godoc
// @Summary      Create message
// @Description  create message from database
// @Tags         create
// @Accept       json
// @Produce      json
// @Param        text formData string true "Text"
// @Param        id path int true "Chat ID"
// @Success      201 {object} models.Message
// @Failure      400  "Bad request error"
// @Failure      404 "Not found error"
// @Failure      405 "Method not allowed"
// @Failure      500  "Internal server error"
// @Router       /chats/{id}/messages/ [post]
func (s *chatServer) CreateMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.lg.Error("method not allowed", slog.String("method", r.Method), slog.String("url", r.URL.String()))
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	if r.Body == nil {
		s.lg.Error("body is empty", slog.String("method", r.Method), slog.String("url", r.URL.String()))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		s.lg.Error("error parsing form", slog.String("error", err.Error()))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		s.lg.Error("error parsing id", slog.String("error", err.Error()))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if r.FormValue("text") == "" {
		s.lg.Error("text is empty", slog.String("method", r.Method), slog.String("url", r.URL.String()))
		w.WriteHeader(http.StatusBadRequest)
		return
	} 

	mess, err := s.app.CreateNewMessage(int(id), r.FormValue("text"))
	if err != nil {
		if err.Error() == "chat not found" {
			s.lg.Error("chat not found", slog.String("error", err.Error()))
			w.WriteHeader(http.StatusNotFound)
		} else if err.Error() == "message too long"{
			s.lg.Error("message too long", slog.String("error", err.Error()), slog.String("method", r.Method), slog.String("url", r.URL.String()))
			w.WriteHeader(http.StatusBadRequest)
		} else {
			s.lg.Error("error creating message", slog.String("error", err.Error()))
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	if err := json.NewEncoder(w).Encode(mess); err != nil {
		s.lg.Error("error encoding message", slog.String("error", err.Error()))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// CreateSubscr godoc
// @Summary      Create chat
// @Description  create chat from database
// @Tags         create
// @Accept       json
// @Produce      json
// @Param        id path int true "Chat ID"
// @Param        limit formData int false "Limit"
// @Success      200 {object} models.Chat 
// @Success      201 "no content"
// @Failure      400  "Bad request error"
// @Failure      404 "Not found error"
// @Failure      405 "Method not allowed"
// @Failure      500  "Internal server error"
// @Router       /chats/{id} [post]
// @Router       /chats/{id} [delete]
func (s *chatServer) ChatGetOrDelete(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
		if err != nil {
			s.lg.Error("error parsing id", slog.String("error", err.Error()))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		limit := 20
		if err := r.ParseForm(); err != nil {
			s.lg.Error("error parsing form", slog.String("error", err.Error()))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if r.FormValue("limit") != "" {
			lm, err := strconv.ParseUint(r.FormValue("limit"), 10, 64)
			if err != nil {
				if err.Error() == "strconv.ParseUint: parsing " + r.FormValue("limit") + ": invalid syntax" {
					s.lg.Error("error parsing limit", slog.String("error", err.Error()))
					w.WriteHeader(http.StatusBadRequest)
				} else {
					s.lg.Error("error parsing limit", slog.String("error", err.Error()))
					w.WriteHeader(http.StatusInternalServerError)
				}
				return
			}

			if lm > 0 {
				limit = int(lm)
			} 
		}

		chat, err := s.app.GetChatMessage(int(id), limit)
		if err != nil {
			if err.Error() == "chat not found" {
				s.lg.Error("chat not found", slog.String("error", err.Error()))
				w.WriteHeader(http.StatusNotFound)
			} else {
				s.lg.Error("error getting chat", slog.String("error", err.Error()))
				w.WriteHeader(http.StatusInternalServerError)
			}
			return
		}

		if err = json.NewEncoder(w).Encode(chat); err != nil {
			s.lg.Error("error encoding chat", slog.String("error", err.Error()))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	
		w.WriteHeader(http.StatusOK)
		return
	case http.MethodDelete:	
		id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
		if err != nil {
			s.lg.Error("error parsing id", slog.String("error", err.Error()))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if err = s.app.DeleteChatAll(int(id)); err != nil {
			if err.Error() == "chat not found" {
				s.lg.Error("chat not found", slog.String("error", err.Error()))
				w.WriteHeader(http.StatusNotFound)
			} else {
				s.lg.Error("error deleting chat", slog.String("error", err.Error()))
				w.WriteHeader(http.StatusInternalServerError)
			}
			return
		}

		w.WriteHeader(http.StatusNoContent)
		return
	}

	s.lg.Error("method not allowed", slog.String("method", r.Method), slog.String("url", r.URL.String()))
	w.WriteHeader(http.StatusMethodNotAllowed)
}

