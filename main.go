package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	mrand "math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// FileInfo 文件信息结构
type FileInfo struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size,omitempty"`
	ModTime string `json:"modTime,omitempty"`
}

// DirectoryResponse 目录响应结构
type DirectoryResponse struct {
	Path   string     `json:"path"`
	Parent string     `json:"parent"`
	Files  []FileInfo `json:"files"`
	Error  string     `json:"error,omitempty"`
}

// FileResponse 文件响应结构
type FileResponse struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	Error   string `json:"error,omitempty"`
}

// 认证相关数据结构
type User struct {
	Username  string `json:"username"`
	Password  string `json:"password"` // bcrypt 加密后的密码
	Email     string `json:"email,omitempty"`
	CreatedAt string `json:"created_at"`
}

type UserStore struct {
	Users []User `json:"users"`
	mu    sync.RWMutex
}

type Session struct {
	Username  string
	CreatedAt time.Time
	ExpiresAt time.Time
}

var (
	users    = UserStore{Users: make([]User, 0)}
	sessions = sync.Map{}
	captchas = sync.Map{}
)

// 认证请求和响应结构
type AuthRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	Email     string `json:"email,omitempty"`
	Captcha   string `json:"captcha"`
	CaptchaID string `json:"captcha_id"`
}

type AuthResponse struct {
	Success  bool   `json:"success"`
	Message  string `json:"message"`
	Username string `json:"username,omitempty"`
}

type Captcha struct {
	Code      string
	ExpiresAt time.Time
}

type CaptchaResponse struct {
	ID    string `json:"id"`
	Image string `json:"image"` // base64 编码
	Error string `json:"error,omitempty"`
}

type AuthStatusResponse struct {
	LoggedIn bool   `json:"logged_in"`
	Username string `json:"username,omitempty"`
}

var templates = template.Must(template.ParseFiles(
	"templates/index.html",
	"templates/login.html",
	"templates/register.html",
))

// getInfoHandler 原有的API
func getInfoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	response := map[string]string{"info": "hsk"}
	json.NewEncoder(w).Encode(response)
}

// filesHandler 文件浏览API
func filesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 获取查询参数中的路径
	queryPath := r.URL.Query().Get("path")
	if queryPath == "" {
		queryPath = "." // 默认当前目录
	}

	// 规范化路径
	absPath, err := filepath.Abs(queryPath)
	if err != nil {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	// 读取目录信息
	dir, err := os.Open(absPath)
	if err != nil {
		renderErrorResponse(w, absPath, "Directory not found")
		return
	}
	defer dir.Close()

	entries, err := dir.Readdir(-1)
	if err != nil {
		renderErrorResponse(w, absPath, "Failed to read directory")
		return
	}

	// 构建响应
	parent := filepath.Dir(absPath)
	if parent == absPath {
		parent = "" // 防止无限循环
	}

	response := DirectoryResponse{
		Path:   absPath,
		Parent: parent,
		Files:  make([]FileInfo, 0, len(entries)),
	}

	// 处理每个文件/目录
	for _, entry := range entries {
		info := FileInfo{
			Name:    entry.Name(),
			Path:    filepath.Join(absPath, entry.Name()),
			IsDir:   entry.IsDir(),
			ModTime: entry.ModTime().Format("2006-01-02 15:04:05"),
		}

		if !entry.IsDir() {
			info.Size = entry.Size()
		}

		response.Files = append(response.Files, info)
	}

	// 设置响应头
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	json.NewEncoder(w).Encode(response)
}

// fileContentHandler 文件内容API
func fileContentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	filePath := r.URL.Query().Get("path")
	if filePath == "" {
		http.Error(w, "Path parameter is required", http.StatusBadRequest)
		return
	}

	// 检查是否是文本文件
	ext := strings.ToLower(filepath.Ext(filePath))
	textExtensions := map[string]bool{
		".txt":  true,
		".md":   true,
		".go":   true,
		".js":   true,
		".html": true,
		".css":  true,
		".json": true,
		".xml":  true,
		".yaml": true,
		".yml":  true,
	}

	if !textExtensions[ext] {
		http.Error(w, "Non-text files are not supported", http.StatusBadRequest)
		return
	}

	// 读取文件内容
	content, err := os.ReadFile(filePath)
	if err != nil {
		renderFileErrorResponse(w, filePath, "File not found")
		return
	}

	response := FileResponse{
		Path:    filePath,
		Content: string(content),
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	json.NewEncoder(w).Encode(response)
}

// indexHandler 主页面
func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// 检查登录状态
	cookie, err := r.Cookie("session_id")
	var isLoggedIn bool
	var username string

	if err == nil {
		username, isLoggedIn = verifySession(cookie.Value)
	}

	// 如果未登录，重定向到登录页
	if !isLoggedIn {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	// 渲染主页模板
	data := map[string]string{
		"Title":    "文件浏览器",
		"Username": username,
	}
	if err := templates.ExecuteTemplate(w, "index.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// 渲染目录错误响应
func renderErrorResponse(w http.ResponseWriter, path, error string) {
	response := DirectoryResponse{
		Path:  path,
		Error: error,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// 渲染文件错误响应
func renderFileErrorResponse(w http.ResponseWriter, path, error string) {
	response := FileResponse{
		Path:  path,
		Error: error,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// === 工具函数 ===

// 生成会话ID
func generateSessionID() string {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		log.Fatal("Failed to generate session ID:", err)
	}
	return hex.EncodeToString(b)
}

// 密码加密
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// 密码验证
func checkPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// 加载用户数据
func loadUsers() error {
	data, err := os.ReadFile("data/users.json")
	if err != nil {
		if os.IsNotExist(err) {
			// 如果文件不存在，创建空文件
			return saveUsers()
		}
		return err
	}
	return json.Unmarshal(data, &users)
}

// 保存用户数据
func saveUsers() error {
	file, err := os.Create("data/users.json")
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(users)
}

// 查找用户
func findUser(username string) (*User, bool) {
	users.mu.RLock()
	defer users.mu.RUnlock()

	for _, user := range users.Users {
		if user.Username == username {
			return &user, true
		}
	}
	return nil, false
}

// 添加用户
func addUser(user User) error {
	users.mu.Lock()
	defer users.mu.Unlock()

	// 检查用户名是否已存在
	for _, u := range users.Users {
		if u.Username == user.Username {
			return fmt.Errorf("用户名已存在")
		}
	}

	users.Users = append(users.Users, user)
	return saveUsers()
}

// === 认证功能函数 ===

// 生成验证码
func generateCaptcha() (string, string, error) {
	// 生成 4 位随机英文字母
	letters := []rune("ABCDEFGHJKLMNPQRSTUVWXYZ23456789")
	var code []rune
	for i := 0; i < 4; i++ {
		code = append(code, letters[mrand.Intn(len(letters))])
	}
	codeStr := string(code)
	captchaID := generateSessionID()

	// 创建验证码图片
	img := image.NewRGBA(image.Rect(0, 0, 800, 300))

	// 白色背景
	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	// 绘制验证码（简单的文字渲染）
	for i, c := range codeStr {
		// 随机颜色（易于阅读的颜色）
		colors := []color.Color{
			color.RGBA{R: 0, G: 0, B: 0, A: 255},    // 黑色
			color.RGBA{R: 20, G: 20, B: 20, A: 255}, // 深灰
			color.RGBA{R: 0, G: 51, B: 102, A: 255}, // 深蓝
			color.RGBA{R: 0, G: 102, B: 51, A: 255}, // 深绿
			color.RGBA{R: 102, G: 0, B: 0, A: 255},  // 深红
		}

		// 进一步调整位置，适应8x8缩放的更大字体
		x := 10 + i*150 + mrand.Intn(10) - 5
		y := 5 + mrand.Intn(20) - 10

		// 绘制大号文字
		drawText(img, x, y, string(c), colors[mrand.Intn(len(colors))])
	}

	// 添加少量干扰线（不影响可读性）
	for i := 0; i < 2; i++ {
		x1 := mrand.Intn(800)
		y1 := mrand.Intn(300)
		x2 := mrand.Intn(800)
		y2 := mrand.Intn(300)
		drawLine(img, image.Point{x1, y1}, image.Point{x2, y2},
			color.RGBA{R: 200, G: 200, B: 200, A: 100})
	}

	// 添加噪点（少量）
	for i := 0; i < 30; i++ {
		x := mrand.Intn(800)
		y := mrand.Intn(300)
		img.Set(x, y, color.RGBA{R: 220, G: 220, B: 220, A: 255})
	}

	// 编码为 base64
	var buf bytes.Buffer
	png.Encode(&buf, img)
	base64Img := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())

	// 存储验证码，15分钟后过期
	captchas.Store(captchaID, &Captcha{
		Code:      codeStr,
		ExpiresAt: time.Now().Add(15 * time.Minute),
	})

	return captchaID, base64Img, nil
}

// 绘制简单文字
func drawText(img *image.RGBA, x, y int, text string, col color.Color) {
	// 使用简单的点阵字符绘制
	charMap := map[rune][]string{
		'A': {
			"  ##  ",
			" #  # ",
			" #### ",
			"#    #",
			"#    #",
			"#    #",
		},
		'B': {
			"##### ",
			"#    #",
			"##### ",
			"#    #",
			"#    #",
			"##### ",
		},
		'C': {
			" #####",
			"#     ",
			"#     ",
			"#     ",
			"#     ",
			" #####",
		},
		'D': {
			"####  ",
			"#    #",
			"#    #",
			"#    #",
			"#    #",
			"####  ",
		},
		'E': {
			"######",
			"#     ",
			"##### ",
			"#     ",
			"#     ",
			"######",
		},
		'F': {
			"######",
			"#     ",
			"##### ",
			"#     ",
			"#     ",
			"#     ",
		},
		'G': {
			" #####",
			"#     ",
			"#  ###",
			"#    #",
			"#    #",
			" #####",
		},
		'H': {
			"#    #",
			"#    #",
			"######",
			"#    #",
			"#    #",
			"#    #",
		},
		'J': {
			"    ##",
			"    # ",
			"    # ",
			"    # ",
			"#### #",
			"    ##",
		},
		'K': {
			"#   # ",
			"#  #  ",
			"###   ",
			"#  #  ",
			"#   # ",
		},
		'L': {
			"#     ",
			"#     ",
			"#     ",
			"#     ",
			"#     ",
			"######",
		},
		'M': {
			"#    #",
			"##  ##",
			"# ## #",
			"#    #",
			"#    #",
			"#    #",
		},
		'N': {
			"#    #",
			"##   #",
			"# #  #",
			"#  # #",
			"#   ##",
			"#    #",
		},
		'P': {
			"##### ",
			"#    #",
			"#    #",
			"##### ",
			"#     ",
			"#     ",
		},
		'Q': {
			" #####",
			"#    #",
			"#    #",
			"# #  #",
			"  ## #",
			" #####",
		},
		'R': {
			"##### ",
			"#    #",
			"#    #",
			"##### ",
			"#  #  ",
			"#   # ",
		},
		'S': {
			" #####",
			"#     ",
			" #####",
			"     #",
			"##### ",
			"     #",
		},
		'T': {
			"######",
			"  #   ",
			"  #   ",
			"  #   ",
			"  #   ",
			"  #   ",
		},
		'V': {
			"#    #",
			"#    #",
			"#    #",
			"#    #",
			" #  # ",
			"  #  ",
		},
		'W': {
			"#    #",
			"#    #",
			"# ## #",
			"## ## ",
			"#    #",
			"#    #",
		},
		'X': {
			"#    #",
			" #  # ",
			"  #  ",
			" #  # ",
			"#    #",
		},
		'Y': {
			"#    #",
			" #  # ",
			"  #  ",
			"  #  ",
			"  #  ",
		},
		'Z': {
			"######",
			"    # ",
			"   #  ",
			"  #   ",
			"#     ",
			"######",
		},
		// 数字
		'2': {
			"######",
			"     #",
			" #### ",
			"#     ",
			"######",
			"     #",
		},
		'3': {
			"######",
			"     #",
			" #### ",
			"     #",
			" #### ",
			"    # ",
		},
		'4': {
			"#    #",
			"#    #",
			"######",
			"     #",
			"     #",
			"     #",
		},
		'5': {
			"######",
			"#     ",
			"######",
			"     #",
			"######",
			"     #",
		},
		'6': {
			" #### ",
			"#     ",
			"######",
			"#    #",
			"#    #",
			" #### ",
		},
		'7': {
			"######",
			"     #",
			"    # ",
			"   #  ",
			"  #   ",
			"  #   ",
		},
		'8': {
			" #### ",
			"#    #",
			" #### ",
			"#    #",
			"#    #",
			" #### ",
		},
		'9': {
			" #### ",
			"#    #",
			"#    #",
			" #####",
			"     #",
			" #### ",
		},
	}

	pattern, ok := charMap[rune(text[0])]
	if !ok {
		return
	}

	// 进一步增大文字大小，每个像素点放大为8x8
	scale := 8
	for row, line := range pattern {
		for charCol, ch := range line {
			if ch == '#' {
				// 绘制放大的像素点
				for i := 0; i < scale; i++ {
					for j := 0; j < scale; j++ {
						img.Set(x+charCol*scale+i, y+row*scale*2+j, col)
					}
				}
			}
		}
	}
}

// 验证验证码
func verifyCaptcha(captchaID, captcha string) bool {
	if captchaID == "" || captcha == "" {
		return false
	}

	captchaValue, ok := captchas.Load(captchaID)
	if !ok {
		return false
	}

	c := captchaValue.(*Captcha)
	if time.Now().After(c.ExpiresAt) {
		captchas.Delete(captchaID)
		return false
	}

	// 忽略大小写进行验证
	if strings.ToUpper(c.Code) != strings.ToUpper(captcha) {
		return false
	}

	// 验证后立即删除
	captchas.Delete(captchaID)
	return true
}

// 创建会话
func createSession(username string) string {
	sessionID := generateSessionID()
	sessions.Store(sessionID, &Session{
		Username:  username,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})
	return sessionID
}

// 验证会话
func verifySession(sessionID string) (string, bool) {
	session, ok := sessions.Load(sessionID)
	if !ok {
		return "", false
	}

	s := session.(*Session)
	if time.Now().After(s.ExpiresAt) {
		sessions.Delete(sessionID)
		return "", false
	}

	return s.Username, true
}

// 删除会话
func deleteSession(sessionID string) {
	sessions.Delete(sessionID)
}

// === 页面处理函数 ===

// 登录页面
func loginPageHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/login" {
		http.NotFound(w, r)
		return
	}

	// 如果已登录，重定向到主页
	cookie, err := r.Cookie("session_id")
	if err == nil {
		_, valid := verifySession(cookie.Value)
		if valid {
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
	}

	// 渲染登录页面模板
	data := map[string]string{
		"Title": "登录",
	}
	if err := templates.ExecuteTemplate(w, "login.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// 注册页面
func registerPageHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/register" {
		http.NotFound(w, r)
		return
	}

	// 如果已登录，重定向到主页
	cookie, err := r.Cookie("session_id")
	if err == nil {
		_, valid := verifySession(cookie.Value)
		if valid {
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
	}

	// 渲染注册页面模板
	data := map[string]string{
		"Title": "注册",
	}
	if err := templates.ExecuteTemplate(w, "register.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// === 请求处理函数 ===

// 注册处理函数
func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderAuthResponse(w, false, "Method not allowed", "")
		return
	}

	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		renderAuthResponse(w, false, "Invalid request", "")
		return
	}

	// 验证输入
	if len(req.Username) < 3 {
		renderAuthResponse(w, false, "用户名至少需要 3 个字符", "")
		return
	}

	if len(req.Password) < 8 {
		renderAuthResponse(w, false, "密码至少需要 8 个字符", "")
		return
	}

	// 验证验证码
	if !verifyCaptcha(req.CaptchaID, req.Captcha) {
		renderAuthResponse(w, false, "验证码错误或已过期", "")
		return
	}

	// 检查用户是否已存在
	if _, exists := findUser(req.Username); exists {
		renderAuthResponse(w, false, "用户名已存在", "")
		return
	}

	// 加密密码
	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		renderAuthResponse(w, false, "注册失败", "")
		return
	}

	// 创建用户
	newUser := User{
		Username:  req.Username,
		Password:  hashedPassword,
		Email:     req.Email,
		CreatedAt: time.Now().Format(time.RFC3339),
	}

	if err := addUser(newUser); err != nil {
		renderAuthResponse(w, false, "注册失败: "+err.Error(), "")
		return
	}

	renderAuthResponse(w, true, "注册成功", req.Username)
}

// 登录处理函数
func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderAuthResponse(w, false, "Method not allowed", "")
		return
	}

	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		renderAuthResponse(w, false, "Invalid request", "")
		return
	}

	// 验证验证码
	if !verifyCaptcha(req.CaptchaID, req.Captcha) {
		renderAuthResponse(w, false, "验证码错误或已过期", "")
		return
	}

	// 查找用户
	user, exists := findUser(req.Username)
	if !exists {
		renderAuthResponse(w, false, "用户名不存在", "")
		return
	}

	// 验证密码
	if !checkPassword(req.Password, user.Password) {
		renderAuthResponse(w, false, "密码错误", "")
		return
	}

	// 创建会话
	sessionID := createSession(req.Username)

	// 设置 Cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteStrictMode,
		Expires:  time.Now().Add(24 * time.Hour),
	})

	renderAuthResponse(w, true, "登录成功", req.Username)
}

// 登出处理函数
func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderAuthResponse(w, false, "Method not allowed", "")
		return
	}

	// 获取并删除会话
	cookie, err := r.Cookie("session_id")
	if err == nil {
		deleteSession(cookie.Value)
	}

	// 清除 Cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Expires:  time.Now().Add(-1 * time.Hour),
	})

	renderAuthResponse(w, true, "登出成功", "")
}

// 验证码处理函数
func captchaHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		renderCaptchaResponse(w, "", "", "Method not allowed")
		return
	}

	id, image, err := generateCaptcha()
	if err != nil {
		renderCaptchaResponse(w, "", "", "生成验证码失败")
		return
	}

	renderCaptchaResponse(w, id, image, "")
}

// 登录状态处理函数
func authStatusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		renderAuthStatusResponse(w, false, "")
		return
	}

	cookie, err := r.Cookie("session_id")
	if err != nil {
		if err == http.ErrNoCookie {
			renderAuthStatusResponse(w, false, "")
			return
		}
		renderAuthStatusResponse(w, false, "")
		return
	}

	username, valid := verifySession(cookie.Value)
	renderAuthStatusResponse(w, valid, username)
}

// === 认证中间件 ===

// 认证中间件
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 检查 API 是否需要认证
		if r.URL.Path == "/api/files" || r.URL.Path == "/api/file" {
			cookie, err := r.Cookie("session_id")
			if err != nil {
				if err == http.ErrNoCookie {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusUnauthorized)
					json.NewEncoder(w).Encode(map[string]string{"error": "未登录"})
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": "无效的会话"})
				return
			}

			username, valid := verifySession(cookie.Value)
			if !valid {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(map[string]string{"error": "会话已过期"})
				return
			}

			// 将用户名添加到请求上下文
			ctx := context.WithValue(r.Context(), "username", username)
			next.ServeHTTP(w, r.WithContext(ctx))
		} else {
			// 其他路径不需要认证
			next.ServeHTTP(w, r)
		}
	}
}

// === 渲染函数 ===

// 渲染认证响应
func renderAuthResponse(w http.ResponseWriter, success bool, message, username string) {
	response := AuthResponse{
		Success:  success,
		Message:  message,
		Username: username,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// 渲染验证码响应
func renderCaptchaResponse(w http.ResponseWriter, id, image, error string) {
	response := CaptchaResponse{
		ID:    id,
		Image: image,
		Error: error,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// 渲染登录状态响应
func renderAuthStatusResponse(w http.ResponseWriter, loggedIn bool, username string) {
	response := AuthStatusResponse{
		LoggedIn: loggedIn,
		Username: username,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	// 初始化随机数种子
	mrand.Seed(time.Now().UnixNano())

	// 加载用户数据
	if err := loadUsers(); err != nil {
		log.Fatal("Failed to load users:", err)
	}

	fmt.Println("Hello, Ubuntu + Golang!!!!!!")
	fmt.Println("文件服务器已启动")

	// 静态文件服务
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// 页面路由
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/login", loginPageHandler)
	http.HandleFunc("/register", registerPageHandler)

	// 认证路由
	http.HandleFunc("/api/auth/register", registerHandler)
	http.HandleFunc("/api/auth/login", loginHandler)
	http.HandleFunc("/api/auth/logout", logoutHandler)
	http.HandleFunc("/api/auth/captcha", captchaHandler)
	http.HandleFunc("/api/auth/status", authStatusHandler)

	// API 路由（需要认证）
	http.HandleFunc("/api/files", authMiddleware(filesHandler))
	http.HandleFunc("/api/file", authMiddleware(fileContentHandler))

	// 原有的API（保持不变）
	http.HandleFunc("/hsk/get_info", getInfoHandler)

	port := ":8081"
	fmt.Printf("Server starting on port %s...n", port)
	fmt.Printf("Access http://localhost%s to browse filesn", port)
	fmt.Printf("Access http://localhost%s/hsk/get_info to get the responsen", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("Server error:", err)
	}
}

// 简单线条绘制
func drawLine(img *image.RGBA, p1, p2 image.Point, col color.Color) {
	dx := p2.X - p1.X
	dy := p2.Y - p1.Y
	steps := maxInt(absInt(dx), absInt(dy))
	if steps == 0 {
		return
	}

	for i := 0; i <= steps; i++ {
		x := p1.X + i*dx/steps
		y := p1.Y + i*dy/steps
		if x >= 0 && x < img.Bounds().Dx() && y >= 0 && y < img.Bounds().Dy() {
			img.Set(x, y, col)
		}
	}
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
