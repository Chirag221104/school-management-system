    // API Configuration
    const API_BASE_URL = 'http://localhost:8080/api';

    // API Helper Functions
    async function apiRequest(endpoint, options = {}) {
        const { token } = getAuth();

        const defaultHeaders = { 'Content-Type': 'application/json' };
        if (token) defaultHeaders['Authorization'] = `Bearer ${token}`;

        const config = { ...options, headers: { ...defaultHeaders, ...options.headers } };

        try {
            const response = await fetch(`${API_BASE_URL}${endpoint}`, config);
            const data = await response.json();

            if (!response.ok) {
                if (response.status === 401 && data.error?.toLowerCase().includes('token')) {
                    clearAuth();
                    alert('Session expired. Please login again.');
                    window.location.href = 'index.html';
                    return;
                }
                throw new Error(data.error || data.message || 'Request failed');
            }

            return data;
        } catch (error) {
            console.error('API Error:', error);
            throw error;
        }
    }


    // Authentication API
    const AuthAPI = {
        login: async (username, password) => {
            const data = await apiRequest('/login', {
                method: 'POST',
                body: JSON.stringify({ username, password }),
            });

            // Save token to localStorage
            if (data.token) {
                localStorage.setItem('token', data.token);
            }

            return data;
        },

        register: async (userData) => {
            return apiRequest('/register', {
                method: 'POST',
                body: JSON.stringify(userData),
            });
        },
    };


    // Students API
    const StudentsAPI = {
        getAll: async () => {
            return apiRequest('/students', { method: 'GET' });
        },
        
        getById: async (id) => {
            return apiRequest(`/students/${id}`, { method: 'GET' });
        },
        
        create: async (studentData) => {
            return apiRequest('/students', {
                method: 'POST',
                body: JSON.stringify(studentData),
            });
        },
        
        update: async (id, studentData) => {
            return apiRequest(`/students/${id}`, {
                method: 'PUT',
                body: JSON.stringify(studentData),
            });
        },
        
        delete: async (id) => {
            return apiRequest(`/students/${id}`, { method: 'DELETE' });
        },
    };

    // Users API
    const UsersAPI = {
        getAll: async () => {
            return apiRequest('/users', { method: 'GET' });
        },
        
        create: async (userData) => {
            return apiRequest('/users', {
                method: 'POST',
                body: JSON.stringify(userData),
            });
        },
        
        delete: async (id) => {
            return apiRequest(`/users/${id}`, { method: 'DELETE' });
        },
    };

    