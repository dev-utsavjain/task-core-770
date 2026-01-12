package handlers

import (
	"net/http"
	"strings"
	"time"

	"project/models"
	"project/db"
	"project/utils"
	"project/views"
)

func ToggleTaskComplete(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	path := strings.TrimPrefix(r.URL.Path, "/api/tasks/")
	id := strings.Trim(strings.TrimSuffix(path, "/complete"), "/")
	
	if id == "" || id == "tasks" {
		utils.SendError(w, "Task ID is required", http.StatusBadRequest)
		return
	}

	// Get user ID from context (placeholder for auth middleware)
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		utils.SendError(w, "User ID not found", http.StatusUnauthorized)
		return
	}

	// Find existing task
	var task models.Task
	if err := db.DB.Where("id = ? AND user_id = ?", id, userID).First(&task).Error; err != nil {
		if err.Error() == "record not found" {
			utils.SendError(w, "Task not found", http.StatusNotFound)
			return
		}
		utils.SendError(w, "Failed to fetch task", http.StatusInternalServerError)
		return
	}

	// Toggle completion status
	task.Completed = !task.Completed

	// Save updates
	if err := db.DB.Save(&task).Error; err != nil {
		utils.SendError(w, "Failed to update task", http.StatusInternalServerError)
		return
	}

	// Prepare response
	response := views.ToggleTaskCompleteResponse{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Completed:   task.Completed,
		UserID:      task.UserID,
		CreatedAt:   task.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   task.UpdatedAt.Format(time.RFC3339),
	}

	utils.SendSuccess(w, response)
}
