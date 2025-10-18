// Login page logic
document.addEventListener('DOMContentLoaded', () => {
    // Redirect to dashboard if already logged in
    if (isAuthenticated()) {
        window.location.href = 'dashboard.html';
        return;
    }
    
    const loginForm = document.getElementById('loginForm');
    const errorMessage = document.getElementById('error-message');
    const loginBtn = document.getElementById('loginBtn');
    const loginBtnText = document.getElementById('loginBtnText');
    const loginBtnLoader = document.getElementById('loginBtnLoader');
    
    loginForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        
        const username = document.getElementById('username').value.trim();
        const password = document.getElementById('password').value;
        
        // Hide previous errors
        errorMessage.style.display = 'none';
        
        // Show loading state
        loginBtn.disabled = true;
        loginBtnText.style.display = 'none';
        loginBtnLoader.style.display = 'inline-block';
        
        try {
            const response = await AuthAPI.login(username, password);
            
            if (response.status === 200 && response.data) {
                // Save authentication data
                setAuth(response.data.token, {
                    user_id: response.data.user_id,
                    username: response.data.username,
                    role: response.data.role,
                    expires_at: response.data.expires_at,
                });
                
                // Redirect to dashboard
                window.location.href = 'dashboard.html';
            }
        } catch (error) {
            // Show error message
            errorMessage.textContent = error.message || 'Login failed. Please try again.';
            errorMessage.style.display = 'block';
            
            // Reset button state
            loginBtn.disabled = false;
            loginBtnText.style.display = 'inline';
            loginBtnLoader.style.display = 'none';
        }
    });
});
