package controllers

import (
	"encoding/json"
	"net/http"
	"strings"

	"school-management-system/database"
	"school-management-system/models"
	"school-management-system/utils"
)

// Login authenticates user and returns JWT token
func Login(w http.ResponseWriter, r *http.Request) {
	var loginReq models.LoginRequest

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate input
	if strings.TrimSpace(loginReq.Username) == "" || strings.TrimSpace(loginReq.Password) == "" {
		utils.SendError(w, http.StatusBadRequest, "Username and password are required")
		return
	}

	// Find user by username
	var user models.User
	if err := database.DB.Where("username = ?", loginReq.Username).First(&user).Error; err != nil {
		utils.SendError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Check if user is active
	if !user.IsActive {
		utils.SendError(w, http.StatusUnauthorized, "Account is inactive. Please contact administrator.")
		return
	}

	// Verify password
	if !utils.CheckPasswordHash(loginReq.Password, user.PasswordHash) {
		utils.SendError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Generate JWT token
	token, expiresAt, err := utils.GenerateToken(&user)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to generate authentication token")
		return
	}

	// Prepare response
	response := models.LoginResponse{
		Token:     token,
		UserID:    user.UserID,
		Username:  user.Username,
		Role:      user.Role,
		ExpiresAt: expiresAt,
	}

	utils.SendSuccess(w, "Login successful", response)
}

// Register creates a new user account
func Register(w http.ResponseWriter, r *http.Request) {
	var registerReq models.RegisterRequest

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&registerReq); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate input
	if strings.TrimSpace(registerReq.Username) == "" {
		utils.SendError(w, http.StatusBadRequest, "Username is required")
		return
	}

	if len(registerReq.Password) < 6 {
		utils.SendError(w, http.StatusBadRequest, "Password must be at least 6 characters long")
		return
	}

	// Validate role
	if registerReq.Role != models.RoleAdmin && registerReq.Role != models.RoleStudent {
		utils.SendError(w, http.StatusBadRequest, "Invalid role. Must be 'Admin' or 'Student'")
		return
	}

	// Check if username already exists
	var existingUser models.User
	if err := database.DB.Where("username = ?", registerReq.Username).First(&existingUser).Error; err == nil {
		utils.SendError(w, http.StatusConflict, "Username already exists")
		return
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(registerReq.Password)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to process password")
		return
	}

	// Create new user
	user := models.User{
		Username:     registerReq.Username,
		PasswordHash: hashedPassword,
		Role:         registerReq.Role,
		StudentID:    registerReq.StudentID,
		IsActive:     true,
	}

	// Save to database
	if err := database.DB.Create(&user).Error; err != nil {
		utils.SendError(w, http.StatusBadRequest, "Failed to create user account")
		return
	}

	// Return success response (without password hash)
	utils.SendCreated(w, "User registered successfully", map[string]interface{}{
		"user_id":  user.UserID,
		"username": user.Username,
		"role":     user.Role,
	})
}
