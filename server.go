package main

import (
	"crypto/subtle"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type FileServer struct {
	RootDir      string
	EnableUpload bool
	AuthUser     string
	AuthPass     string
}

func (fs *FileServer) handler(w http.ResponseWriter, r *http.Request) {
	// 基本认证
	if fs.AuthUser != "" && fs.AuthPass != "" {
		user, pass, ok := r.BasicAuth()
		if !ok || subtle.ConstantTimeCompare([]byte(user), []byte(fs.AuthUser)) != 1 ||
			subtle.ConstantTimeCompare([]byte(pass), []byte(fs.AuthPass)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="File Server"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
	}

	// 清理路径，防止目录遍历攻击
	cleanPath := filepath.Clean(r.URL.Path)
	if strings.Contains(cleanPath, "..") {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	// 构建完整文件路径
	fullPath := filepath.Join(fs.RootDir, cleanPath)

	// 确保路径在根目录内
	if !strings.HasPrefix(fullPath, fs.RootDir) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	log.Printf("%s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)

	switch r.Method {
	case http.MethodGet:
		fs.handleGet(w, r, fullPath)
	case http.MethodPost:
		if fs.EnableUpload {
			// 检查是否是创建文件夹的请求
			if r.FormValue("action") == "create_folder" {
				fs.handleCreateFolder(w, r, fullPath)
			} else {
				fs.handleUpload(w, r, fullPath)
			}
		} else {
			http.Error(w, "Upload not enabled", http.StatusForbidden)
		}
	case http.MethodDelete:
		if fs.EnableUpload {
			fs.handleDelete(w, r, fullPath)
		} else {
			http.Error(w, "Delete not enabled", http.StatusForbidden)
		}
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (fs *FileServer) handleGet(w http.ResponseWriter, r *http.Request, fullPath string) {
	info, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			http.NotFound(w, r)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// 如果是目录，显示目录列表
	if info.IsDir() {
		fs.renderDirectory(w, r, fullPath)
		return
	}

	// 如果是文件，提供下载
	http.ServeFile(w, r, fullPath)
}

func (fs *FileServer) handleUpload(w http.ResponseWriter, r *http.Request, fullPath string) {
	// 解析表单，限制最大内存为 32MB
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Failed to get file: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 确保目标目录存在
	if info, err := os.Stat(fullPath); err == nil && !info.IsDir() {
		http.Error(w, "Target is not a directory", http.StatusBadRequest)
		return
	}

	// 构建目标文件路径，如果文件已存在则添加时间戳
	destPath := filepath.Join(fullPath, header.Filename)
	if _, err := os.Stat(destPath); err == nil {
		// 文件已存在，在文件名后添加时间戳
		ext := filepath.Ext(header.Filename)
		nameWithoutExt := header.Filename[:len(header.Filename)-len(ext)]
		timestamp := time.Now().Format("20060102_150405")
		destPath = filepath.Join(fullPath, nameWithoutExt+"_"+timestamp+ext)
	}

	// 创建目标文件
	destFile, err := os.Create(destPath)
	if err != nil {
		http.Error(w, "Failed to create file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer destFile.Close()

	// 复制文件内容
	written, err := io.Copy(destFile, file)
	if err != nil {
		http.Error(w, "Failed to save file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("Uploaded: %s (%d bytes)", destPath, written)

	// 重定向回目录页面
	http.Redirect(w, r, r.URL.Path, http.StatusSeeOther)
}

func (fs *FileServer) handleCreateFolder(w http.ResponseWriter, r *http.Request, fullPath string) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	folderName := r.FormValue("foldername")
	if folderName == "" {
		http.Error(w, "Folder name is required", http.StatusBadRequest)
		return
	}

	// 验证文件夹名称
	if strings.ContainsAny(folderName, "\\/:*?\"<>|") {
		http.Error(w, "Invalid folder name", http.StatusBadRequest)
		return
	}

	// 确保目标路径是目录
	if info, err := os.Stat(fullPath); err == nil && !info.IsDir() {
		http.Error(w, "Target is not a directory", http.StatusBadRequest)
		return
	}

	// 创建文件夹
	folderPath := filepath.Join(fullPath, folderName)
	if err := os.MkdirAll(folderPath, 0755); err != nil {
		http.Error(w, "Failed to create folder: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("Created folder: %s", folderPath)

	// 重定向回目录页面
	http.Redirect(w, r, r.URL.Path, http.StatusSeeOther)
}

func (fs *FileServer) handleDelete(w http.ResponseWriter, r *http.Request, fullPath string) {
	if err := os.RemoveAll(fullPath); err != nil {
		http.Error(w, "Failed to delete: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("Deleted: %s", fullPath)

	// 重定向到父目录
	parentPath := filepath.Dir(r.URL.Path)
	if parentPath == "." {
		parentPath = "/"
	}
	http.Redirect(w, r, parentPath, http.StatusSeeOther)
}

func (fs *FileServer) renderDirectory(w http.ResponseWriter, r *http.Request, fullPath string) {
	entries, err := os.ReadDir(fullPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 获取相对路径用于显示
	relPath, _ := filepath.Rel(fs.RootDir, fullPath)
	if relPath == "." {
		relPath = "/"
	} else {
		relPath = "/" + filepath.ToSlash(relPath)
	}

	// 获取语言参数
	lang := LangZh // 默认中文
	if langParam := r.URL.Query().Get("lang"); langParam == "en" {
		lang = LangEn
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, renderHTMLWithLang(relPath, entries, r.URL.Path, fs.EnableUpload, lang))
}
