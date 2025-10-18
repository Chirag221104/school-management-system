// Dashboard page logic
let currentStudents = [];
let studentToDelete = null;

document.addEventListener('DOMContentLoaded', () => {
    // Check authentication
    if (!checkAuth()) return;
    
    // Display user info
    displayUserInfo();
    
    // Load students
    loadStudents();
    
    // Setup event listeners
    setupEventListeners();
});

function displayUserInfo() {
    const username = getUsername();
    const role = getUserRole();
    
    document.getElementById('username-display').textContent = username;
    document.getElementById('role-badge').textContent = role;
    
    // Show add button only for admins
    if (isAdmin()) {
        document.getElementById('add-student-btn').style.display = 'inline-flex';
        document.getElementById('actions-header').style.display = 'table-cell';
    }
}

async function loadStudents() {
    const loadingSpinner = document.getElementById('loading-spinner');
    const errorContainer = document.getElementById('error-container');
    const studentsTable = document.getElementById('students-table');
    
    try {
        // Show loading
        loadingSpinner.style.display = 'block';
        errorContainer.style.display = 'none';
        studentsTable.style.display = 'none';
        
        const response = await StudentsAPI.getAll();
        
        if (response.status === 200 && response.data) {
            currentStudents = response.data;
            renderStudents(response.data);
            
            // Show table
            loadingSpinner.style.display = 'none';
            studentsTable.style.display = 'table';
        }
    } catch (error) {
        // Show error
        loadingSpinner.style.display = 'none';
        errorContainer.style.display = 'block';
        document.getElementById('error-text').textContent = 
            'Failed to load students: ' + error.message;
    }
}

function renderStudents(students) {
    const tbody = document.getElementById('students-tbody');
    tbody.innerHTML = '';
    
    if (students.length === 0) {
        tbody.innerHTML = '<tr><td colspan="8" style="text-align: center; padding: 40px;">No students found</td></tr>';
        return;
    }
    
    students.forEach(student => {
        const row = document.createElement('tr');
        
        const enrollmentDate = new Date(student.enrollment_date).toLocaleDateString('en-IN');
        
        row.innerHTML = `
            <td>${student.student_id}</td>
            <td>${student.first_name}</td>
            <td>${student.last_name}</td>
            <td>${student.email}</td>
            <td>${student.grade || '-'}</td>
            <td>${student.phone || '-'}</td>
            <td>${enrollmentDate}</td>
            ${isAdmin() ? `
                <td>
                    <div class="action-buttons">
                        <button class="btn-icon btn-edit" onclick="editStudent(${student.student_id})">✏️ Edit</button>
                        <button class="btn-icon btn-delete" onclick="deleteStudent(${student.student_id})">🗑️ Delete</button>
                    </div>
                </td>
            ` : ''}
        `;
        
        tbody.appendChild(row);
    });
}

function setupEventListeners() {
    // Add student button
    const addBtn = document.getElementById('add-student-btn');
    if (addBtn) {
        addBtn.addEventListener('click', () => openModal());
    }
    
    // Student form submission
    document.getElementById('student-form').addEventListener('submit', handleFormSubmit);
    
    // Close modal on outside click
    window.addEventListener('click', (e) => {
        const modal = document.getElementById('student-modal');
        if (e.target === modal) {
            closeModal();
        }
        
        const deleteModal = document.getElementById('delete-modal');
        if (e.target === deleteModal) {
            closeDeleteModal();
        }
    });
}

function openModal(student = null) {
    const modal = document.getElementById('student-modal');
    const modalTitle = document.getElementById('modal-title');
    const form = document.getElementById('student-form');
    const modalError = document.getElementById('modal-error');
    
    // Reset form
    form.reset();
    modalError.style.display = 'none';
    
    if (student) {
        // Edit mode
        modalTitle.textContent = 'Edit Student';
        document.getElementById('student-id').value = student.student_id;
        document.getElementById('first_name').value = student.first_name;
        document.getElementById('last_name').value = student.last_name;
        document.getElementById('email').value = student.email;
        document.getElementById('grade').value = student.grade || '';
        document.getElementById('phone').value = student.phone || '';
        
        // Format date for input
        const date = new Date(student.enrollment_date);
        const dateStr = date.toISOString().split('T')[0];
        document.getElementById('enrollment_date').value = dateStr;
        
        document.getElementById('address').value = student.address || '';
        document.getElementById('submit-text').textContent = 'Update Student';
    } else {
        // Add mode
        modalTitle.textContent = 'Add New Student';
        document.getElementById('student-id').value = '';
        document.getElementById('submit-text').textContent = 'Save Student';
        
        // Set today's date as default
        const today = new Date().toISOString().split('T')[0];
        document.getElementById('enrollment_date').value = today;
    }
    
    modal.style.display = 'block';
}

function closeModal() {
    document.getElementById('student-modal').style.display = 'none';
}

async function handleFormSubmit(e) {
    e.preventDefault();
    
    const studentId = document.getElementById('student-id').value;
    const submitBtn = document.getElementById('submit-btn');
    const submitText = document.getElementById('submit-text');
    const submitLoader = document.getElementById('submit-loader');
    const modalError = document.getElementById('modal-error');
    
    // Get form data
    const studentData = {
        first_name: document.getElementById('first_name').value.trim(),
        last_name: document.getElementById('last_name').value.trim(),
        email: document.getElementById('email').value.trim(),
        grade: document.getElementById('grade').value.trim(),
        phone: document.getElementById('phone').value.trim(),
        enrollment_date: document.getElementById('enrollment_date').value,
        address: document.getElementById('address').value.trim(),
    };
    
    // Show loading
    submitBtn.disabled = true;
    submitText.style.display = 'none';
    submitLoader.style.display = 'inline-block';
    modalError.style.display = 'none';
    
    try {
        if (studentId) {
            // Update existing student
            await StudentsAPI.update(studentId, studentData);
        } else {
            // Create new student
            await StudentsAPI.create(studentData);
        }
        
        // Success - reload students and close modal
        await loadStudents();
        closeModal();
    } catch (error) {
        // Show error
        modalError.textContent = error.message || 'Operation failed. Please try again.';
        modalError.style.display = 'block';
    } finally {
        // Reset button
        submitBtn.disabled = false;
        submitText.style.display = 'inline';
        submitLoader.style.display = 'none';
    }
}

function editStudent(studentId) {
    const student = currentStudents.find(s => s.student_id === studentId);
    if (student) {
        openModal(student);
    }
}

function deleteStudent(studentId) {
    const student = currentStudents.find(s => s.student_id === studentId);
    if (student) {
        studentToDelete = studentId;
        document.getElementById('delete-student-name').textContent = 
            `${student.first_name} ${student.last_name} (${student.email})`;
        document.getElementById('delete-modal').style.display = 'block';
    }
}

function closeDeleteModal() {
    document.getElementById('delete-modal').style.display = 'none';
    studentToDelete = null;
}

async function confirmDelete() {
    if (!studentToDelete) return;
    
    try {
        await StudentsAPI.delete(studentToDelete);
        await loadStudents();
        closeDeleteModal();
    } catch (error) {
        alert('Failed to delete student: ' + error.message);
    }
}
