# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

这是一个使用 Go 标准库开发的文件浏览器网页应用，支持通过浏览器查看服务器上的文件结构和预览文本文件内容。

## 开发命令

```bash
# 启动开发服务器
go run main.go

# 默认端口：8080
# 访问地址：http://localhost:8080
# 测试 API：http://localhost:8080/api/files?path=.
```

## 架构

**后端架构 (main.go):**
- 单文件单体应用，使用 Go 标准库
- HTTP 路由处理通过 `http.HandleFunc` 注册
- JSON 响应结构体：`DirectoryResponse`（文件列表）、`FileResponse`（文件内容）
- 文件类型白名单硬编码在 `fileContentHandler` 中

**前端架构:**
- 原生 JavaScript（无框架）
- 模板渲染：`templates/index.html` 使用 `html/template` 包
- 静态资源：`/static/` 路径通过 `http.FileServer` 提供
- 文件图标映射在 `getFileIcon()` 函数中定义

## API 接口

| 端点 | 方法 | 参数 | 说明 |
|------|------|------|------|
| `/api/files` | GET | `path` | 获取目录文件列表 |
| `/api/file` | GET | `path` | 获取文本文件内容（仅支持 .txt, .md, .go, .js, .html, .css, .json, .xml, .yaml, .yml） |
| `/hsk/get_info` | GET | - | 原有 API，返回 `{"info": "hsk"}` |

## 安全限制

- 仅支持预览白名单内的文本文件
- 不支持文件下载
- 非文本文件会返回 400 错误

## 前端交互

- 文件点击：目录进入，文件打开预览弹窗
- 快捷键：F5 刷新，Esc 关闭预览
- 响应式设计，支持移动设备
