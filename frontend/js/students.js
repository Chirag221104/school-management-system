// students.js - Public students list page logic

const API_BASE_URL = 'http://localhost:8080/api';

document.addEventListener('DOMContentLoaded', () => {
    loadStudents();
});

async function loadStudents() {
    const loadingSpinner = document.getElementById('loading-spinner');
    const errorContainer = document.getElementById('error-container');
    const emptyState = document.getElementById('empty-state');
    const tableContainer = document.getElementById('students-table-container');
    
    try {
        // Show loading
        loadingSpinner.style.display = 'block';
        errorContainer.style.display = 'none';
        emptyState.style.display = 'none';
        tableContainer.style.display = 'none';
        
        // Fetch students without auth (public endpoint)
        const response = await fetch(`${API_BASE_URL}/students`, {
            method: 'GET',
            headers: {
                'Content-Type': 'application/json',
            },
        });
        
        const data = await response.json();
        
        if (!response.ok) {
            throw new Error(data.error || data.message || 'Failed to fetch students');
        }
        
        // Hide loading
        loadingSpinner.style.display = 'none';
        
        if (data.status === 200 && data.data && data.data.length > 0) {
            // Students found - render table
            renderStudents(data.data);
            tableContainer.style.display = 'block';
        } else {
            // No students found
            emptyState.style.display = 'flex';
        }
        
    } catch (error) {
        console.error('Error loading students:', error);
        
        // Show error
        loadingSpinner.style.display = 'none';
        errorContainer.style.display = 'block';
        document.getElementById('error-text').innerHTML = 
            `<strong>Failed to load students:</strong> ${error.message}<br><a href="index.html">Go back to home</a>`;
    }
}

function renderStudents(students) {
    const tbody = document.getElementById('students-tbody');
    tbody.innerHTML = '';
    
    students.forEach(student => {
        const row = document.createElement('tr');
        
        // Format enrollment date
        const enrollmentDate = new Date(student.enrollment_date).toLocaleDateString('en-IN', {
            year: 'numeric',
            month: 'short',
            day: 'numeric'
        });
        
        row.innerHTML = `
            <td>${student.student_id}</td>
            <td>${student.first_name}</td>
            <td>${student.last_name}</td>
            <td>${student.email}</td>
            <td>${student.grade || '-'}</td>
            <td>${student.phone || '-'}</td>
            <td>${enrollmentDate}</td>
            <td>${student.address || '-'}</td>
        `;
        
        tbody.appendChild(row);
    });
}
