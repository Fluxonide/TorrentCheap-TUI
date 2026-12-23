package tui

import (
	"errors"
	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"net/url"
	"os/exec"
	"runtime"
	"torrentcheap-tui/internal/api"
)

var copyLink = clipboard.WriteAll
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
