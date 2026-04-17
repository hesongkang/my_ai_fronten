# Go 文件浏览器

这是一个使用 Go 语言开发的简单文件浏览器网页应用，可以通过浏览器查看服务器上的文件结构。

## 功能特点

- 🔍 浏览目录和文件
- 📁 文件夹图标和文件类型图标
- 📄 文件内容预览（支持文本文件）
- 🚫 限制：只能预览文本文件（.txt, .md, .go, .js, .html, .css, .json, .xml, .yaml, .yml）
- 📍 路径导航和返回上级
- 🔄 刷新当前目录
- ⌨️ 键盘快捷键支持（F5 刷新，Esc 关闭预览）
- 📱 响应式设计，支持移动设备

## 启动应用

1. 确保已安装 Go 环境
2. 在项目目录下运行：
   ```bash
   go run main.go
   ```
3. 打开浏览器访问：http://localhost:8080

## API 接口

### 1. 获取文件列表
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

### 2. 获取文件内容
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
├── templates/
│   └── index.html   # HTML 模板
├── static/
│   ├── css/
│   │   └── style.css    # 样式文件
│   └── js/
│       └── app.js       # 前端 JavaScript
└── README.md        # 说明文档
```

## 技术栈

- **后端**：Go 标准库（net/http, html/template, os, path/filepath 等）
- **前端**：原生 HTML/CSS/JavaScript
- **通信**：RESTful API + JSON

## 使用说明

1. **浏览文件**：点击文件夹进入子目录，点击文件名预览内容
2. **返回上级**：点击文件列表顶部的 ".." 或使用返回按钮
3. **刷新目录**：点击刷新按钮或按 F5
4. **关闭预览**：点击预览窗口的关闭按钮或按 Esc
5. **快速导航**：左侧边栏显示当前路径的层级导航

## 安全提示

- 本应用仅用于本地文件浏览
- 默认访问当前目录及其子目录
- 出于安全考虑，不支持下载文件
- 非文本文件无法预览

## 扩展功能建议

如果需要更多功能，可以考虑：
1. 文件上传功能
2. 文件搜索功能
3. 图片文件预览
4. 文件下载功能
5. 用户认证
6. 配置访问目录范围

## 许可证

MIT License