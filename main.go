package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/lxn/walk"
	"github.com/lxn/win"
)

const (
	windowWidth   = 320
	buttonHeight  = 36
	buttonSpacing = 8
	windowMargin  = 15
	windowPadding = 50
	fontSize      = 12
	fontName      = "Segoe UI"
)

type LaunchOption struct {
	name string
	path string
	args []string
}

func main() {
	options, err := loadOptions("otter.txt")
	if err != nil {
		showError("You need to create otter.txt file for this app to function!\n%v", err)
		os.Exit(1)
	}

	if len(options) == 0 {
		showError("No valid launch options found in otter.txt!")
		os.Exit(1)
	}

	if len(options) == 1 {
		launch(options[0])
		os.Exit(0)
	}

	createWindow(options)
}

func createWindow(options []LaunchOption) {
	mainWindow, err := walk.NewMainWindow()
	if err != nil {
		showError("Failed to create window:\n%v", err)
		os.Exit(1)
	}

	mainWindow.SetTitle("otter.exe")
	windowHeight := int32(windowPadding + len(options)*buttonHeight + (len(options)-1)*buttonSpacing)

	layout := walk.NewVBoxLayout()
	layout.SetMargins(walk.Margins{HNear: windowMargin, VNear: windowMargin, HFar: windowMargin, VFar: windowMargin})
	layout.SetSpacing(buttonSpacing)
	mainWindow.SetLayout(layout)

	if icon, err := walk.NewIconFromResourceId(2); err == nil {
		mainWindow.SetIcon(icon)
	}

	font, _ := walk.NewFont(fontName, fontSize, 0)
	for _, opt := range options {
		option := opt
		btn, err := walk.NewPushButton(mainWindow)
		if err != nil {
			continue
		}

		btn.SetText(option.name)
		btn.SetMinMaxSize(walk.Size{Width: windowWidth - windowMargin*2, Height: buttonHeight},
			walk.Size{Width: 0, Height: buttonHeight})
		if font != nil {
			btn.SetFont(font)
		}

		btn.Clicked().Attach(func() {
			mainWindow.Close()
			launch(option)
		})
	}

	defaultStyle := win.GetWindowLong(mainWindow.Handle(), win.GWL_STYLE)
	newStyle := defaultStyle &^ win.WS_THICKFRAME &^ win.WS_MAXIMIZEBOX
	win.SetWindowLong(mainWindow.Handle(), win.GWL_STYLE, newStyle)

	xScreen := win.GetSystemMetrics(win.SM_CXSCREEN)
	yScreen := win.GetSystemMetrics(win.SM_CYSCREEN)
	win.SetWindowPos(
		mainWindow.Handle(),
		0,
		(xScreen-windowWidth)/2,
		(yScreen-windowHeight)/2,
		windowWidth,
		windowHeight,
		win.SWP_FRAMECHANGED,
	)
	win.ShowWindow(mainWindow.Handle(), win.SW_SHOW)

	mainWindow.Run()
}

func loadOptions(filename string) ([]LaunchOption, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var options []LaunchOption
	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		opt := parseLine(line)
		if opt.path != "" {
			options = append(options, opt)
		}
	}

	return options, nil
}

func parseLine(line string) LaunchOption {
	parts := strings.Split(line, "|")
	var name, path string
	var args []string

	switch len(parts) {
	case 1:
		path = strings.TrimSpace(parts[0])
		name = strings.TrimSuffix(filepath.Base(path), ".exe")
	default:
		name = strings.TrimSpace(parts[0])
		path = strings.TrimSpace(parts[1])
		for i := 2; i < len(parts); i++ {
			if arg := strings.TrimSpace(parts[i]); arg != "" {
				args = append(args, arg)
			}
		}
	}

	if path == "" {
		return LaunchOption{}
	}

	path = os.ExpandEnv(path)
	if !filepath.IsAbs(path) {
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
	}

	return LaunchOption{name, path, args}
}

func launch(opt LaunchOption) {
	if _, err := os.Stat(opt.path); os.IsNotExist(err) {
		showError("File not found:\n%s", opt.path)
		return
	}

	var cmd *exec.Cmd
	if len(opt.args) > 0 {
		cmd = exec.Command(opt.path, opt.args...)
	} else {
		cmd = exec.Command(opt.path)
	}

	if err := cmd.Start(); err != nil {
		showError("Failed to launch %s:\n%v", opt.name, err)
	}
}

func showError(format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	walk.MsgBox(nil, "Error", message, walk.MsgBoxIconError)
}
