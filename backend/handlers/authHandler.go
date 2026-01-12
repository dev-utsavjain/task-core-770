package handlers

import (
	"encoding/json"
	"net/http"

	"project/models"
	"project/db"
	"project/utils"
	"project/views"
)

func Login(w http.ResponseWriter, r *http.Request) {
	var req views.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if !utils.ValidateRequired(req.Email) {
		utils.SendError(w, "Email is required", http.StatusBadRequest)
		return
	}

	if !utils.ValidateEmail(req.Email) {
		utils.SendError(w, "Invalid email format", http.StatusBadRequest)
		return
	}

	if !utils.ValidateRequired(req.Password) {
		utils.SendError(w, "Password is required", http.StatusBadRequest)
		return
	}

	// Find user by email
	var user models.User
	if err := db.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		utils.SendError(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Verify password (Note: In production, compare hashed passwords)
	if user.Password != req.Password {
		utils.SendError(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Generate JWT token (placeholder - implement proper JWT generation)
	token := "placeholder-jwt-token" // In production, use a JWT library

	// Prepare response
	response := views.LoginResponse{
		Token: token,
		User: struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Email string `json:"email"`
		}{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		},
	}

	utils.SendSuccess(w, response)
}
