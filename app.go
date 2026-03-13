package main

import (
	"context"
	"fmt"
	"sync"

	"golang.design/x/clipboard"
)

// App struct
type App struct {
	ctx            context.Context
	clipboardHistory []string
	clipboardMu    sync.RWMutex
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		clipboardHistory: make([]string, 0),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods. Add any init logic here.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// Your startup logic runs here, e.g.:
	// - load config, init DB, start background tasks, etc.
	err := clipboard.Init()
	if err != nil {
		panic(err)
	}

	// Start clipboard watcher; stores each new text in clipboardHistory
	go a.watchClipboard(ctx)
}

// watchClipboard runs in a goroutine and appends new clipboard text to clipboardHistory.
func (a *App) watchClipboard(ctx context.Context) {
	ch := clipboard.Watch(ctx, clipboard.FmtText)
	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-ch:
			if !ok {
				return
			}
			text := string(data)
			if text == "" {
				continue
			}
			a.clipboardMu.Lock()
			a.clipboardHistory = append(a.clipboardHistory, text)
			a.clipboardMu.Unlock()
		}
	}
}

// ClipboardHistory returns a copy of the clipboard history slice.
func (a *App) ClipboardHistory() []string {
	a.clipboardMu.RLock()
	defer a.clipboardMu.RUnlock()
	out := make([]string, len(a.clipboardHistory))
	copy(out, a.clipboardHistory)
	return out
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func (a *App) CreateSmarth() string {
	return fmt.Sprintf("Smarth creating the wails app")
}
