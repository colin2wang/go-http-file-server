package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

var (
	port            = flag.Int("port", 0, "Server port")
	rootDir         = flag.String("root", "", "Root directory to serve")
	upload          = flag.Bool("upload", false, "Enable file upload")
	authUser        = flag.String("user", "", "Basic auth username (optional)")
	authPass        = flag.String("pass", "", "Basic auth password (optional)")
	showHiddenFiles = flag.Bool("show-hidden", false, "Show hidden files and folders")
	configFile      = flag.String("config", "config.yml", "Path to config file")
)

// Config represents the YAML configuration structure
type Config struct {
	Port            int    `yaml:"port"`
	RootDir         string `yaml:"root"`
	Upload          bool   `yaml:"upload"`
	AuthUser        string `yaml:"user"`
	AuthPass        string `yaml:"pass"`
	ShowHiddenFiles bool   `yaml:"show-hidden"`
}

// Default config values
const (
	DefaultPort    = 8080
	DefaultRootDir = "."
)

// loadConfig loads configuration from YAML file
func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		// If file doesn't exist, return nil without error
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &config, nil
}

// mergeConfig merges config with command line args, command line has priority
func mergeConfig(config *Config, port *int, rootDir *string, upload *bool, authUser *string, authPass *string, showHiddenFiles *bool) (int, string, bool, string, string, bool) {
	resultPort := DefaultPort
	resultRootDir := DefaultRootDir
	resultUpload := true
	resultAuthUser := ""
	resultAuthPass := ""
	resultShowHiddenFiles := false

	// Start with config values
	if config != nil {
		if config.Port > 0 {
			resultPort = config.Port
		}
		if config.RootDir != "" {
			resultRootDir = config.RootDir
		}
		resultUpload = config.Upload
		resultAuthUser = config.AuthUser
		resultAuthPass = config.AuthPass
		resultShowHiddenFiles = config.ShowHiddenFiles
	}

	// Override with command line arguments if set
	if *port > 0 {
		resultPort = *port
	}
	if *rootDir != "" {
		resultRootDir = *rootDir
	}
	if *authUser != "" {
		resultAuthUser = *authUser
	}
	if *authPass != "" {
		resultAuthPass = *authPass
	}
	// For boolean, check if flag was explicitly set
	if flag.Lookup("upload").Value.String() != "false" {
		resultUpload = *upload
	}
	if flag.Lookup("show-hidden").Value.String() != "false" {
		resultShowHiddenFiles = *showHiddenFiles
	}

	return resultPort, resultRootDir, resultUpload, resultAuthUser, resultAuthPass, resultShowHiddenFiles
}

func main() {
	flag.Parse()

	// Load config from file
	config, err := loadConfig(*configFile)
	if err != nil {
		log.Printf("Warning: Failed to load config file: %v", err)
	}

	// Merge config with command line arguments
	portVal, rootDirVal, uploadVal, authUserVal, authPassVal, showHiddenVal := mergeConfig(config, port, rootDir, upload, authUser, authPass, showHiddenFiles)

	// 确保根目录存在
	absRoot, err := filepath.Abs(rootDirVal)
	if err != nil {
		log.Fatalf("Invalid root directory: %v", err)
	}

	if _, err := os.Stat(absRoot); os.IsNotExist(err) {
		log.Fatalf("Root directory does not exist: %s", absRoot)
	}

	server := &FileServer{
		RootDir:         absRoot,
		EnableUpload:    uploadVal,
		AuthUser:        authUserVal,
		AuthPass:        authPassVal,
		ShowHiddenFiles: showHiddenVal,
	}

	http.HandleFunc("/", server.handler)

	addr := fmt.Sprintf(":%d", portVal)
	fmt.Printf("╔═══════════════════════════════════════════════════════════╗\n")
	fmt.Printf("║        HTTP File Server (Golang)                          ║\n")
	fmt.Printf("╠═══════════════════════════════════════════════════════════╣\n")
	fmt.Printf("║  Server Address: http://localhost%s                   ║\n", addr)
	fmt.Printf("║  Root Directory: %-40s ║\n", truncate(absRoot, 40))
	fmt.Printf("║  Upload Enabled: %-40v ║\n", uploadVal)
	if authUserVal != "" {
		fmt.Printf("║  Authentication: Enabled (user: %s)%-19s ║\n", truncate(authUserVal, 10), "")
	} else {
		fmt.Printf("║  Authentication: Disabled                                 ║\n")
	}
	fmt.Printf("╚═══════════════════════════════════════════════════════════╝\n\n")
	fmt.Println("Press Ctrl+C to stop the server")

	log.Fatal(http.ListenAndServe(addr, nil))
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
