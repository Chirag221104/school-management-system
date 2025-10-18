// Authentication utility functions

// Get stored authentication data
function getAuth() {
    const token = localStorage.getItem('token');
    const userStr = localStorage.getItem('user');
    const user = userStr ? JSON.parse(userStr) : null;
    
    return { token, user };
}

// Set authentication data
function setAuth(token, user) {
    localStorage.setItem('token', token);
    localStorage.setItem('user', JSON.stringify(user));
}

// Clear authentication data
function clearAuth() {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
}

// Check if user is authenticated
function isAuthenticated() {
    const { token, user } = getAuth();
    return !!(token && user);
}

// Check if user is admin
function isAdmin() {
    const { user } = getAuth();
    return user && user.role === 'Admin';
}

// Get user role
function getUserRole() {
    const { user } = getAuth();
    return user ? user.role : null;
}

// Get username
function getUsername() {
    const { user } = getAuth();
    return user ? user.username : null;
}

// Logout function
function logout() {
    clearAuth();
    window.location.href = 'index.html';
}

// Check authentication on protected pages
function checkAuth() {
    if (!isAuthenticated()) {
        window.location.href = 'index.html';
        return false;
    }
    return true;
}
