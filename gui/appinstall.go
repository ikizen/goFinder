package gui

import (
	"os"
	"path/filepath"

	"github.com/egoist/mygo/ui"

	"gofinder/internal/appinstall"
)

const installTitle = "Copy to Applications"
const installUnquarantineTitle = "Copy to Applications and Remove Quarantine"

func (a *app) canInstall(path string) bool {
	home := a.sb.home
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	return appinstall.Eligible(path, home)
}

func (a *app) installItems(m *ui.Menu, path string) {
	for _, item := range []struct {
		title        string
		unquarantine bool
	}{
		{installTitle, false}, {installUnquarantineTitle, true},
	} {
		if m.Item(item.title).Chosen() {
			a.dropHot()
			a.installApp(path, item.unquarantine)
		}
	}
}

func (a *app) installApp(path string, unquarantine bool) {
	if !a.canInstall(path) {
		a.status = "Unable to install: not a local app bundle waiting to be installed"
		return
	}
	if a.installing[path] {
		return
	}
	if a.installing == nil {
		a.installing = make(map[string]bool)
	}
	a.installing[path] = true
	a.status = "Copying " + filepath.Base(path) + "…"
	a.async(func() {
		dst, err := a.sys.InstallApp(path, unquarantine)
		a.post(func() {
			delete(a.installing, path)
			if err != nil && dst != "" {
				a.status = "Copied to " + dst + "; " + err.Error()
			} else if err != nil {
				a.status = "Unable to install: " + err.Error()
			} else {
				a.status = "Copied to " + dst
			}
		})
	})
}
