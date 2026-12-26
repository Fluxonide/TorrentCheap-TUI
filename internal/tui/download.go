package tui

import (
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"torrentcheap-tui/internal/api"
)

var copyLink = writeClipboard

func osc52Sequence(text string) string {
	seq := fmt.Sprintf("\x1b]52;c;%s\a", base64.StdEncoding.EncodeToString([]byte(text)))
	if os.Getenv("TMUX") != "" {
		return "\x1bPtmux;\x1b" + seq + "\x1b\\"
	}
	return seq
}

func writeClipboard(text string) error {
	if fi, err := os.Stdout.Stat(); err == nil && (fi.Mode()&os.ModeCharDevice) != 0 {
		if _, err := os.Stdout.WriteString(osc52Sequence(text)); err == nil {
			return nil
		}
	}
	return clipboard.WriteAll(text)
}
var openBrowser = func(link string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", link)
	case "windows":
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", link)
	default:
		cmd = exec.Command("xdg-open", link)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

func (m model) download(f api.Row, browser bool) tea.Cmd {
	return m.withSession(func(token string) reply {
		link, e := api.DownloadLink(token, f)
		if e != nil {
			return reply{err: e}
		}
		u, err := url.Parse(link)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" {
			return reply{err: errors.New("Invalid download URL")}
		}
		if browser {
			if openBrowser(link) != nil {
				if !f.File {
					return reply{err: errors.New("Set a default browser and retry [d]")}
				}
				return reply{err: errors.New("Browser unavailable • use c to copy link")}
			}
			return reply{note: "Download sent to browser"}
		}
		if copyLink(link) != nil {
			return reply{err: errors.New("Clipboard unavailable • install wl-clipboard or xclip")}
		}
		return reply{note: "Download link copied"}
	})
}
