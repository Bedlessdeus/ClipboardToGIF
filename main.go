package main

import (
	_ "embed"
	"runtime"

	systray "github.com/getlantern/systray"
)

//go:embed assets/icon.ico
var windowsTrayIcon []byte

//go:embed assets/icon.png
var otherTrayIcon []byte

func main() {
	systray.Run(onReady, onExit)
}

func onReady() {
	trayIcon := otherTrayIcon
	if runtime.GOOS == "windows" {
		trayIcon = windowsTrayIcon
	}
	systray.SetIcon(trayIcon)
	systray.SetTitle("Clipboard To GIF")
	systray.SetTooltip("Convert clipboard contents to GIF")
	mConvert := systray.AddMenuItem("Convert", "Convert clipboard contents to GIF")
	mQuit := systray.AddMenuItem("Quit", "Close Clipboard To GIF")

	go func() {
		for {
			select {
			case <-mConvert.ClickedCh:
				convertClipboard()
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func onExit() {
}
