package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx             context.Context
	themePreference string
}

// AppConfig represents the application configuration
type AppConfig struct {
	Theme string `json:"theme"`
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		themePreference: "light", // default theme
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// Load theme preference on startup
	a.loadThemePreference()
}

// getConfigPath returns the path to the application config file
func (a *App) getConfigPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "nootle-config.json" // fallback to current directory
	}

	configDir := filepath.Join(homeDir, ".nootle")
	os.MkdirAll(configDir, 0755) // create directory if it doesn't exist

	return filepath.Join(configDir, "config.json")
}

// loadThemePreference loads the theme preference from file
func (a *App) loadThemePreference() {
	configPath := a.getConfigPath()

	data, err := os.ReadFile(configPath)
	if err != nil {
		// File doesn't exist or can't be read, use default
		a.themePreference = "light"
		return
	}

	var config AppConfig
	err = json.Unmarshal(data, &config)
	if err != nil {
		// Invalid JSON, use default
		a.themePreference = "light"
		return
	}

	// Validate theme value
	if config.Theme == "light" || config.Theme == "dark" || config.Theme == "system" {
		a.themePreference = config.Theme
	} else {
		a.themePreference = "light"
	}
}

// saveThemePreference saves the theme preference to file
func (a *App) saveThemePreference() error {
	configPath := a.getConfigPath()

	config := AppConfig{
		Theme: a.themePreference,
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}

// GetTheme returns the current theme preference
func (a *App) GetTheme() string {
	return a.themePreference
}

// SetTheme sets the theme preference and saves it
func (a *App) SetTheme(theme string) error {
	// Validate theme value
	if theme != "light" && theme != "dark" && theme != "system" {
		return fmt.Errorf("invalid theme: %s. Must be 'light', 'dark', or 'system'", theme)
	}

	a.themePreference = theme
	return a.saveThemePreference()
}

// ToggleTheme toggles between light and dark themes
func (a *App) ToggleTheme() string {
	if a.themePreference == "light" {
		a.themePreference = "dark"
	} else {
		a.themePreference = "light"
	}

	a.saveThemePreference()
	return a.themePreference
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// Exit terminates the application
func (a *App) WindowClose() {
	// This will terminate the application
	runtime.Quit(a.ctx)
}

// Minimize minimizes the application
func (a *App) WindowMinimise() {
	runtime.WindowMinimise(a.ctx)
}

// Maximize maximizes the application
func (a *App) WindowMaximise() {
	runtime.WindowMaximise(a.ctx)
}

// Unmaximize unmaximizes the application
func (a *App) WindowUnmaximise() {
	runtime.WindowUnmaximise(a.ctx)
}

// IsMaximized returns whether or not the window is maximized
func (a *App) IsMaximized() bool {
	return runtime.WindowIsMaximised(a.ctx)
}

// Fullscreen toggles fullscreen mode
func (a *App) Fullscreen() {
	runtime.WindowFullscreen(a.ctx)
}

// get Fullscreen state
func (a *App) IsFullscreen() bool {
	return runtime.WindowIsFullscreen(a.ctx)
}

// SaveFileDialog opens a native save file dialog and returns the selected path
func (a *App) SaveFileDialog(filename string, pattern string) (string, error) {
	return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: filename,
		Filters: []runtime.FileFilter{
			{
				DisplayName: pattern + " Files",
				Pattern:     "*." + pattern,
			},
		},
	})
}

// WriteFile writes content to the specified path. Content can be base64.
// WriteFile writes content to the specified path. Content can be base64.
func (a *App) WriteFile(path string, content string, isBase64 bool) error {
	if isBase64 {
		// Remove header if present (e.g. "data:application/pdf;base64,")
		// Ideally frontend strips it, but we can check.
		// For now assume frontend sends raw base64 payload.
		data, err := base64.StdEncoding.DecodeString(content)
		if err != nil {
			return err
		}
		return os.WriteFile(path, data, 0644)
	}

	return os.WriteFile(path, []byte(content), 0644)
}

// SaveExportFile is a helper to save file directly
func (a *App) SaveExportFile(path string, content []byte) error {
	return os.WriteFile(path, content, 0644)
}
