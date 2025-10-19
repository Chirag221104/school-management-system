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

	// GetAllStudents retrieves all students (Admin and Student can access)
	func GetAllStudents(w http.ResponseWriter, r *http.Request) {
		var students []models.Student

		// Fetch all students from database
		if err := database.DB.Order("student_id ASC").Find(&students).Error; err != nil {
			utils.SendError(w, http.StatusInternalServerError, "Failed to fetch students")
			return
		}

		utils.SendSuccess(w, "Students retrieved successfully", students)
	}

	// GetStudent retrieves a single student by ID
	func GetStudent(w http.ResponseWriter, r *http.Request) {
		// Get student ID from URL parameters
		vars := mux.Vars(r)
		studentID, err := strconv.ParseUint(vars["id"], 10, 32)
		if err != nil {
			utils.SendError(w, http.StatusBadRequest, "Invalid student ID")
			return
		}

		var student models.Student
		if err := database.DB.First(&student, studentID).Error; err != nil {
			utils.SendError(w, http.StatusNotFound, "Student not found")
			return
		}

		utils.SendSuccess(w, "Student retrieved successfully", student)
	}

	// CreateStudent creates a new student (Admin only)
	func CreateStudent(w http.ResponseWriter, r *http.Request) {
		var student models.Student

		// Parse request body
		if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
			utils.SendError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Validate required fields
		if student.FirstName == "" || student.LastName == "" {
			utils.SendError(w, http.StatusBadRequest, "First name and last name are required")
			return
		}

		if student.Email == "" {
			utils.SendError(w, http.StatusBadRequest, "Email is required")
			return
		}

		if student.EnrollmentDate == "" {
			http.Error(w, "Enrollment date is required", http.StatusBadRequest)
			return
		}


		// Check if email already exists
		var existingStudent models.Student
		if err := database.DB.Where("email = ?", student.Email).First(&existingStudent).Error; err == nil {
			utils.SendError(w, http.StatusConflict, "Email already exists")
			return
		}

		// Create student in database
		if err := database.DB.Create(&student).Error; err != nil {
			utils.SendError(w, http.StatusInternalServerError, "Failed to create student")
			return
		}

		utils.SendCreated(w, "Student created successfully", student)
	}

	// UpdateStudent updates an existing student (Admin only)
	func UpdateStudent(w http.ResponseWriter, r *http.Request) {
		// Get student ID from URL parameters
		vars := mux.Vars(r)
		studentID, err := strconv.ParseUint(vars["id"], 10, 32)
		if err != nil {
			utils.SendError(w, http.StatusBadRequest, "Invalid student ID")
			return
		}

		// Check if student exists
		var student models.Student
		if err := database.DB.First(&student, studentID).Error; err != nil {
			utils.SendError(w, http.StatusNotFound, "Student not found")
			return
		}

		// Parse update data
		var updateData models.Student
		if err := json.NewDecoder(r.Body).Decode(&updateData); err != nil {
			utils.SendError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Prevent updating the student_id
		updateData.StudentID = student.StudentID

		// If email is being updated, check for duplicates
		if updateData.Email != "" && updateData.Email != student.Email {
			var existingStudent models.Student
			if err := database.DB.Where("email = ? AND student_id != ?", updateData.Email, studentID).First(&existingStudent).Error; err == nil {
				utils.SendError(w, http.StatusConflict, "Email already exists")
				return
			}
		}

		// Update student using struct (will update non-zero fields)
		if err := database.DB.Model(&student).Updates(updateData).Error; err != nil {
			utils.SendError(w, http.StatusInternalServerError, "Failed to update student")
			return
		}

		// Fetch updated student
		database.DB.First(&student, studentID)

		utils.SendSuccess(w, "Student updated successfully", student)
	}

	// DeleteStudent deletes a student (Admin only)
	func DeleteStudent(w http.ResponseWriter, r *http.Request) {
		// Get student ID from URL parameters
		vars := mux.Vars(r)
		studentID, err := strconv.ParseUint(vars["id"], 10, 32)
		if err != nil {
			utils.SendError(w, http.StatusBadRequest, "Invalid student ID")
			return
		}

		// Check if student exists
		var student models.Student
		if err := database.DB.First(&student, studentID).Error; err != nil {
			utils.SendError(w, http.StatusNotFound, "Student not found")
			return
		}

		// Delete student
		if err := database.DB.Delete(&student).Error; err != nil {
			utils.SendError(w, http.StatusInternalServerError, "Failed to delete student")
			return
		}

		utils.SendSuccess(w, "Student deleted successfully", map[string]interface{}{
			"student_id": studentID,
			"message":    "Student record has been permanently deleted",
		})
	}
