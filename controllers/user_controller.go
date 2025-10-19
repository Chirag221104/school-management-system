package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"school-management-system/database"
	"school-management-system/models"
	"school-management-system/utils"
)

// GetAllUsers retrieves all users (Admin only)
func GetAllUsers(w http.ResponseWriter, r *http.Request) {
	var users []models.User

	if err := database.DB.Preload("Student").Order("user_id ASC").Find(&users).Error; err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to fetch users")
		return
	}

	// Hide password hashes
	for i := range users {
		users[i].PasswordHash = ""
	}

	utils.SendSuccess(w, "Users retrieved successfully", users)
}

// CreateUser creates a new user account (Admin only)
func CreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username  string `json:"username"`
		Password  string `json:"password"`
		Role      string `json:"role"`
		StudentID *uint  `json:"student_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate
	if req.Username == "" || req.Password == "" {
		utils.SendError(w, http.StatusBadRequest, "Username and password are required")
		return
	}

	if len(req.Password) < 6 {
		utils.SendError(w, http.StatusBadRequest, "Password must be at least 6 characters")
		return
	}

	if req.Role != string(models.RoleAdmin) && req.Role != string(models.RoleStudent) {
		utils.SendError(w, http.StatusBadRequest, "Invalid role. Must be 'Admin' or 'Student'")
		return
	}


	// Check username exists
	var existing models.User
	if err := database.DB.Where("username = ?", req.Username).First(&existing).Error; err == nil {
		utils.SendError(w, http.StatusConflict, "Username already exists")
		return
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	// Create user
	user := models.User{
		Username:     req.Username,
		PasswordHash: hashedPassword,
		Role:         models.Role(req.Role),
		StudentID:    req.StudentID,
		IsActive:     true,
	}

	if err := database.DB.Create(&user).Error; err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	user.PasswordHash = "" // Don't return password hash

	utils.SendCreated(w, "User created successfully", user)
}

// DeleteUser deletes a user (Admin only)
func DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		utils.SendError(w, http.StatusNotFound, "User not found")
		return
	}

	if err := database.DB.Delete(&user).Error; err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to delete user")
		return
	}

	utils.SendSuccess(w, "User deleted successfully", map[string]interface{}{
		"user_id": userID,
	})
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req struct {
		Username  string `json:"username,omitempty"`
		Password  string `json:"password,omitempty"`
		Role      string `json:"role,omitempty"`
		StudentID *uint  `json:"student_id,omitempty"`
		IsActive  *bool  `json:"is_active,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		utils.SendError(w, http.StatusNotFound, "User not found")
		return
	}

	// Update fields if provided
	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Password != "" {
		hashedPassword, err := utils.HashPassword(req.Password)
		if err != nil {
			utils.SendError(w, http.StatusInternalServerError, "Failed to hash password")
			return
		}
		user.PasswordHash = hashedPassword
	}
	if req.Role != "" {
		user.Role = models.Role(req.Role)
	}
	if req.StudentID != nil {
		user.StudentID = req.StudentID
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := database.DB.Save(&user).Error; err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to update user")
		return
	}

	user.PasswordHash = "" // don't return password hash
	utils.SendSuccess(w, "User updated successfully", user)
}