package handlers

import (
	"encoding/json"
	"log" 
	"net/http"

	"github.com/2026-SE520-Typescript/coursework-anechytailenko/internal/middleware"
	"github.com/2026-SE520-Typescript/coursework-anechytailenko/internal/service"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(us *service.UserService) *UserHandler {
	return &UserHandler{userService: us}
}

func (h *UserHandler) HandleSidebarContext(w http.ResponseWriter, r *http.Request) {
	
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		log.Println("[UserHandler] Error: User ID not found in context")
		http.Error(w, "User ID not found in context", http.StatusUnauthorized)
		return
	}

	ctx, err := h.userService.GetSidebarContext(userID)
	if err != nil {
		
		log.Printf("[UserHandler] Error getting sidebar context for user %d: %v", userID, err)

		
		
		http.Error(w, "Failed to get user context: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ctx)
}

func (h *UserHandler) HandleGetAllUsers(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int)

	users, err := h.userService.GetAllUsers(userID)
	if err != nil {
		http.Error(w, "Failed to retrieve users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
