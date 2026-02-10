# HTTP File Server (Golang)

A lightweight HTTP file server written in Golang, similar to HFS (HTTP File Server).

## Screenshot
```shell
╔═══════════════════════════════════════════════════════════╗
║        HTTP File Server (Golang)                          ║
╠═══════════════════════════════════════════════════════════╣
║  Server Address: http://localhost:8080                   ║
║  Root Directory: C:\Workspaces\JetBrains\Goland\http-f... ║
║  Upload Enabled: true                                     ║
║  Authentication: Disabled                                 ║
╚═══════════════════════════════════════════════════════════╝

Press Ctrl+C to stop the server
```
![2026-2-10_16-35-37.png](images/2026-2-10_16-35-37.png)


## Features

- File browsing and directory listing
- File download
- File upload (enabled by default)
- File/folder deletion (enabled by default)
- Basic authentication (optional)
- Beautiful web interface
- Breadcrumb navigation
- File type icons
- Formatted file size display
- Secure path handling (prevents directory traversal attacks)
- YAML configuration file support
- Chinese/English language switching
- Dark/Light theme switching

## Build

```bash
go build -o http-file-server
```

## Usage

### Using Configuration File (Recommended)

Create a `config.yml` file:

```yaml
# HTTP File Server Configuration
# Command line arguments take precedence over this file

# Server port (default: 8080)
port: 8080

# Root directory to serve (default: ".")
root: "."

# Enable file upload (default: true)
upload: true

# Basic authentication (optional)
# user: "admin"
# pass: "password"
```

Then simply run:

```bash
./http-file-server
```

### Basic Usage

Start the server with default port 8080, serving the current directory:

```bash
./http-file-server
```

### Specify Port and Directory

```bash
./http-file-server -port 9090 -root /path/to/directory
```

### Enable File Upload

```bash
./http-file-server -upload
```

### Enable Authentication

```bash
./http-file-server -user admin -pass secret123
```

### Use Custom Configuration File

```bash
./http-file-server -config my-config.yml
```

### Complete Example

```bash
./http-file-server -port 8080 -root /home/user/files -upload -user admin -pass mypassword
```

## Command Line Arguments

| Parameter  | Default     | Description                                          |
|------------|-------------|------------------------------------------------------|
| `-port`    | 8080        | Server listening port                                 |
| `-root`    | .           | Root directory to serve                               |
| `-upload`  | true        | Enable file upload feature                            |
| `-user`    | ""          | Basic auth username (optional)                         |
| `-pass`    | ""          | Basic auth password (optional)                         |
| `-config`  | config.yml  | Path to config file (command line has higher priority)  |

**Priority**: Command line arguments > Config file > Default values

## API Endpoints

### GET /path/to/file
- Download file or display directory listing

### POST /path/to/directory
- Upload file to specified directory (requires `-upload` enabled)
- Form field: `file` (multipart/form-data)

### DELETE /path/to/file
- Delete file or folder (requires `-upload` enabled)

## Security Features

1. **Path Security**: Automatically sanitizes and validates paths to prevent directory traversal attacks
2. **Authentication**: Optional HTTP basic authentication
3. **File Size Limit**: Upload files limited to 32MB (configurable in code)
4. **Access Logging**: Logs all access requests

## Interface Features

- Modern, responsive design
- Light/Dark theme switching (auto-saves user preference)
- Chinese/English language switching (via URL parameter `?lang=zh` or `?lang=en`)
- File type icons
- Breadcrumb navigation
- Drag-and-drop file upload interface
- Real-time file statistics (folder count, file count, total size)
- All text adapted for different themes, ensuring clear visibility

## Screenshots

After starting, visit `http://localhost:8080` to see the beautiful file browsing interface.

## Tech Stack

- Golang standard library
- gopkg.in/yaml.v3 - YAML configuration file parsing
- Pure HTML/CSS/JavaScript (no external dependencies)
- HTTP/1.1

## License

MIT License

## Author

Created with Claude
