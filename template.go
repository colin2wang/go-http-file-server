package main

import (
	"fmt"
	"io/fs"
	"strings"
)

// Language types
type Language string

const (
	LangZh Language = "zh"
	LangEn Language = "en"
)

// I18n texts for different languages
var i18nTexts = map[Language]map[string]string{
	LangZh: {
		"serverTitle":         "📁 HTTP 文件服务器",
		"home":                "🏠 根目录",
		"uploadSectionTitle":  "📤 上传文件",
		"selectFile":          "选择文件",
		"selected":            "已选择: ",
		"upload":              "上传",
		"createFolderTitle":   "📁 创建新文件夹",
		"folderName":          "文件夹名称",
		"create":              "创建",
		"parentDir":           ".. (上级目录)",
		"folder":              "文件夹",
		"delete":              "删除",
		"deleteFolderConfirm": "确定要删除此文件夹吗？",
		"deleteFileConfirm":   "确定要删除此文件吗？",
		"deleteConfirm":       `确定要删除 "%s" 吗？`,
		"emptyFolder":         "此文件夹为空",
		"statsFolders":        "文件夹",
		"statsFiles":          "文件",
		"statsTotalSize":      "总大小",
		"uploadFailed":        "上传失败",
		"createFailed":        "创建失败",
		"deleteFailed":        "删除失败",
		"langSwitchText":      "语言",
		"themeLight":          "浅色",
		"themeDark":           "深色",
		"themeText":           "主题",
	},
	LangEn: {
		"serverTitle":         "📁 HTTP File Server",
		"home":                "🏠 Home",
		"uploadSectionTitle":  "📤 Upload File",
		"selectFile":          "Select File",
		"selected":            "Selected: ",
		"upload":              "Upload",
		"createFolderTitle":   "📁 Create New Folder",
		"folderName":          "Folder Name",
		"create":              "Create",
		"parentDir":           ".. (Parent Directory)",
		"folder":              "Folder",
		"delete":              "Delete",
		"deleteFolderConfirm": "Are you sure you want to delete this folder?",
		"deleteFileConfirm":   "Are you sure you want to delete this file?",
		"deleteConfirm":       `Are you sure you want to delete "%s"?`,
		"emptyFolder":         "This folder is empty",
		"statsFolders":        "Folders",
		"statsFiles":          "Files",
		"statsTotalSize":      "Total Size",
		"uploadFailed":        "Upload failed",
		"createFailed":        "Create failed",
		"deleteFailed":        "Delete failed",
		"langSwitchText":      "Language",
		"themeLight":          "Light",
		"themeDark":           "Dark",
		"themeText":           "Theme",
	},
}

// GetText returns localized text for the given key
func GetText(lang Language, key string) string {
	if texts, ok := i18nTexts[lang]; ok {
		if text, ok := texts[key]; ok {
			return text
		}
	}
	// Fallback to Chinese
	if text, ok := i18nTexts[LangZh][key]; ok {
		return text
	}
	return key
}

// renderHTML generates HTML page with file listing
func renderHTML(currentPath string, entries []fs.DirEntry, urlPath string, uploadEnabled bool) string {
	return renderHTMLWithLang(currentPath, entries, urlPath, uploadEnabled, LangZh)
}

// renderHTMLWithLang generates HTML page with specified language
func renderHTMLWithLang(currentPath string, entries []fs.DirEntry, urlPath string, uploadEnabled bool, lang Language) string {
	return renderHTMLContent(currentPath, entries, urlPath, uploadEnabled, lang)
}

// renderHTMLContent generates the main HTML content
func renderHTMLContent(currentPath string, entries []fs.DirEntry, urlPath string, uploadEnabled bool, lang Language) string {
	var sb strings.Builder
	sb.WriteString(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>HTTP File Server - ` + currentPath + `</title>
    <style>
        :root {
            /* Light theme (default) */
            --body-bg: #f0f2f5;
            --container-bg: #ffffff;
            --header-bg: #e8eaed;
            --header-text: #1a1a1a;
            --text-primary: #212529;
            --text-secondary: #6c757d;
            --file-item-bg: transparent;
            --file-item-hover: #f8f9fa;
            --upload-section-bg: #f8f9fa;
            --upload-section-border: #dee2e6;
            --input-border: #dee2e6;
            --border-color: #e9ecef;
            --stat-bg: #f8f9fa;
            --icon-btn-bg: rgba(0,0,0,0.1);
            --icon-btn-hover: rgba(0,0,0,0.2);
            --breadcrumb-bg: rgba(0,0,0,0.05);
        }

        .theme-dark {
            --body-bg: #1a1a1a;
            --container-bg: #2d2d2d;
            --header-bg: linear-gradient(135deg, #2d3748 0%, #4a5568 100%);
            --header-text: #ffffff;
            --text-primary: #ffffff;
            --text-secondary: #a0aec0;
            --file-item-bg: transparent;
            --file-item-hover: #3d3d3d;
            --upload-section-bg: #3d3d3d;
            --upload-section-border: #4a5568;
            --input-border: #4a5568;
            --border-color: #4a5568;
            --stat-bg: #3d3d3d;
            --icon-btn-bg: rgba(255,255,255,0.1);
            --icon-btn-hover: rgba(255,255,255,0.2);
            --breadcrumb-bg: rgba(255,255,255,0.1);
        }

        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: var(--body-bg);
            min-height: 100vh;
            padding: 20px;
            transition: background-color 0.3s;
        }
        .container {
            max-width: 1200px;
            margin: 0 auto;
            background: var(--container-bg);
            border-radius: 10px;
            box-shadow: 0 10px 40px rgba(0,0,0,0.2);
            overflow: hidden;
            transition: background-color 0.3s;
        }
        .header {
            background: var(--header-bg);
            color: var(--header-text);
            padding: 30px;
            position: relative;
        }
        .header h1 {
            font-size: 28px;
            margin-bottom: 10px;
        }
        .lang-switch {
            position: absolute;
            top: 20px;
            right: 20px;
            display: flex;
            gap: 10px;
        }
        .lang-switch a, .lang-switch button {
            color: var(--header-text);
            text-decoration: none;
            padding: 8px 16px;
            background: var(--icon-btn-bg);
            border: none;
            border-radius: 4px;
            font-size: 14px;
            cursor: pointer;
            transition: background 0.3s;
        }
        .lang-switch a:hover, .lang-switch button:hover {
            background: var(--icon-btn-hover);
        }
        .theme-switch {
            position: absolute;
            top: 20px;
            right: 180px;
        }
        .theme-switch button {
            color: var(--header-text);
            background: var(--icon-btn-bg);
            border: none;
            padding: 8px 16px;
            border-radius: 4px;
            cursor: pointer;
            font-size: 14px;
            transition: background 0.3s;
        }
        .theme-switch button:hover {
            background: var(--icon-btn-hover);
        }
        .breadcrumb {
            font-size: 14px;
            opacity: 0.9;
        }
        .breadcrumb a {
            color: var(--header-text);
            text-decoration: none;
            padding: 5px 10px;
            border-radius: 3px;
            transition: background 0.3s;
        }
        .breadcrumb a:hover {
            background: var(--breadcrumb-bg);
        }
        .content {
            padding: 30px;
        }
        .upload-section {
            background: var(--upload-section-bg);
            border: 2px dashed var(--upload-section-border);
            border-radius: 8px;
            padding: 30px;
            margin-bottom: 30px;
            text-align: center;
            transition: background-color 0.3s, border-color 0.3s;
        }
        .upload-section h3 {
            color: var(--text-primary);
            margin-bottom: 15px;
        }
        .file-input-wrapper {
            position: relative;
            display: inline-block;
            margin: 10px 0;
        }
        input[type="file"] {
            display: none;
        }
        .file-label {
            display: inline-block;
            padding: 12px 30px;
            background: #667eea;
            color: white;
            border-radius: 5px;
            cursor: pointer;
            transition: background 0.3s;
        }
        .file-label:hover {
            background: #5568d3;
        }
        .upload-btn {
            padding: 12px 30px;
            background: #28a745;
            color: white;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            font-size: 16px;
            transition: background 0.3s;
            margin-left: 10px;
        }
        .upload-btn:hover {
            background: #218838;
        }
        .file-list {
            list-style: none;
        }
        .file-item {
            display: flex;
            align-items: center;
            padding: 15px;
            border-bottom: 1px solid var(--border-color);
            transition: background 0.2s;
        }
        .file-item:hover {
            background: var(--file-item-hover);
        }
        .file-icon {
            width: 40px;
            height: 40px;
            margin-right: 15px;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 24px;
        }
        .file-info {
            flex: 1;
        }
        .file-name {
            font-size: 16px;
            color: var(--text-primary);
            text-decoration: none;
            font-weight: 500;
        }
        .file-name:hover {
            color: #667eea;
        }
        .file-meta {
            font-size: 13px;
            color: var(--text-secondary);
            margin-top: 3px;
        }
        .file-actions {
            display: flex;
            gap: 10px;
        }
        .delete-btn {
            padding: 6px 15px;
            background: #dc3545;
            color: white;
            border: none;
            border-radius: 4px;
            cursor: pointer;
            font-size: 13px;
            transition: background 0.3s;
        }
        .delete-btn:hover {
            background: #c82333;
        }
        .empty-folder {
            text-align: center;
            padding: 60px 20px;
            color: var(--text-secondary);
        }
        .empty-folder svg {
            width: 80px;
            height: 80px;
            margin-bottom: 20px;
            opacity: 0.3;
        }
        .stats {
            display: flex;
            gap: 20px;
            padding: 20px;
            background: var(--stat-bg);
            border-radius: 8px;
            margin-top: 20px;
            transition: background-color 0.3s;
        }
        .stat-item {
            flex: 1;
            text-align: center;
        }
        .stat-value {
            font-size: 24px;
            font-weight: bold;
            color: #667eea;
        }
        .stat-label {
            font-size: 13px;
            color: var(--text-secondary);
            margin-top: 5px;
        }
        #selectedFileName {
            margin-left: 10px;
            color: var(--text-primary);
        }
        input[type="text"] {
            background: var(--container-bg);
            color: var(--text-primary);
            border: 1px solid var(--input-border);
        }
        input[type="text"]::placeholder {
            color: var(--text-secondary);
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>` + GetText(lang, "serverTitle") + `</h1>
            <div class="theme-switch">
                <button id="themeToggle">` + GetText(lang, "themeText") + `: ` + GetText(lang, "themeLight") + `</button>
            </div>
            <div class="lang-switch">
                <a href="` + urlPath + `?lang=zh">中文</a>
                <a href="` + urlPath + `?lang=en" style="margin-left: 10px;">English</a>
            </div>
            <div class="breadcrumb">`)

	// 面包屑导航
	sb.WriteString(renderBreadcrumbWithLang(currentPath, lang))

	sb.WriteString(`
            </div>
        </div>
        <div class="content">`)

	// 上传表单
	if uploadEnabled {
		sb.WriteString(fmt.Sprintf(`
            <div class="upload-section">
                <h3>%s</h3>
                <form method="POST" enctype="multipart/form-data" id="uploadForm">
                    <div class="file-input-wrapper">
                        <input type="file" name="file" id="fileInput" required>
                        <label for="fileInput" class="file-label">%s</label>
                        <span id="selectedFileName"></span>
                    </div>
                    <button type="submit" class="upload-btn">%s</button>
                </form>
            </div>
            <div class="upload-section">
                <h3>%s</h3>
                <form method="POST" id="createFolderForm">
                    <input type="hidden" name="operation" value="create_folder">
                    <div class="file-input-wrapper">
                        <input type="text" name="foldername" id="foldername" placeholder="%s" required
                               style="padding: 12px 15px; border: 1px solid #dee2e6; border-radius: 5px; font-size: 14px; width: 250px;">
                    </div>
                    <button type="submit" class="upload-btn" style="background: #17a2b8;">%s</button>
                </form>
            </div>`,
			GetText(lang, "uploadSectionTitle"),
			GetText(lang, "selectFile"),
			GetText(lang, "upload"),
			GetText(lang, "createFolderTitle"),
			GetText(lang, "folderName"),
			GetText(lang, "create")))
	}

	// 文件列表
	dirCount := 0
	fileCount := 0
	var totalSize int64

	sb.WriteString(`<ul class="file-list">`)

	// 如果不是根目录，显示返回上一级
	if currentPath != "/" {
		parentLink := "../"
		if lang != LangZh {
			parentLink += "?lang=" + string(lang)
		}
		sb.WriteString(fmt.Sprintf(`
                <li class="file-item">
                    <div class="file-icon">📁</div>
                    <div class="file-info">
                        <a href="%s" class="file-name">%s</a>
                    </div>
                </li>`, parentLink, GetText(lang, "parentDir")))
	}

	if len(entries) == 0 {
		sb.WriteString(fmt.Sprintf(`
            <div class="empty-folder">
                <svg viewBox="0 0 24 24" fill="currentColor">
                    <path d="M10 4H4c-1.1 0-1.99.9-1.99 2L2 18c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V8c0-1.1-.9-2-2-2h-8l-2-2z"/>
                </svg>
                <h3>%s</h3>
            </div>`, GetText(lang, "emptyFolder")))
	}

	// 先显示目录
	for _, entry := range entries {
		if entry.IsDir() {
			dirCount++
			name := entry.Name()
			dirLink := name + "/"
			if lang != LangZh {
				dirLink += "?lang=" + string(lang)
			}
			sb.WriteString(fmt.Sprintf(`
                <li class="file-item">
                    <div class="file-icon">📁</div>
                    <div class="file-info">
                        <a href="%s" class="file-name">%s</a>
                        <div class="file-meta">%s</div>
                    </div>`, dirLink, name, GetText(lang, "folder")))

			if uploadEnabled {
				sb.WriteString(fmt.Sprintf(`
                    <div class="file-actions">
                        <form method="POST" action="%s" style="display:inline;" onsubmit="return confirm('%s');">
                            <input type="hidden" name="_method" value="DELETE">
                            <button type="submit" class="delete-btn" onclick="event.preventDefault(); deleteItem('%s');">%s</button>
                        </form>
                    </div>`, name, GetText(lang, "deleteFolderConfirm"), name, GetText(lang, "delete")))
			}

			sb.WriteString(`</li>`)
		}
	}

	// 再显示文件
	for _, entry := range entries {
		if !entry.IsDir() {
			fileCount++
			info, _ := entry.Info()
			name := entry.Name()
			size := info.Size()
			totalSize += size
			modTime := info.ModTime().Format("2006-01-02 15:04:05")

			icon := getFileIcon(name)

			sb.WriteString(fmt.Sprintf(`
                <li class="file-item">
                    <div class="file-icon">%s</div>
                    <div class="file-info">
                        <a href="%s" class="file-name" download>%s</a>
                        <div class="file-meta">%s · %s</div>
                    </div>`, icon, name, name, formatSize(size), modTime))

			if uploadEnabled {
				sb.WriteString(fmt.Sprintf(`
                    <div class="file-actions">
                        <form method="POST" action="%s" style="display:inline;" onsubmit="return confirm('%s');">
                            <input type="hidden" name="_method" value="DELETE">
                            <button type="submit" class="delete-btn" onclick="event.preventDefault(); deleteItem('%s');">%s</button>
                        </form>
                    </div>`, name, GetText(lang, "deleteFileConfirm"), name, GetText(lang, "delete")))
			}

			sb.WriteString(`</li>`)
		}
	}

	sb.WriteString(`</ul>`)

	// 统计信息
	sb.WriteString(fmt.Sprintf(`
            <div class="stats">
                <div class="stat-item">
                    <div class="stat-value">%d</div>
                    <div class="stat-label">%s</div>
                </div>
                <div class="stat-item">
                    <div class="stat-value">%d</div>
                    <div class="stat-label">%s</div>
                </div>
                <div class="stat-item">
                    <div class="stat-value">%s</div>
                    <div class="stat-label">%s</div>
                </div>
            </div>`, dirCount, GetText(lang, "statsFolders"), fileCount, GetText(lang, "statsFiles"), formatSize(totalSize), GetText(lang, "statsTotalSize")))

	sb.WriteString(`
        </div>
    </div>
    <script>
        // Theme switching
        const themeToggle = document.getElementById('themeToggle');
        const body = document.body;
        const themeLightText = '` + GetText(lang, "themeLight") + `';
        const themeDarkText = '` + GetText(lang, "themeDark") + `';
        const themeLabelText = '` + GetText(lang, "themeText") + `';
        
        // Load saved theme from localStorage
        const savedTheme = localStorage.getItem('theme');
        if (savedTheme === 'dark') {
            body.classList.add('theme-dark');
            themeToggle.textContent = themeLabelText + ': ' + themeDarkText;
        }
        
        themeToggle.addEventListener('click', function() {
            body.classList.toggle('theme-dark');
            const isDark = body.classList.contains('theme-dark');
            localStorage.setItem('theme', isDark ? 'dark' : 'light');
            themeToggle.textContent = themeLabelText + ': ' + (isDark ? themeDarkText : themeLightText);
        });
        
        document.getElementById('fileInput')?.addEventListener('change', function(e) {
            const fileName = e.target.files[0]?.name || '';
            document.getElementById('selectedFileName').textContent = fileName ? '` + GetText(lang, "selected") + `' + fileName : '';
        });

        // 上传文件
        document.getElementById('uploadForm')?.addEventListener('submit', function(e) {
            e.preventDefault();
            const formData = new FormData(this);
            fetch(this.action, {
                method: 'POST',
                body: formData
            }).then(response => {
                if (response.redirected || response.ok) {
                    window.location.reload();
                } else {
                    alert('` + GetText(lang, "uploadFailed") + `');
                }
            }).catch(error => {
                alert('` + GetText(lang, "uploadFailed") + `: ' + error);
            });
        });

        // 创建文件夹
        document.getElementById('createFolderForm')?.addEventListener('submit', function(e) {
            e.preventDefault();
            const formData = new FormData(this);
            fetch(this.action || window.location.href, {
                method: 'POST',
                body: formData
            }).then(response => {
                if (response.redirected || response.ok) {
                    window.location.reload();
                } else {
                    alert('` + GetText(lang, "createFailed") + `');
                }
            }).catch(error => {
                alert('` + GetText(lang, "createFailed") + `: ' + error);
            });
        });

        function deleteItem(name) {
            if (confirm('` + GetText(lang, "deleteConfirm") + `'.replace('%s', name))) {
                fetch(name, {
                    method: 'DELETE'
                }).then(response => {
                    if (response.ok) {
                        window.location.reload();
                    } else {
                        alert('` + GetText(lang, "deleteFailed") + `');
                    }
                });
            }
        }
    </script>
</body>
</html>`)

	return sb.String()
}

func renderBreadcrumb(path string) string {
	return renderBreadcrumbWithLang(path, LangZh)
}

func renderBreadcrumbWithLang(path string, lang Language) string {
	if path == "/" {
		homeLink := "/"
		if lang != LangZh {
			homeLink += "?lang=" + string(lang)
		}
		return fmt.Sprintf(`<a href="%s">%s</a>`, homeLink, GetText(lang, "home"))
	}

	parts := strings.Split(strings.Trim(path, "/"), "/")
	var sb strings.Builder

	homeLink := "/"
	if lang != LangZh {
		homeLink += "?lang=" + string(lang)
	}
	sb.WriteString(fmt.Sprintf(`<a href="%s">%s</a>`, homeLink, strings.Split(GetText(lang, "home"), " ")[0])) // 只保留图标

	currentPath := ""
	for _, part := range parts {
		currentPath += "/" + part
		partLink := currentPath
		if lang != LangZh {
			partLink += "?lang=" + string(lang)
		}
		sb.WriteString(fmt.Sprintf(` / <a href="%s">%s</a>`, partLink, part))
	}

	return sb.String()
}

func getFileIcon(filename string) string {
	ext := strings.ToLower(filename[strings.LastIndex(filename, ".")+1:])

	icons := map[string]string{
		"pdf":  "📄",
		"doc":  "📝",
		"docx": "📝",
		"xls":  "📊",
		"xlsx": "📊",
		"ppt":  "📊",
		"pptx": "📊",
		"txt":  "📃",
		"zip":  "📦",
		"rar":  "📦",
		"7z":   "📦",
		"tar":  "📦",
		"gz":   "📦",
		"jpg":  "🖼️",
		"jpeg": "🖼️",
		"png":  "🖼️",
		"gif":  "🖼️",
		"bmp":  "🖼️",
		"svg":  "🖼️",
		"mp3":  "🎵",
		"wav":  "🎵",
		"flac": "🎵",
		"mp4":  "🎬",
		"avi":  "🎬",
		"mkv":  "🎬",
		"mov":  "🎬",
		"exe":  "⚙️",
		"msi":  "⚙️",
		"sh":   "⚙️",
		"py":   "🐍",
		"js":   "📜",
		"go":   "🔵",
		"java": "☕",
		"c":    "📜",
		"cpp":  "📜",
		"html": "🌐",
		"css":  "🎨",
		"json": "📋",
		"xml":  "📋",
		"md":   "📝",
	}

	if icon, ok := icons[ext]; ok {
		return icon
	}
	return "📄"
}

func formatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
