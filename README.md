# Go 文件浏览器

这是一个使用 Go 语言开发的文件浏览器网页应用，支持用户认证和文件浏览功能。

## 功能特点

### 核心功能
- 🔍 浏览目录和文件
- 📁 文件夹图标和文件类型图标
- 📄 文件内容预览（支持文本文件）
- 🚫 限制：只能预览文本文件（.txt, .md, .go, .js, .html, .css, .json, .xml, .yaml, .yml）
- 📍 路径导航和返回上级
- 🔄 刷新当前目录
- ⌨️ 键盘快捷键支持（F5 刷新，Esc 关闭预览）
- 📱 响应式设计，支持移动设备

### 用户认证系统
- 🔐 用户注册功能：支持用户名、密码、邮箱注册
- 🔑 用户登录功能：验证用户凭据并创建会话
- 🚪 用户登出功能：清除会话和 Cookie
- 🔒 密码加密存储：使用 bcrypt 算法加密存储密码
- ✅ 密码验证：安全验证用户密码

### 验证码系统
- 🖼️ 验证码生成：生成 4 位英文字母和数字的验证码
- 📷 验证码图片：使用 Go 标准库生成 PNG 图片
- 🔍 验证码验证：验证用户输入的验证码
- ⏰ 验证码过期：验证码 15 分钟后自动过期
- 🎨 验证码干扰：添加简单的干扰线和噪点

### 会话管理
- 💾 会话创建：登录时创建会话
- 🔍 会话验证：验证用户会话状态
- ⏰ 会话过期：会话 24 小时后自动过期
- 🗑️ 会话删除：登出时删除会话
- 🍪 Cookie 管理：使用 HttpOnly Cookie 存储会话 ID

## 启动应用

1. 确保已安装 Go 环境
2. 在项目目录下运行：
   ```bash
   go run main.go
   ```
3. 打开浏览器访问：http://localhost:8081

## API 接口

### 认证相关接口

#### 1. 用户注册
```
POST /api/auth/register
```

**请求示例：**
```json
{
  "username": "test",
  "password": "password123",
  "email": "test@example.com",
  "captcha": "ABCD",
  "captcha_id": "captcha_123"
}
```

#### 2. 用户登录
```
POST /api/auth/login
```

**请求示例：**
```json
{
  "username": "test",
  "password": "password123",
  "captcha": "ABCD",
  "captcha_id": "captcha_123"
}
```

#### 3. 用户登出
```
POST /api/auth/logout
```

#### 4. 获取验证码
```
GET /api/auth/captcha
```

**响应示例：**
```json
{
  "id": "captcha_123",
  "image": "data:image/png;base64,...",
  "error": ""
}
```

#### 5. 获取登录状态
```
GET /api/auth/status
```

**响应示例：**
```json
{
  "logged_in": true,
  "username": "test"
}
```

### 文件相关接口（需要认证）

#### 1. 获取文件列表
```
GET /api/files?path=<path>
```

**响应示例：**
```json
{
  "path": "/home/hsk/hello",
  "parent": "/home/hsk",
  "files": [
    {
      "name": "main.go",
      "path": "/home/hsk/hello/main.go",
      "isDir": false,
      "size": 5456,
      "modTime": "2026-04-01 10:46:31"
    },
    {
      "name": "static",
      "path": "/home/hsk/hello/static",
      "isDir": true,
      "modTime": "2026-04-01 10:42:14"
    }
  ]
}
```

#### 2. 获取文件内容
```
GET /api/file?path=<file_path>
```

**响应示例：**
```json
{
  "path": "/home/hsk/hello/main.go",
  "content": "package main\n\nimport (\n    ...\n)\n\nfunc main() {\n    fmt.Println(\"Hello, World!\")\n}\n"
}
```

### 3. 原有 API 接口（保留）
```
GET /hsk/get_info
```

## 项目结构

```
/hello
├── main.go          # 主服务器程序
├── data/
│   └── users.json   # 用户数据存储
├── templates/
│   ├── index.html   # 主页面模板
│   ├── login.html   # 登录页面模板
│   └── register.html # 注册页面模板
├── static/
│   ├── css/
│   │   ├── style.css    # 主样式文件
│   │   └── auth.css     # 认证页面样式
│   └── js/
│       ├── app.js       # 主页面 JavaScript
│       └── auth.js      # 认证相关 JavaScript
└── README.md        # 说明文档
```

## 技术栈

- **后端**：Go 标准库（net/http, html/template, os, path/filepath 等）
- **前端**：原生 HTML/CSS/JavaScript
- **通信**：RESTful API + JSON
- **密码加密**：bcrypt
- **验证码生成**：Go 标准库 image 包
- **数据存储**：JSON 文件（用户数据）

## 使用说明

1. **访问应用**：打开浏览器访问 http://localhost:8081
2. **注册用户**：点击 "立即注册" 创建新用户
3. **登录系统**：输入用户名和密码登录
4. **浏览文件**：登录后可以浏览服务器上的文件和目录
5. **预览文件**：点击文本文件查看内容
6. **返回上级**：点击文件列表顶部的 ".." 或使用返回按钮
7. **刷新目录**：点击刷新按钮或按 F5
8. **关闭预览**：点击预览窗口的关闭按钮或按 Esc
9. **登出系统**：点击右上角的 "退出登录" 按钮

## 安全特性

- 🔒 密码加密：使用 bcrypt 算法加密存储密码
- 🍪 会话安全：使用 HttpOnly Cookie 存储会话 ID
- 🛡️ CSRF 防护：设置 SameSite Cookie
- 📝 输入验证：验证用户名和密码长度
- 🤖 验证码防护：防止自动化攻击
- 🔐 认证中间件：保护需要认证的 API 接口
- 📁 路径安全：规范化文件路径，防止路径遍历攻击

## 安全提示

- 本应用仅用于本地文件浏览
- 默认访问当前目录及其子目录
- 出于安全考虑，不支持下载文件
- 非文本文件无法预览
- 建议在本地环境使用，不要在生产环境部署

## 扩展功能建议

如果需要更多功能，可以考虑：
1. 📤 文件上传功能
2. 🔍 文件搜索功能
3. 🖼️ 图片文件预览
4. 💾 文件下载功能
5. 🔧 配置访问目录范围
6. 📊 日志记录
7. 🧪 单元测试和集成测试

## 许可证

MIT License