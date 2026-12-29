package gui

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"gofinder/internal/keymap"
)

// actions lists every command, in the order the cheat sheet shows them.
// Actions with Hint show in the status bar when no modifier is held.
func actions() []keymap.Action {
	as := []keymap.Action{
		{ID: "cursor.up", Title: "Cursor Up", Group: "Browse"},
		{ID: "cursor.down", Title: "Cursor Down", Group: "Browse"},
		{ID: "open", Title: "Open / Enter", Group: "Browse"},
		{ID: "up", Title: "Parent Folder", Group: "Browse"},
		{ID: "back", Title: "Back", Group: "Browse"},
		{ID: "forward", Title: "Forward", Group: "Browse"},
		{ID: "refresh", Title: "Refresh", Group: "Browse"},
		{ID: "hidden", Title: "Show Hidden Files", Group: "Browse"},
		{ID: "sortmenu", Title: "Sort By…", Group: "Browse"},
		{ID: "addr", Title: "Go To (Type a Path)", Group: "Browse"},

		{ID: "go.start", Title: "Back to Start", Group: "Go", Hint: true},
		{ID: "go.home", Title: "Home", Group: "Go"},
		{ID: "go.desktop", Title: "Desktop", Group: "Go"},
		{ID: "go.downloads", Title: "Downloads", Group: "Go"},
		{ID: "go.documents", Title: "Documents", Group: "Go"},
		{ID: "go.apps", Title: "Applications", Group: "Go"},
		{ID: "fav.add", Title: "Favorite Current Folder", Group: "Go"},
		{ID: "fav.remove", Title: "Remove Current Folder from Favorites", Group: "Go"},

		{ID: "filter", Title: "Filter Current Folder", Group: "Select", Hint: true},
		{ID: "quicklook", Title: "Quick Look", Group: "Select", Hint: true},
		{ID: "select.all", Title: "Select All", Group: "Select"},
		{ID: "select.none", Title: "Deselect All", Group: "Select"},

		{ID: "copy", Title: "Copy", Group: "File", Hint: true},
		{ID: "copypath", Title: "Copy Path", Group: "File", Hint: true},
		{ID: "cut", Title: "Cut", Group: "File", Hint: true},
		{ID: "paste", Title: "Paste", Group: "File", Hint: true},
		{ID: "undo", Title: "Undo File Operation", Group: "File"},
		{ID: "newfolder", Title: "New Folder", Group: "File", Hint: true},
		{ID: "newfile", Title: "New File", Group: "File", Hint: true},
		{ID: "rename", Title: "Rename", Group: "File", Hint: true},
		{ID: "trash", Title: "Move to Trash", Group: "File", Hint: true},
		{ID: "reveal", Title: "Reveal in Finder", Group: "File"},
		{ID: "finder", Title: "Open with Finder", Group: "File"},
		{ID: "terminal", Title: "Open in Terminal", Group: "File"},
		{ID: "editor", Title: "Open in Editor", Group: "File"},
		{ID: "agent", Title: "Open the default Agent here", Group: "File", Hint: true},
		{ID: "settings", Title: "Settings…", Group: "File"},

		{ID: "ws.next", Title: "Next Workspace", Group: "Workspaces & Panes"},
		{ID: "ws.prev", Title: "Previous Workspace", Group: "Workspaces & Panes"},
		{ID: "pane.switch", Title: "Switch Pane", Group: "Workspaces & Panes"},

		{ID: "layout.dual", Title: "Side-by-Side Layout", Group: "Layout"},
		{ID: "layout.columns", Title: "Three-Column Layout (Parent/Current/Preview)", Group: "Layout"},
		{ID: "layout.rows", Title: "Top-and-Bottom Layout", Group: "Layout"},
		{ID: "gallery", Title: "Gallery View", Group: "Layout"},
		{ID: "preview", Title: "Inspector", Group: "Layout"},
		{ID: "sidebar", Title: "Show/Hide Sidebar", Group: "Layout"},
		{ID: "workspace", Title: "Workspaces…", Group: "Workspaces & Panes"},

		{ID: "shelf.add", Title: "Add Selected Items to Shelf", Group: "Shelf"},
		{ID: "shelf", Title: "Show/Hide Shelf", Group: "Shelf"},
		{ID: "shelf.copy", Title: "Copy Shelf to Current Folder", Group: "Shelf"},
		{ID: "shelf.move", Title: "Move Shelf to Current Folder", Group: "Shelf"},
		{ID: "shelf.clear", Title: "Clear Shelf", Group: "Shelf"},

		{ID: "help", Title: "Cheat Sheet", Group: "Help", Hint: true},
	}
	for i := 1; i <= 9; i++ {
		as = append(as, keymap.Action{ID: fmt.Sprintf("ws.%d", i), Title: fmt.Sprintf("Workspace %d", i), Group: "Workspaces & Panes"})
	}
	return as
}

// defaultKeys are the mode's built-in bindings: arrows by default, with
// optional Vim h/j/k/l. Up/Down stay native list keys, outside the keymap.
// keymap.json overrides bindings per action. The first key is shown in
// hints; sequences are limited to the double taps "c c", "n n", "s s".
func defaultKeys(vim bool) map[string][]string {
	m := map[string][]string{
		"cursor.up":   {},
		"cursor.down": {},
		"open":        {"Right", "Cmd+Down"},
		"up":          {"Left", "Cmd+Up"},
		"back":        {"Cmd+[", "Back"},
		"forward":     {"Cmd+]", "Forward"},
		"refresh":     {"Cmd+R"},
		"hidden":      {".", "Cmd+Shift+."},
		"sortmenu":    {","},
		"addr":        {"g", "Cmd+L"},

		"go.start":     {"`"},
		"go.home":      {"Cmd+Shift+H"},
		"go.desktop":   {"Cmd+Shift+D"},
		"go.downloads": {"Cmd+Alt+L"},
		"go.documents": {"Cmd+Shift+O"},
		"go.apps":      {"Cmd+Shift+A"},
		"fav.add":      {"s s"},
		"fav.remove":   {"Cmd+Ctrl+Backspace"},

		"filter":      {"f"},
		"quicklook":   {"Space"},
		"select.all":  {"Cmd+A"},
		"select.none": {"Escape"},

		"copy":      {"c", "Cmd+C"},
		"cut":       {"x", "Cmd+X"},
		"paste":     {"v", "Cmd+V"},
		"undo":      {"Cmd+Z"},
		"trash":     {"d", "Cmd+Backspace"},
		"rename":    {"Enter", "r"},
		"newfile":   {"n n", "Cmd+N"},
		"newfolder": {"n", "Cmd+Shift+N"},
		"copypath":  {"c c", "Cmd+Alt+C"},
		"reveal":    {"Cmd+Alt+R"},
		"terminal":  {"t", "Cmd+Alt+T"},
		"editor":    {"e"},
		"agent":     {"a", "Cmd+Alt+A"},
		"settings":  {"Cmd+,"},

		"ws.next":     {"]", "Cmd+Shift+]", "Ctrl+Tab"},
		"ws.prev":     {"[", "Cmd+Shift+[", "Ctrl+Shift+Tab"},
		"pane.switch": {"Tab"},

		"layout.dual":    {"Cmd+Alt+2"},
		"layout.columns": {"Cmd+Alt+3"},
		"layout.rows":    {"Cmd+Alt+4"},
		"gallery":        {"q", "Cmd+Alt+G"},
		"preview":        {"Cmd+Alt+P"},
		"sidebar":        {"Cmd+Ctrl+S"},
		"workspace":      {"w"},

		"shelf.add":   {"s", "Cmd+Alt+S"},
		"shelf":       {"Cmd+Alt+B"},
		"shelf.copy":  {"Cmd+Ctrl+V"},
		"shelf.move":  {"Cmd+Ctrl+M"},
		"shelf.clear": {},

		"help": {"Shift+/"},
	}
	for i := 1; i <= 9; i++ {
		m[fmt.Sprintf("ws.%d", i)] = []string{fmt.Sprint(i), fmt.Sprintf("Cmd+%d", i)}
	}
	if vim {
		m["cursor.up"] = []string{"k"}
		m["cursor.down"] = []string{"j"}
		m["up"] = append([]string{"h"}, m["up"]...)
		m["open"] = append([]string{"l"}, m["open"]...)
	}
	return m
}

// defaultMenu is the context menu when config.json does not list one;
// "-" is a separator.
var defaultMenu = []string{
	"open", "finder", "-",
	"copy", "cut", "paste", "-",
	"rename", "copypath", "newfile", "newfolder", "-",
	"@agents", "editor", "-",
	"fav.add", "shelf.add", "workspace", "-",
	"trash",
}

// menuTitles are shorter titles for menus and the toolbar; other actions
// show their own title.
var menuTitles = map[string]string{
	"open": "Open", "copypath": "Copy Path", "reveal": "Reveal in Finder", "shelf.add": "Add to Shelf",
	"workspace": "Workspaces…", "back": "‹ Back", "forward": "Forward ›",
	"up": "↑ Parent", "layout.dual": "Side-by-Side",
	"layout.columns": "Three Columns", "layout.rows": "Rows", "preview": "Inspector",
}

func (a *app) actionTitle(id string) string {
	if t, ok := menuTitles[id]; ok {
		return t
	}
	act, _ := a.km.Action(id)
	return act.Title
}

// cmdPrefix starts the action IDs of the user's shell commands.
const cmdPrefix = "cmd."

// buildKeymap makes the keymap from the built-in actions, the user's
// shell commands and their keys, and keymap.json at kmPath ("" for none).
// It returns keymap.json's contents, which recording keys updates, and
// what could not be applied, for the status bar and the cheat sheet.
func buildKeymap(cfg config, kmPath string) (*keymap.Keymap, map[string][]string, []string) {
	var warns []string
	file := map[string][]string{}
	if kmPath != "" {
		var err error
		if file, err = keymap.ReadOverrides(kmPath); err != nil {
			warns = append(warns, "Failed to read keymap.json, not applied: "+err.Error())
		}
	}
	km, w := keymapWithOverrides(cfg, file)
	return km, file, append(warns, w...)
}

// keymapWithOverrides also rebuilds a mode from the in-memory overrides,
// without racing a keymap.json write still running in the background.
func keymapWithOverrides(cfg config, file map[string][]string) (*keymap.Keymap, []string) {
	var warns []string
	acts := actions()
	cmdKeys := map[string][]string{}
	for _, cm := range cfg.Commands {
		id := cmdPrefix + cm.ID
		switch {
		case cm.ID == "" || cm.Command == "":
			warns = append(warns, fmt.Sprintf("config.json command “%s”: missing id or command, ignored", cm.Title))
			continue
		case slices.ContainsFunc(acts, func(x keymap.Action) bool { return x.ID == id }):
			warns = append(warns, fmt.Sprintf("config.json command id %q is a duplicate, ignored", cm.ID))
			continue
		}
		title := cm.Title
		if title == "" {
			title = cm.ID
		}
		acts = append(acts, keymap.Action{ID: id, Title: title, Group: "Custom Commands"})
		if len(cm.Keys) > 0 {
			cmdKeys[id] = cm.Keys
		}
	}
	km, err := keymap.New(acts, defaultKeys(cfg.VimKeys))
	if err != nil {
		panic(err) // the built-in table is wrong
	}
	for _, w := range km.Override(cmdKeys) {
		warns = append(warns, "config.json command shortcuts: "+w)
	}
	for _, w := range km.Override(file) {
		warns = append(warns, "keymap.json: "+w)
	}
	for _, list := range []struct {
		name string
		ids  []string
	}{{"contextMenu", cfg.ContextMenu}} {
		for _, id := range list.ids {
			if _, ok := km.Action(id); !ok && id != "-" && id != agentsItem {
				warns = append(warns, fmt.Sprintf("config.json %s: unknown action %q, ignored", list.name, id))
			}
		}
	}
	warns = append(warns, chromeWarnings(cfg, func(id string) bool { _, ok := km.Action(id); return ok })...)
	return km, warns
}

func (a *app) setVimKeys(vim bool) {
	a.cfg.VimKeys = vim
	a.recording, a.recEat, a.taps = "", false, keymap.Taps{}
	km, warns := keymapWithOverrides(a.cfg, a.kmFile)
	a.km = km
	a.applyMenu()
	a.status = "Switched to the arrow-key preset"
	if vim {
		a.status = "Vim keys enabled"
	}
	a.setWarnings(warns)
	a.saveConfig()
}

// keymapPath is keymap.json in the data folder.
func keymapPath(dataDir string) string {
	if dataDir == "" {
		return ""
	}
	return filepath.Join(dataDir, "keymap.json")
}

// chordOf is the chord of a key pressed, false for keys the keymap has no
// name for (modifiers alone among them).
func chordOf(mods ui.Modifiers, k ui.Key) (keymap.Chord, bool) {
	for name, uk := range uiKeys {
		if uk == k {
			return keymap.Chord{Mods: fromUIMods(mods), Key: name}, true
		}
	}
	return keymap.Chord{}, false
}

// setKeys gives action id the keys (none to unbind), or its built-in
// keys when reset, and saves keymap.json. Actions that lose a key to it
// are saved too, so the file says what the app does.
func (a *app) setKeys(id string, keys []string, reset bool) {
	before := map[string][]string{}
	for _, act := range a.km.Actions() {
		before[act.ID] = a.specs(act.ID)
	}
	if reset {
		keys = a.km.Defaults(id)
		for _, cm := range a.cfg.Commands {
			if cmdPrefix+cm.ID == id {
				keys = cm.Keys
			}
		}
	}
	if keys == nil {
		keys = []string{}
	}
	warns := a.km.Override(map[string][]string{id: keys})
	for _, act := range a.km.Actions() {
		if now := a.specs(act.ID); act.ID != id && !slices.Equal(now, before[act.ID]) {
			a.kmFile[act.ID] = now
		}
	}
	if reset {
		delete(a.kmFile, id)
	} else {
		a.kmFile[id] = keys
	}
	a.applyMenu() // the menu shows the new keys
	a.status = "Shortcuts updated"
	if len(warns) > 0 {
		a.status += ": " + strings.Join(warns, "; ")
	}
	if a.kmPath == "" {
		return
	}
	p, m := a.kmPath, map[string][]string{}
	for k, v := range a.kmFile {
		m[k] = slices.Clone(v)
	}
	a.async(func() {
		if err := keymap.WriteOverrides(p, m); err != nil {
			a.post(func() { a.status = "Unable to save keymap.json: " + err.Error() })
		}
	})
}

// specs is an action's keys as keymap.json writes them.
func (a *app) specs(id string) []string {
	out := []string{}
	for _, ch := range a.km.KeysFor(id) {
		out = append(out, ch.Spec())
	}
	return out
}

// uiKeys maps keymap key names to MyGo keys.
var uiKeys = func() map[string]ui.Key {
	m := map[string]ui.Key{
		"Up": ui.KeyUp, "Down": ui.KeyDown, "Left": ui.KeyLeft, "Right": ui.KeyRight,
		"Home": ui.KeyHome, "End": ui.KeyEnd, "PageUp": ui.KeyPageUp, "PageDown": ui.KeyPageDown,
		"Enter": ui.KeyEnter, "Escape": ui.KeyEscape, "Tab": ui.KeyTab, "Space": ui.KeySpace,
		"Backspace": ui.KeyBackspace, "ForwardDelete": ui.KeyDelete,
		".": ui.KeyPeriod, ",": ui.KeyComma, "/": ui.KeySlash, "[": ui.KeyBracketLeft,
		"]": ui.KeyBracketRight, "-": ui.KeyMinus, "=": ui.KeyEqual, ";": ui.KeySemicolon,
		"'": ui.KeyQuote, "`": ui.KeyBackquote, "\\": ui.KeyBackslash,
		"F1": ui.KeyF1, "F2": ui.KeyF2, "F3": ui.KeyF3, "F4": ui.KeyF4, "F5": ui.KeyF5,
		"F6": ui.KeyF6, "F7": ui.KeyF7, "F8": ui.KeyF8, "F9": ui.KeyF9, "F10": ui.KeyF10,
		"F11": ui.KeyF11, "F12": ui.KeyF12,
		// The side buttons of a mouse and the swipes of a trackpad.
		"Back": ui.KeyBack, "Forward": ui.KeyForward,
	}
	letters := []ui.Key{ui.KeyA, ui.KeyB, ui.KeyC, ui.KeyD, ui.KeyE, ui.KeyF, ui.KeyG, ui.KeyH,
		ui.KeyI, ui.KeyJ, ui.KeyK, ui.KeyL, ui.KeyM, ui.KeyN, ui.KeyO, ui.KeyP, ui.KeyQ, ui.KeyR,
		ui.KeyS, ui.KeyT, ui.KeyU, ui.KeyV, ui.KeyW, ui.KeyX, ui.KeyY, ui.KeyZ}
	for i, k := range letters {
		m[string(rune('A'+i))] = k
	}
	digits := []ui.Key{ui.Key0, ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6, ui.Key7, ui.Key8, ui.Key9}
	for i, k := range digits {
		m[string(rune('0'+i))] = k
	}
	return m
}()

func toUIMods(m keymap.Mods) ui.Modifiers {
	var out ui.Modifiers
	if m&keymap.Shift != 0 {
		out |= ui.Shift
	}
	if m&keymap.Ctrl != 0 {
		out |= ui.Ctrl
	}
	if m&keymap.Alt != 0 {
		out |= ui.Alt
	}
	if m&keymap.Cmd != 0 {
		out |= ui.Cmd
	}
	return out
}

func fromUIMods(m ui.Modifiers) keymap.Mods {
	var out keymap.Mods
	if m&ui.Shift != 0 {
		out |= keymap.Shift
	}
	if m&ui.Ctrl != 0 {
		out |= keymap.Ctrl
	}
	if m&ui.Alt != 0 {
		out |= keymap.Alt
	}
	if m&ui.Cmd != 0 {
		out |= keymap.Cmd
	}
	return out
}

// menuItem puts an action's first key on a context-menu item; a double
// tap cannot be one, so the next key shows instead.
func (a *app) menuItem(m *ui.Menu, id, title string) *ui.MenuItem {
	it := m.Item(title)
	// The action's first key, as the status bar shows it: a single key
	// before its ⌘ one. A key alone (lower case, as the user asked,
	// 2026-11-12: a Shortcut would show "C") and a double tap ("c c") are
	// the item's trailing text, at the end as the shortcuts are.
	if keys := a.km.KeysFor(id); len(keys) > 0 {
		ch := keys[0]
		if k, ok := uiKeys[ch.Key]; ok && !ch.Double && ch.Mods != 0 {
			it.Shortcut(toUIMods(ch.Mods), k)
		} else {
			it.Trailing(ch.String())
		}
	}
	return it
}
