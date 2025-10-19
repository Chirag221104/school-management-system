// Dashboard page logic
let currentStudents = [];
let currentUsers = [];
let studentToDelete = null;

document.addEventListener('DOMContentLoaded', () => {
    if (!checkAuth()) return;
    
    displayUserInfo();
    loadStudents();
    setupEventListeners();
    
    // Show tabs for admin
    if (isAdmin()) {
        document.getElementById('tab-navigation').style.display = 'flex';
        setupUserManagement();
    }
});

function displayUserInfo() {
    const username = getUsername();
    const role = getUserRole();
    
    document.getElementById('username-display').textContent = username;
    document.getElementById('role-badge').textContent = role;
    
    if (isAdmin()) {
        document.getElementById('add-student-btn').style.display = 'inline-flex';
        document.getElementById('student-actions-header').style.display = 'table-cell';
    }
}

async function loadStudents() {
    const loading = document.getElementById('students-loading');
    const error = document.getElementById('students-error');
    const table = document.getElementById('students-table');
    
    try {
        loading.style.display = 'block';
        error.style.display = 'none';
        table.style.display = 'none';
        
        const response = await StudentsAPI.getAll();
        
        if (response.status === 200 && response.data) {
            currentStudents = response.data;
            renderStudents(response.data);
            loading.style.display = 'none';
            table.style.display = 'table';
        }
    } catch (err) {
        loading.style.display = 'none';
        error.style.display = 'block';
        error.textContent = 'Failed to load students: ' + err.message;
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
    const addBtn = document.getElementById('add-student-btn');
    if (addBtn) {
        addBtn.addEventListener('click', () => openModal());
    }
    
    document.getElementById('student-form').addEventListener('submit', handleFormSubmit);
    
    window.addEventListener('click', (e) => {
        if (e.target.id === 'student-modal') closeModal();
        if (e.target.id === 'delete-modal') closeDeleteModal();
        if (e.target.id === 'user-modal') closeUserModal();
    });
}

function openModal(student = null) {
    const modal = document.getElementById('student-modal');
    const form = document.getElementById('student-form');
    
    form.reset();
    document.getElementById('modal-error').style.display = 'none';
    
    if (student) {
        document.getElementById('modal-title').textContent = 'Edit Student';
        document.getElementById('student-id').value = student.student_id;
        document.getElementById('first_name').value = student.first_name;
        document.getElementById('last_name').value = student.last_name;
        document.getElementById('email').value = student.email;
        document.getElementById('grade').value = student.grade || '';
        document.getElementById('phone').value = student.phone || '';
        document.getElementById('enrollment_date').value = student.enrollment_date.split('T')[0];
        document.getElementById('address').value = student.address || '';
        document.getElementById('submit-text').textContent = 'Update Student';
    } else {
        document.getElementById('modal-title').textContent = 'Add New Student';
        document.getElementById('enrollment_date').value = new Date().toISOString().split('T')[0];
        document.getElementById('submit-text').textContent = 'Save Student';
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
    
    const studentData = {
        first_name: document.getElementById('first_name').value.trim(),
        last_name: document.getElementById('last_name').value.trim(),
        email: document.getElementById('email').value.trim(),
        grade: document.getElementById('grade').value.trim(),
        phone: document.getElementById('phone').value.trim(),
        enrollment_date: document.getElementById('enrollment_date').value,
        address: document.getElementById('address').value.trim(),
    };
    
    studentData.enrollment_date = studentData.enrollment_date.split('T')[0];

    submitBtn.disabled = true;
    submitText.style.display = 'none';
    submitLoader.style.display = 'inline-block';
    modalError.style.display = 'none';
    
    try {
        if (studentId) {
            await StudentsAPI.update(studentId, studentData);
        } else {
            await StudentsAPI.create(studentData);
        }
        await loadStudents();
        closeModal();
    } catch (error) {
        modalError.textContent = error.message;
        modalError.style.display = 'block';
    } finally {
        submitBtn.disabled = false;
        submitText.style.display = 'inline';
        submitLoader.style.display = 'none';
    }
}

function editStudent(studentId) {
    const student = currentStudents.find(s => s.student_id === studentId);
    if (student) openModal(student);
}

function deleteStudent(studentId) {
    const student = currentStudents.find(s => s.student_id === studentId);
    if (student) {
        studentToDelete = studentId;
        document.getElementById('delete-student-name').textContent = `${student.first_name} ${student.last_name}`;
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
        alert('Failed to delete: ' + error.message);
    }
}

// === USER MANAGEMENT (Admin Only) ===

function setupUserManagement() {
    document.getElementById('add-user-btn').addEventListener('click', openUserModal);
    document.getElementById('user-form').addEventListener('submit', handleUserFormSubmit);
    document.getElementById('user_role').addEventListener('change', (e) => {
        document.getElementById('student-link-group').style.display = 
            e.target.value === 'Student' ? 'block' : 'none';
    });
}

function switchTab(tabName) {
    document.querySelectorAll('.tab-content').forEach(tab => tab.classList.remove('active'));
    document.querySelectorAll('.tab-btn').forEach(btn => btn.classList.remove('active'));
    document.getElementById(`${tabName}-tab`).classList.add('active');
    event.target.classList.add('active');
    
    if (tabName === 'users') loadUsers();
}

async function loadUsers() {
    const loading = document.getElementById('users-loading');
    const error = document.getElementById('users-error');
    const table = document.getElementById('users-table');
    
    try {
        loading.style.display = 'block';
        error.style.display = 'none';
        table.style.display = 'none';
        
        const response = await UsersAPI.getAll();
        
        if (response.status === 200 && response.data) {
            currentUsers = response.data;
            renderUsers(response.data);
            loading.style.display = 'none';
            table.style.display = 'table';
        }
    } catch (err) {
        loading.style.display = 'none';
        error.style.display = 'block';
        error.textContent = 'Failed to load users: ' + err.message;
    }
}

function renderUsers(users) {
    const tbody = document.getElementById('users-tbody');
    tbody.innerHTML = '';
    
    users.forEach(user => {
        const row = document.createElement('tr');
        const studentName = user.Student ? `${user.Student.first_name} ${user.Student.last_name}` : '-';
        const status = user.is_active ? '<span style="color: green;">● Active</span>' : '<span style="color: red;">● Inactive</span>';
        
        row.innerHTML = `
            <td>${user.user_id}</td>
            <td>${user.username}</td>
            <td><span class="role-badge-small">${user.role}</span></td>
            <td>${studentName}</td>
            <td>${status}</td>
            <td><button class="btn-icon btn-delete" onclick="deleteUser(${user.user_id})">🗑️ Delete</button></td>
        `;
        tbody.appendChild(row);
    });
}

function openUserModal() {
    document.getElementById('user-modal').style.display = 'block';
    document.getElementById('user-form').reset();
    document.getElementById('user-modal-error').style.display = 'none';
    
    const studentSelect = document.getElementById('user_student_id');
    studentSelect.innerHTML = '<option value="">-- No Student Link --</option>';
    currentStudents.forEach(s => {
        studentSelect.innerHTML += `<option value="${s.student_id}">${s.first_name} ${s.last_name}</option>`;
    });
}

function closeUserModal() {
    document.getElementById('user-modal').style.display = 'none';
}

async function handleUserFormSubmit(e) {
    e.preventDefault();
    
    const userData = {
        username: document.getElementById('user_username').value.trim(),
        password: document.getElementById('user_password').value,
        role: document.getElementById('user_role').value,
        student_id: document.getElementById('user_student_id').value ? parseInt(document.getElementById('user_student_id').value) : null,
    };
    
    const btn = document.getElementById('user-submit-btn');
    btn.disabled = true;
    
    try {
        await UsersAPI.create(userData);
        closeUserModal();
        loadUsers();
    } catch (err) {
        document.getElementById('user-modal-error').textContent = err.message;
        document.getElementById('user-modal-error').style.display = 'block';
    } finally {
        btn.disabled = false;
    }
}

async function deleteUser(userId) {
    if (!confirm('Delete this user?')) return;
    try {
        await UsersAPI.delete(userId);
        loadUsers();
    } catch (err) {
        alert('Failed to delete: ' + err.message);
    }
}
