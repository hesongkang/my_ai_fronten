// 全局变量
let currentPath = '';
let selectedFile = null;
let isLoggedIn = false;
let username = '';

// DOM 元素
const currentPathInput = document.getElementById('current-path');
const fileListContainer = document.getElementById('file-list-container');
const backBtn = document.getElementById('back-btn');
const refreshBtn = document.getElementById('refresh-btn');
const filePreview = document.getElementById('file-preview');
const closePreviewBtn = document.getElementById('close-preview');
const previewTitle = document.getElementById('preview-title');
const previewContent = document.getElementById('preview-content');
const quickNavList = document.getElementById('quick-nav-list');

// 检查登录状态
async function checkAuthStatus() {
    try {
        const response = await fetch('/api/auth/status', {
            credentials: 'include' // 包含 Cookie
        });

        const data = await response.json();

        if (data.logged_in) {
            isLoggedIn = true;
            username = data.username;
            // 显示用户信息
            const usernameDisplay = document.getElementById('username-display');
            if (usernameDisplay) {
                usernameDisplay.textContent = `用户: ${username}`;
            }
        } else {
            // 未登录，重定向到登录页
            window.location.href = '/login';
        }
    } catch (error) {
        console.error('Check auth status error:', error);
        // 如果出错，也重定向到登录页
        window.location.href = '/login';
    }
}

// 处理退出登录
async function handleLogout() {
    try {
        const response = await fetch('/api/auth/logout', {
            method: 'POST',
            credentials: 'include'
        });

        const data = await response.json();

        if (data.success) {
            // 退出成功，跳转到登录页
            window.location.href = '/login';
        }
    } catch (error) {
        console.error('Logout error:', error);
        // 即使失败也跳转
        window.location.href = '/login';
    }
}

// 初始化
document.addEventListener('DOMContentLoaded', async () => {
    // 首先检查登录状态
    await checkAuthStatus();

    // 然后加载文件
    loadFiles('.');

    // 为现有的"当前目录"链接绑定事件
    const currentDirLink = quickNavList.querySelector('a[data-path="."]');
    if (currentDirLink) {
        currentDirLink.addEventListener('click', (e) => {
            e.preventDefault();
            loadFiles('.');
        });
    }

    // 绑定退出按钮事件
    const logoutBtn = document.getElementById('logout-btn');
    if (logoutBtn) {
        logoutBtn.addEventListener('click', () => {
            if (confirm('确定要退出登录吗？')) {
                handleLogout();
            }
        });
    }

    updateQuickNav();
});

// 加载文件列表
async function loadFiles(path) {
    console.log('loadFiles called with path:', path);
    currentPath = path;
    currentPathInput.value = path;

    showLoading();

    try {
        const response = await fetch(`/api/files?path=${encodeURIComponent(path)}`, {
            credentials: 'include'
        });

        console.log('Response status:', response.status);
        console.log('Response ok:', response.ok);

        const data = await response.json();
        console.log('API Response:', data);

        if (data.error) {
            showError(data.error);
            return;
        }

        // 验证响应数据结构
        if (!data.path || !Array.isArray(data.files)) {
            console.error('Invalid response format:', data);
            showError('无效的服务器响应格式');
            return;
        }

        renderFileList(data);
        updateQuickNav();
    } catch (error) {
        console.error('API Error:', error);
        showError('加载文件失败: ' + error.message);
    }
}

// 渲染文件列表
function renderFileList(data) {
    const fileList = document.createElement('ul');
    fileList.className = 'file-list';

    // 添加返回上级目录
    if (data.parent) {
        const backItem = createFileItem({
            name: '..',
            path: data.parent,
            isDir: true
        }, true);
        fileList.appendChild(backItem);
    }

    // 检查并确保 data.files 存在
    if (!data.files || !Array.isArray(data.files)) {
        console.error('Invalid data.files:', data.files);
        showError('无效的文件列表数据: files 数组不存在');
        return;
    }

    // 按目录和文件分组
    const dirs = [];
    const files = [];
    const invalidFiles = [];

    data.files.forEach((file, index) => {
        console.log(`Processing file ${index}:`, file);

        if (file && file.name && file.path) {
            if (file.isDir) {
                dirs.push(file);
            } else {
                files.push(file);
            }
        } else {
            invalidFiles.push({ index, file });
            console.warn(`Invalid file at index ${index}:`, file);
        }
    });

    if (invalidFiles.length > 0) {
        console.warn(`Found ${invalidFiles.length} invalid files:`, invalidFiles);
    }

    // 先显示目录，再显示文件
    [...dirs, ...files].forEach(file => {
        const item = createFileItem(file, false);
        fileList.appendChild(item);
    });

    fileListContainer.innerHTML = '';
    fileListContainer.appendChild(fileList);
}

// 创建文件项
function createFileItem(file, isBackItem) {
    if (!file) {
        console.error('createFileItem: file is undefined');
        return document.createElement('li'); // 返回空元素
    }

    // 对于返回上级目录的特殊处理
    if (isBackItem) {
        const li = document.createElement('li');
        li.className = 'file-item';
        li.dataset.path = file.path;
        // ... 其余代码
        return li;
    }

    // 检查必需的属性
    if (!file.name || !file.path) {
        console.error('Invalid file object:', file);
        const li = document.createElement('li');
        li.className = 'file-item error';
        li.textContent = '无效的文件项';
        return li;
    }

    const li = document.createElement('li');
    li.className = 'file-item';
    li.dataset.path = file.path;

    const icon = document.createElement('span');
    icon.className = 'file-icon';

    if (isBackItem) {
        icon.textContent = '📁';
    } else if (file.isDir) {
        icon.textContent = '📁';
    } else {
        const ext = file.name.split('.').pop().toLowerCase();
        icon.textContent = getFileIcon(ext);
    }

    const name = document.createElement('span');
    name.className = 'file-name';
    name.textContent = file.name;

    if (file.isDir) {
        name.classList.add('dir-indicator');
    }

    li.appendChild(icon);
    li.appendChild(name);

    // 如果不是目录，添加文件大小
    if (!file.isDir && file.size !== undefined) {
        const size = document.createElement('span');
        size.className = 'file-size';
        size.textContent = formatFileSize(file.size);
        li.appendChild(size);
    }

    // 点击事件
    li.addEventListener('click', () => {
        if (file.isDir || isBackItem) {
            loadFiles(file.path);
        } else {
            previewFile(file.path);
        }
    });

    return li;
}

// 获取文件图标
function getFileIcon(ext) {
    const icons = {
        'txt': '📄',
        'md': '📝',
        'go': '🐹',
        'js': '📜',
        'html': '🌐',
        'css': '🎨',
        'json': '⚡',
        'xml': '📋',
        'yaml': '🔧',
        'yml': '🔧',
        'pdf': '📕',
        'zip': '📦',
        'tar': '📦',
        'gz': '📦',
        'jpg': '🖼️',
        'jpeg': '🖼️',
        'png': '🖼️',
        'gif': '🖼️',
        'svg': '🎨',
        'mp3': '🎵',
        'mp4': '🎬',
        'avi': '🎬',
        'mov': '🎬',
        'doc': '📘',
        'docx': '📘',
        'xls': '📊',
        'xlsx': '📊',
        'ppt': '📽️',
        'pptx': '📽️'
    };

    return icons[ext] || '📄';
}

// 格式化文件大小
function formatFileSize(bytes) {
    if (bytes === 0) return '0 B';

    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));

    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

// 预览文件
async function previewFile(path) {
    selectedFile = path;
    previewTitle.textContent = path;

    try {
        const response = await fetch(`/api/file?path=${encodeURIComponent(path)}`, {
            credentials: 'include'
        });
        const data = await response.json();

        if (data.error) {
            previewContent.textContent = '无法预览文件: ' + data.error;
        } else {
            previewContent.textContent = data.content;
        }
    } catch (error) {
        previewContent.textContent = '加载文件失败: ' + error.message;
    }

    filePreview.classList.add('active');
}

// 更新快捷导航
function updateQuickNav() {
    // 清空现有导航
    quickNavList.innerHTML = '<li><a href="#" data-path=".">当前目录</a></li>';

    // 分割路径并创建导航
    const parts = currentPath.split('/').filter(p => p !== '');
    let current = '';

    parts.forEach(part => {
        current += '/' + part;
        const li = document.createElement('li');
        const a = document.createElement('a');
        a.href = '#';
        a.textContent = part;
        a.dataset.path = current;
        a.dataset.action = 'navigate';
        li.appendChild(a);
        quickNavList.appendChild(li);
    });

    // 使用事件委托，确保动态生成的链接也能工作
    quickNavList.removeEventListener('click', handleQuickNavClick);
    quickNavList.addEventListener('click', handleQuickNavClick);
}

// 处理快捷导航点击事件
function handleQuickNavClick(e) {
    const link = e.target.closest('a[data-action="navigate"]');
    if (link) {
        e.preventDefault();
        e.stopPropagation();
        const path = link.dataset.path;
        console.log('Quick nav clicked:', path);
        loadFiles(path);
    }
}

// 事件监听器
backBtn.addEventListener('click', () => {
    if (currentPath !== '.') {
        const parent = currentPath.substring(0, currentPath.lastIndexOf('/')) || '.';
        loadFiles(parent);
    }
});

refreshBtn.addEventListener('click', () => {
    loadFiles(currentPath);
});

closePreviewBtn.addEventListener('click', () => {
    filePreview.classList.remove('active');
    selectedFile = null;
});

// 键盘快捷键
document.addEventListener('keydown', (e) => {
    // F5 刷新
    if (e.key === 'F5') {
        e.preventDefault();
        loadFiles(currentPath);
    }

    // Esc 关闭预览
    if (e.key === 'Escape' && filePreview.classList.contains('active')) {
        filePreview.classList.remove('active');
        selectedFile = null;
    }
});

// 显示加载中
function showLoading() {
    fileListContainer.innerHTML = '<div class="loading">加载中...</div>';
}

// 显示错误
function showError(message) {
    const errorDiv = document.createElement('div');
    errorDiv.className = 'error';
    errorDiv.textContent = message;
    fileListContainer.innerHTML = '';
    fileListContainer.appendChild(errorDiv);
}

// 双击文件时在新标签页打开（如果支持）
fileListContainer.addEventListener('dblclick', (e) => {
    const fileItem = e.target.closest('.file-item');
    if (fileItem && !fileItem.querySelector('.file-name').classList.contains('dir-indicator')) {
        window.open(fileItem.dataset.path, '_blank');
    }
});