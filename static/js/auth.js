// 认证相关的 JavaScript 功能

// 全局变量
let currentCaptcha = null;

// DOM 元素
const loginForm = document.getElementById('login-form');
const registerForm = document.getElementById('register-form');
const captchaImage = document.getElementById('captcha-image');
const captchaRefresh = document.querySelector('.captcha-refresh');
const errorMessage = document.getElementById('error-message');

// 初始化认证页面
function initAuth() {
    if (loginForm) {
        initLoginForm();
    }
    if (registerForm) {
        initRegisterForm();
    }
    if (captchaImage) {
        loadCaptcha();
    }
    if (captchaRefresh) {
        captchaRefresh.addEventListener('click', (e) => {
            e.preventDefault();
            refreshCaptcha();
        });
    }
    if (captchaImage) {
        captchaImage.addEventListener('click', refreshCaptcha);
    }
}

// 初始化登录表单
function initLoginForm() {
    // 表单提交
    loginForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        await handleLogin();
    });

    // 键盘快捷键
    document.addEventListener('keydown', (e) => {
        // Enter 提交
        if (e.key === 'Enter' && e.target.closest('#login-form')) {
            e.preventDefault();
            handleLogin();
        }
    });
}

// 初始化注册表单
function initRegisterForm() {
    // 表单提交
    registerForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        await handleRegister();
    });

    // 密码确认验证
    const password = document.getElementById('password');
    const confirmPassword = document.getElementById('confirm-password');

    if (confirmPassword) {
        confirmPassword.addEventListener('input', () => {
            if (password.value !== confirmPassword.value) {
                confirmPassword.classList.add('error');
                showError('密码不一致');
            } else {
                confirmPassword.classList.remove('error');
                hideError();
            }
        });
    }

    // 键盘快捷键
    document.addEventListener('keydown', (e) => {
        // Enter 提交
        if (e.key === 'Enter' && e.target.closest('#register-form')) {
            e.preventDefault();
            handleRegister();
        }
    });
}

// 加载验证码
async function loadCaptcha() {
    try {
        const response = await fetch('/api/auth/captcha');
        const data = await response.json();

        if (data.error) {
            showError(data.error);
            return;
        }

        currentCaptcha = data.id;
        captchaImage.innerHTML = `<img src="${data.image}" alt="验证码">`;
    } catch (error) {
        showError('加载验证码失败');
        console.error('Captcha error:', error);
    }
}

// 刷新验证码
function refreshCaptcha() {
    captchaImage.style.opacity = '0.5';
    loadCaptcha().then(() => {
        captchaImage.style.opacity = '1';
    });
}

// 显示错误消息
function showError(message) {
    if (errorMessage) {
        errorMessage.textContent = message;
        errorMessage.classList.add('show');
    }
}

// 隐藏错误消息
function hideError() {
    if (errorMessage) {
        errorMessage.classList.remove('show');
    }
}

// 显示通知
function showNotification(message, type = 'success') {
    // 创建通知元素
    const notification = document.createElement('div');
    notification.className = `notification ${type}`;
    notification.textContent = message;

    // 添加到页面
    document.body.appendChild(notification);

    // 3秒后自动移除
    setTimeout(() => {
        notification.remove();
    }, 3000);
}

// 处理登录
async function handleLogin() {
    const formData = new FormData(loginForm);
    const username = formData.get('username');
    const password = formData.get('password');
    const captcha = formData.get('captcha');

    // 表单验证
    if (!username || !password || !captcha) {
        showError('请填写所有字段');
        return;
    }

    if (!currentCaptcha) {
        showError('请先获取验证码');
        return;
    }

    // 显示加载状态
    loginForm.querySelector('button[type="submit"]').disabled = true;

    try {
        const response = await fetch('/api/auth/login', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                username: username,
                password: password,
                captcha: captcha,
                captcha_id: currentCaptcha
            })
        });

        const data = await response.json();

        if (data.success) {
            showNotification(data.message);
            // 登录成功，跳转到主页
            setTimeout(() => {
                window.location.href = '/';
            }, 1000);
        } else {
            showError(data.message);
            // 登录失败，刷新验证码
            refreshCaptcha();
        }
    } catch (error) {
        showError('网络错误，请稍后重试');
        console.error('Login error:', error);
    } finally {
        loginForm.querySelector('button[type="submit"]').disabled = false;
    }
}

// 处理注册
async function handleRegister() {
    const formData = new FormData(registerForm);
    const username = formData.get('username');
    const password = formData.get('password');
    const confirmPassword = formData.get('confirm-password');
    const email = formData.get('email') || '';
    const captcha = formData.get('captcha');

    // 表单验证
    if (!username || !password || !captcha) {
        showError('请填写必填字段');
        return;
    }

    if (password !== confirmPassword) {
        showError('密码不一致');
        return;
    }

    if (password.length < 8) {
        showError('密码至少需要 8 个字符');
        return;
    }

    if (!currentCaptcha) {
        showError('请先获取验证码');
        return;
    }

    // 显示加载状态
    registerForm.querySelector('button[type="submit"]').disabled = true;

    try {
        const response = await fetch('/api/auth/register', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                username: username,
                password: password,
                email: email,
                captcha: captcha,
                captcha_id: currentCaptcha
            })
        });

        const data = await response.json();

        if (data.success) {
            showNotification(data.message);
            // 注册成功，跳转到登录页
            setTimeout(() => {
                window.location.href = '/login';
            }, 1000);
        } else {
            showError(data.message);
            // 注册失败，刷新验证码
            refreshCaptcha();
        }
    } catch (error) {
        showError('网络错误，请稍后重试');
        console.error('Register error:', error);
    } finally {
        registerForm.querySelector('button[type="submit"]').disabled = false;
    }
}

// 退出登录
async function handleLogout() {
    try {
        const response = await fetch('/api/auth/logout', {
            method: 'POST',
            credentials: 'include' // 包含 Cookie
        });

        const data = await response.json();

        if (data.success) {
            showNotification(data.message);
            // 退出成功，跳转到登录页
            setTimeout(() => {
                window.location.href = '/login';
            }, 1000);
        }
    } catch (error) {
        console.error('Logout error:', error);
        // 即使失败也跳转
        window.location.href = '/login';
    }
}

// 检查登录状态
async function checkAuthStatus() {
    try {
        const response = await fetch('/api/auth/status', {
            credentials: 'include' // 包含 Cookie
        });

        const data = await response.json();

        if (data.logged_in) {
            // 已登录，可以访问页面
            console.log('已登录:', data.username);
        } else {
            // 未登录，重定向到登录页
            console.log('未登录，重定向到登录页');
            window.location.href = '/login';
        }
    } catch (error) {
        console.error('Check auth status error:', error);
        // 如果出错，也重定向到登录页
        window.location.href = '/login';
    }
}

// 页面加载完成后初始化
document.addEventListener('DOMContentLoaded', () => {
    initAuth();
});