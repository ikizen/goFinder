package gui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"gofinder/internal/fsops"
	"gofinder/internal/shelf"
	"gofinder/internal/vfs"
	"gofinder/internal/workspace"
)

// ---- Shelf ----

// shelfState is the shelf on the right: paths set aside to copy or move
// into another folder later. It is saved to shelf.json.
type shelfState struct {
	show  bool
	items []string
	file  string // shelf.json; "" saves nothing
}

func (a *app) loadShelf() {
	f := a.sh.file
	if f == "" {
		return
	}
	a.async(func() {
		items, err := shelf.File{Path: f}.Load()
		items = shelf.Existing(items) // drop what was deleted meanwhile
		a.post(func() {
			if err != nil {
				a.status = "Unable to read the shelf: " + err.Error()
				return
			}
			a.sh.items, _ = shelf.Add(items, a.sh.items...)
		})
	})
}

func (a *app) saveShelf() {
	if a.sh.file == "" {
		return
	}
	f, items := a.sh.file, slices.Clone(a.sh.items)
	a.async(func() {
		if err := (shelf.File{Path: f}).Save(items); err != nil {
			a.post(func() { a.status = "Unable to save the shelf: " + err.Error() })
		}
	})
}

// shelve puts paths on the shelf and shows it.
func (a *app) shelve(ps []string) {
	var ok []string
	for _, p := range ps {
		if !vfs.InZip(p) {
			ok = append(ok, p)
		}
	}
	if len(ok) == 0 {
		if len(ps) > 0 {
			a.status = "Items inside an archive can't be added to the shelf"
		}
		return
	}
	var n int
	a.sh.items, n = shelf.Add(a.sh.items, ok...)
	a.sh.show = true
	a.status = fmt.Sprintf("Added %d items to the shelf, %d in total", n, len(a.sh.items))
	if n > 0 {
		a.saveShelf()
	}
}

func (a *app) unshelve(ps ...string) {
	var n int
	if a.sh.items, n = shelf.Remove(a.sh.items, ps...); n > 0 {
		a.saveShelf()
	}
}

// shelfTo copies or moves everything on the shelf into the tab's folder.
// Moved items leave the shelf; copied ones stay for the next folder.
func (a *app) shelfTo(ts *tabState, move bool) {
	if len(a.sh.items) == 0 {
		a.status = "The shelf is empty"
		return
	}
	if a.readOnly(ts) {
		return
	}
	srcs, dst := slices.Clone(a.sh.items), ts.t.Dir
	if !a.beginFileOp() {
		return
	}
	ing, past := copyMoveVerb(move)
	a.status = fmt.Sprintf("%s %d shelf items here…", ing, len(srcs))
	a.async(func() {
		before := sourceInfo(srcs)
		var out []string
		var err error
		if move {
			out, err = fsops.Move(srcs, dst, nil)
		} else {
			out, err = fsops.Copy(srcs, dst, nil)
		}
		step := transfers(srcs, out, before, move)
		var gone []string
		if move {
			left := shelf.Existing(srcs)
			for _, s := range srcs {
				if !slices.Contains(left, s) {
					gone = append(gone, s)
				}
			}
		}
		a.post(func() {
			if err != nil {
				a.status = ing + " failed: " + err.Error()
			} else {
				a.status = fmt.Sprintf("%s %d items from the shelf", past, len(out))
			}
			a.finishFileOp(step)
			a.unshelve(gone...)
			if len(out) > 0 && ts.t.Dir == dst {
				ts.t.Focus = filepath.Base(out[len(out)-1])
			}
			a.reloadVisible()
		})
	})
}

func (a *app) shelfView(c *ui.Context) {
	t := c.Theme()
	col := ui.Column(c.Key("shelf")).Width(220).Gap(px("space-1.5")).Padding(px("space-1.5")).
		Radius(px("radius-menu")).Background(tok(c, "surface-100"))
	// Files dragged here, from Finder or the lists, join the shelf; they
	// stay where they are.
	opts := transfer.DropOptions{Formats: []transfer.Format{transfer.FileList}, Operations: transfer.Copy}
	if _, over := ui.DataDragOver(col, opts); over {
		col.Border(borderW, t.Accent)
	}
	if d, ok := ui.DropData(col, opts); ok {
		if files, _ := d.Data.Files(); len(files) > 0 {
			a.shelve(files)
		}
	}
	if files := col.DroppedFiles(); files != nil {
		a.shelve(files)
	}
	defer func() { a.dbg(c, col, "shelf") }()
	col.Children(func() {
		ui.Text(c, fmt.Sprintf("Shelf (%d)", len(a.sh.items))).Bold()
		empty := len(a.sh.items) == 0
		// The three buttons share the row and may shrink: no overflow.
		ui.Row(c).Gap(4).Children(func() {
			if faceButton(c.Key("shc"), "Copy Here", "ink", empty).Padding(0, px("space-1")).Grow(1).Shrink(1).MinWidth(0).Tooltip(a.keyTip("shelf.copy", "Copy to Current Folder")).Clicked() {
				a.run("shelf.copy")
			}
			if faceButton(c.Key("shm"), "Move Here", "ink", empty).Padding(0, px("space-1")).Grow(1).Shrink(1).MinWidth(0).Tooltip(a.keyTip("shelf.move", "Move to Current Folder")).Clicked() {
				a.run("shelf.move")
			}
			if faceButton(c.Key("shx"), "Clear", "ink", empty).Padding(0, px("space-1")).Grow(1).Shrink(1).MinWidth(0).Clicked() {
				a.run("shelf.clear")
			}
		})
		if empty {
			uiCaption(c, a.keyTip("shelf.add", "Add selected items")+", or drag files here from Finder", "muted")
			return
		}
		ui.Scroll(c).Grow(1).Children(func() {
			for _, p := range a.sh.items {
				ui.Row(c.Key("sh:" + p)).Gap(4).AlignItems(ui.Center).Children(func() {
					ui.Text(c, midTrunc(filepath.Base(p), 20)).SingleLine().Grow(1).Shrink(1).MinWidth(0).Tooltip(p)
					if ui.Button(c.Key("x"), "×").Tooltip("Remove from Shelf").Clicked() {
						a.unshelve(p)
					}
				}).ContextMenu(func(m *ui.Menu) {
					if m.Item("Reveal in Finder").Chosen() {
						a.sys.Reveal(p)
					}
					if m.Item("Remove from Shelf").Chosen() {
						a.unshelve(p)
					}
				})
			}
		})
	})
}

// keyTip is "title ⌘⌥S", with the action's first key when it has one.
func (a *app) keyTip(id, title string) string {
	if keys := a.km.KeysFor(id); len(keys) > 0 {
		return keys[0].String() + " " + title
	}
	return title
}

// ---- Workspaces ----

var layoutNames = map[int]string{layoutDual: "dual", layoutColumns: "columns", layoutRows: "rows"}

// layoutOf is the layout a saved name stands for. The single list of
// before is now one pane in three columns.
func layoutOf(name string) int {
	for l, n := range layoutNames {
		if n == name {
			return l
		}
	}
	return layoutColumns // "single", and names unknown
}

// snapshot is the arrangement on screen.
func (a *app) snapshot() workspace.State {
	s := workspace.State{
		Layout: layoutNames[a.layout], Active: a.active,
		ShowPreview: a.showPreview, ShowShelf: a.sh.show,
	}
	for _, p := range a.panes {
		ts := p.ts
		s.Panes = append(s.Panes, workspace.Pane{Tabs: []workspace.Tab{{Dir: ts.t.Dir, Sort: ts.sort.Column, Desc: ts.sort.Descending}}})
	}
	return s
}

// fixDirs replaces folders that are gone with their nearest existing
// parent. It stats: call it off the main thread.
func fixDirs(s *workspace.State) {
	for pi := range s.Panes {
		for ti := range s.Panes[pi].Tabs {
			d := s.Panes[pi].Tabs[ti].Dir
			for {
				if e, err := vfs.Stat(d); err == nil && e.IsDir {
					break
				}
				parent := filepath.Dir(d)
				if parent == d {
					break
				}
				d = parent
			}
			s.Panes[pi].Tabs[ti].Dir = d
		}
	}
}

// applyState arranges the window as s says. It does not read the
// folders: loadAll does.
func (a *app) applyState(s workspace.State) {
	if !s.Valid() {
		return
	}
	for _, p := range a.panes {
		if p.ts.stop != nil {
			p.ts.stop()
		}
	}
	hidden := a.cfg.ShowHidden
	for i := range a.panes {
		// Files of the days of tabs keep the pane's current one.
		wp := s.Panes[min(i, len(s.Panes)-1)]
		wt := wp.Tabs[wp.Cur]
		ts := newTabState(wt.Dir, hidden)
		if _, ok := sortKeys[wt.Sort]; ok {
			ts.sort = ui.SortOrder{Column: wt.Sort, Descending: wt.Desc}
			ts.t.SetSort(sortKeys[wt.Sort], wt.Desc)
		}
		a.panes[i] = &paneState{ts: ts}
	}
	a.layout = layoutOf(s.Layout)
	a.rememberLayout()
	a.active = s.Active
	if a.active >= a.visiblePanes() {
		a.active = 0
	}
	a.showPreview, a.sh.show = s.ShowPreview, s.ShowShelf
	a.filterOn = false
	a.wantFocus = true
}

func (a *app) loadAll() {
	for _, p := range a.panes {
		a.load(p.ts)
	}
}

func (a *app) wsPath(name string) string {
	return workspace.Path(filepath.Join(a.dataDir, "workspaces"), name)
}

// workspaceDialog shows the saved workspaces (wsList), the one on screen
// chosen.
func (a *app) workspaceDialog() {
	a.openDialog(dlgWorkspace, nil, "", "")
	a.wsPick = a.wsCur
	if a.wsPick == "" && len(a.wsList) > 0 {
		a.wsPick = a.wsList[0]
	}
}

// workspaceRenameDialog asks for workspace name's new name.
func (a *app) workspaceRenameDialog(name string) {
	a.openDialog(dlgWsRename, nil, name, name)
}

// renameWorkspace renames workspace old to name, keeping its place in
// the order; the default and the one on screen follow it.
func (a *app) renameWorkspace(old, name string) {
	name = workspace.CleanName(name)
	if name == "" || old == "" || a.dataDir == "" {
		a.status = "Enter a workspace name"
		return
	}
	if name == old {
		return
	}
	from, to := a.wsPath(old), a.wsPath(name)
	order := slices.Clone(a.wsList)
	a.async(func() {
		var err error
		if _, e := os.Stat(to); e == nil && !strings.EqualFold(old, name) {
			err = fmt.Errorf("A workspace named “%s” already exists", name)
		} else {
			err = os.Rename(from, to)
		}
		a.post(func() {
			if err != nil {
				a.status = "Unable to rename the workspace: " + err.Error()
				return
			}
			if i := slices.Index(order, old); i >= 0 {
				order[i] = name
			}
			a.cfg.Workspaces = order
			if a.cfg.DefaultWorkspace == old {
				a.cfg.DefaultWorkspace = name
			}
			if a.wsCur == old {
				a.wsCur = name
			}
			if a.wsPick == old {
				a.wsPick = name
			}
			a.wsList = order
			a.saveConfig()
			a.status = "Renamed workspace “" + old + "” to “" + name + "”"
			a.listWorkspaces()
		})
	})
}

// deleteWorkspace moves workspace name's file to the Trash. The default
// workspace cannot be deleted, only renamed.
func (a *app) deleteWorkspace(name string) {
	if name == "" || a.dataDir == "" {
		return
	}
	if name == a.cfg.DefaultWorkspace {
		a.status = "The default workspace “" + name + "” can't be deleted, only renamed"
		return
	}
	p := a.wsPath(name)
	a.async(func() {
		err := a.sys.Trash(p)
		a.post(func() {
			if err != nil {
				a.status = "Unable to delete the workspace: " + err.Error()
				return
			}
			a.cfg.Workspaces = slices.DeleteFunc(slices.Clone(a.cfg.Workspaces), func(n string) bool { return n == name })
			a.wsList = slices.DeleteFunc(slices.Clone(a.wsList), func(n string) bool { return n == name })
			if a.wsCur == name {
				a.wsCur = ""
			}
			if a.wsPick == name {
				a.wsPick = ""
				if len(a.wsList) > 0 {
					a.wsPick = a.wsList[0]
				}
			}
			a.saveConfig()
			a.status = "Deleted workspace “" + name + "” (moved to the Trash)"
			a.listWorkspaces()
		})
	})
}

// workspaceMenu is a workspace's menu: rename, and delete unless it is
// the default.
func (a *app) workspaceMenu(m *ui.Menu, name string) {
	if m.Item("Rename…").Chosen() {
		a.workspaceRenameDialog(name)
	}
	del := m.Item("Delete").Disabled(name == a.cfg.DefaultWorkspace)
	if name == a.cfg.DefaultWorkspace {
		del.Tooltip("The default workspace can't be deleted, only renamed")
	}
	if del.Chosen() {
		a.deleteWorkspace(name)
	}
}

// listWorkspaces reads the saved workspaces' names off the main thread,
// in config.json's order. At the first launch it makes the three that
// show what workspaces do (seedWorkspaces).
func (a *app) listWorkspaces() {
	if a.dataDir == "" {
		return
	}
	dir := filepath.Join(a.dataDir, "workspaces")
	seed, home := !a.cfg.WorkspacesSeeded, a.sb.home
	migrate := a.cfg.WorkspacesSeeded && a.cfg.DefaultWorkspace == ""
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	order := slices.Clone(a.cfg.Workspaces)
	a.async(func() {
		var made []string
		var renamed map[string]string
		if seed && home != "" {
			made = seedWorkspaces(dir, home, demoWorkspaces)
		}
		if migrate && home != "" {
			renamed = migrateDemoNames(dir)
			seedWorkspaces(dir, home, demoWorkspaces[:1]) // the default, if it was gone
		}
		names := workspace.List(dir)
		a.post(func() {
			switch {
			case seed:
				a.cfg.WorkspacesSeeded = true
				a.cfg.DefaultWorkspace = demoWorkspaces[0].name
				a.cfg.Workspaces = append(made, slices.DeleteFunc(slices.Clone(a.cfg.Workspaces), func(n string) bool { return slices.Contains(made, n) })...)
			case migrate:
				def := demoWorkspaces[0].name
				a.cfg.DefaultWorkspace = def
				for i, n := range a.cfg.Workspaces {
					if r, ok := renamed[n]; ok {
						a.cfg.Workspaces[i] = r
					}
				}
				if !slices.Contains(a.cfg.Workspaces, def) {
					a.cfg.Workspaces = append([]string{def}, a.cfg.Workspaces...)
				}
				if r, ok := renamed[a.wsCur]; ok {
					a.wsCur = r
				}
			}
			if seed || migrate {
				order = slices.Clone(a.cfg.Workspaces)
				a.saveConfig()
			}
			a.wsList = orderWorkspaces(names, order)
		})
	})
}

// demoWorkspaces are the workspaces of the first launch, as the user set
// them (2026-11-12): the default one, home in three columns; Downloads
// side by side; Documents one above the other. The first is the default
// workspace, which cannot be deleted.
var demoWorkspaces = []struct{ name, layout, sub string }{
	{"Default workspace", "columns", ""},
	{"Downloads", "dual", "Downloads"},
	{"Documents", "rows", "Documents"},
}

// oldDemoNames are the demo workspaces' names of 0.18.4, and their new
// ones.
var oldDemoNames = []struct{ old, new string }{{"Home", "Default workspace"}, {"Download", "Downloads"}, {"Documents", "Documents"}}

// migrateDemoNames renames the demo workspaces of 0.18.4 in dir to their
// Chinese names, where the new name is free, and returns old → new.
func migrateDemoNames(dir string) map[string]string {
	out := map[string]string{}
	for _, d := range oldDemoNames {
		from, to := workspace.Path(dir, d.old), workspace.Path(dir, d.new)
		if _, err := os.Stat(to); err == nil {
			continue
		}
		if os.Rename(from, to) == nil {
			out[d.old] = d.new
		}
	}
	return out
}

// seedWorkspaces writes demos into dir, leaving any of the same name
// alone, and returns their names.
func seedWorkspaces(dir, home string, demos []struct{ name, layout, sub string }) []string {
	var names []string
	for _, d := range demos {
		names = append(names, d.name)
		p := workspace.Path(dir, d.name)
		if _, err := os.Stat(p); err == nil {
			continue
		}
		tab := workspace.Tab{Dir: filepath.Join(home, d.sub)}
		s := workspace.State{Layout: d.layout, Panes: []workspace.Pane{{Tabs: []workspace.Tab{tab}}, {Tabs: []workspace.Tab{tab}}}}
		workspace.Write(p, s)
	}
	return names
}

// orderWorkspaces is names in order's order, the rest after by name.
func orderWorkspaces(names, order []string) []string {
	var out []string
	for _, n := range order {
		if slices.Contains(names, n) && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	for _, n := range names {
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// saveWorkspace saves the screen as workspace name, which becomes the
// one on screen.
func (a *app) saveWorkspace(name string) {
	name = workspace.CleanName(name)
	if name == "" || a.dataDir == "" {
		a.status = "Enter a workspace name"
		return
	}
	p, s := a.wsPath(name), a.snapshot()
	a.async(func() {
		err := workspace.Write(p, s)
		a.post(func() {
			if err != nil {
				a.status = "Unable to save the workspace: " + err.Error()
				return
			}
			a.wsCur = name
			a.status = "Saved workspace “" + name + "”"
			if !slices.Contains(a.cfg.Workspaces, name) {
				a.cfg.Workspaces = append(a.cfg.Workspaces, name) // a new one comes last
				a.saveConfig()
			}
			a.listWorkspaces()
		})
	})
}

// workspaceAt switches to the n-th saved workspace (1–9).
func (a *app) workspaceAt(n int) {
	if n > len(a.wsList) {
		a.status = fmt.Sprintf("No workspace %d: %s", n, a.keyTip("workspace", "Save the current layout"))
		return
	}
	a.switchWorkspace(a.wsList[n-1])
}

// stepWorkspace switches to the next (d 1) or previous (d -1) saved
// workspace, round the list; from none, to the first or the last.
func (a *app) stepWorkspace(d int) {
	n := len(a.wsList)
	if n == 0 {
		a.status = "No workspaces yet: " + a.keyTip("workspace", "Save the current layout")
		return
	}
	i := slices.Index(a.wsList, a.wsCur)
	switch {
	case i >= 0:
		i = (i + d + n) % n
	case d > 0:
		i = 0
	default:
		i = n - 1
	}
	a.switchWorkspace(a.wsList[i])
}

// switchWorkspace shows workspace name as saved. Leaving the current
// workspace never overwrites it; changing a saved workspace requires
// saving over it explicitly.
func (a *app) switchWorkspace(name string) {
	if name == "" || a.dataDir == "" || a.wsBusy {
		return
	}
	p := a.wsPath(name)
	a.wsBusy = true
	a.async(func() {
		ns, err := workspace.Read(p)
		if err == nil {
			fixDirs(&ns)
		}
		a.post(func() {
			a.wsBusy = false
			if err != nil {
				a.status = "Unable to switch to workspace “" + name + "”: " + err.Error()
				a.listWorkspaces()
				return
			}
			a.applyState(ns)
			a.loadAll()
			a.wsCur = name
			a.status = fmt.Sprintf("Workspace “%s”", name)
		})
	})
}

// workspaceButtons is the title bar's workspaces: a button for each
// saved workspace, the one on screen lit, its key (1–9) in the tip; then
// the dialog's button, to save the screen as one.
func (a *app) workspaceButtons(c *ui.Context) {
	if n := len(a.wsList); n > 0 {
		a.wsSel = slices.Index(a.wsList, a.wsCur)
		parts := ui.SegmentedBase(c.Key("tb:ws"), &a.wsSel, n)
		parts.Track.Label("Workspace").Radius(px("radius-pill")).Background(tok(c, "surface-200")).
			AlignItems(ui.Center).Gap(0).Shrink(0)
		for i, name := range a.wsList {
			tip := "Switch to workspace “" + name + "”"
			if i < 9 {
				tip = a.tip(fmt.Sprintf("ws.%d", i+1), tip)
			}
			s := parts.Segment(i).Height(segmentH).Padding(0, px("space-2")).Radius(px("radius-pill")).Label(name).Tooltip(tip)
			col := tok(c, "ink")
			if i == a.wsSel {
				s.Background(tok(c, "selection"))
				col = tok(c, "selection-ink")
			}
			s.Children(func() {
				ui.Text(c, name).FontSize(fontCaption).SingleLine().TextColor(col)
			})
			s.ContextMenu(func(m *ui.Menu) { a.workspaceMenu(m, name) })
			if s.Clicked() {
				a.switchWorkspace(name)
				a.wantFocus = true
			}
		}
	}
	act, _ := a.km.Action("workspace")
	btn := a.symButton(c.Key("tb:workspace"), actionSymbols["workspace"], a.actionTitle("workspace"), a.toolbarTip("workspace", act.Title), false, false)
	a.dbg(c, btn, "tb.workspace")
	if btn.Clicked() {
		a.run("workspace")
	}
}

// wsDragFormat identifies an in-app workspace tile drag for reordering.
var (
	wsDragFormat = transfer.Format("application/x-gofinder-workspace")
	wsDropOpts   = transfer.DropOptions{Formats: []transfer.Format{wsDragFormat}, Operations: transfer.Move}
)

// moveWorkspace moves workspace from to the slot currently held by to,
// updating the in-memory order and persisting config.json.
func (a *app) moveWorkspace(from, to string) {
	if from == "" || to == "" || from == to {
		return
	}
	fi, ti := slices.Index(a.wsList, from), slices.Index(a.wsList, to)
	if fi < 0 || ti < 0 {
		return
	}
	list := slices.Delete(slices.Clone(a.wsList), fi, fi+1)
	list = slices.Insert(list, ti, from)
	a.wsList = list
	a.wsPick = from
	a.cfg.Workspaces = slices.Clone(list)
	a.saveConfig()
	a.status = fmt.Sprintf("Reordered workspace “%s”", from)
}

func (a *app) workspaceView(c *ui.Context) {
	t := c.Theme()
	ui.Modal(c, &a.dlgOpen, func() {
		wc := ui.Column(c).Width(420).Gap(10)
		defer func() { a.dbg(c, wc, "dlg.workspace") }()
		wc.Children(func() {
			ui.Text(c, "Workspace").Bold()
			if len(a.wsList) == 0 {
				ui.Text(c, "No saved workspaces yet").FontSize(12).TextColor(t.TextMuted)
			} else {
				if !slices.Contains(a.wsList, a.wsPick) {
					a.wsPick = a.wsList[0]
				}
				const (
					cols  = 3
					tileW = 134
					tileH = 44
				)
				ui.Column(c).Gap(8).Children(func() {
					for i := 0; i < len(a.wsList); i += cols {
						end := min(i+cols, len(a.wsList))
						row := a.wsList[i:end]
						ui.Row(c).Gap(9).Children(func() {
							for j, name := range row {
								idx := i + j
								picked := name == a.wsPick
								bg := tok(c, "surface-100")
								bd := t.Border
								fg := tok(c, "ink")
								numCol := tok(c, "muted")
								if picked {
									bg = tok(c, "selection")
									bd = tok(c, "selection")
									fg = tok(c, "selection-ink")
									numCol = fg
								}
								tile := ui.ButtonBase(c.Key("wsgrid:"+name)).
									Width(tileW).Height(tileH).
									Padding(4, px("space-2")).
									Background(bg).
									Border(1, bd).
									Radius(px("radius-control")).
									Children(func() {
										ui.Column(c).Grow(1).Gap(2).Children(func() {
											num := ""
											if idx < 9 {
												num = fmt.Sprintf("%d", idx+1)
											}
											ui.Row(c).Justify(ui.Start).Children(func() {
												ui.Text(c, num).FontSize(10).FontWeight(weightKeycap).TextColor(numCol).LineHeight(1).SingleLine()
											})
											ui.Row(c).Justify(ui.Center).Children(func() {
												txt := ui.Text(c, name).FontSize(fontBody).TextColor(fg).SingleLine()
												if picked {
													txt.Bold()
												}
											})
										})
									})
								if tile.Clicked() {
									a.wsPick = name
								}
								dragName := name
								tile.DragDataFrom(func() transfer.Data {
									return transfer.New(transfer.NewItem(transfer.Bytes(wsDragFormat, []byte(dragName))))
								}, transfer.DragOptions{Operations: transfer.Move})
								if _, over := ui.DataDragOver(tile, wsDropOpts); over {
									tile.Border(2, tok(c, "signal"))
								}
								if d, ok := ui.DropData(tile, wsDropOpts); ok {
									if b, err := d.Data.Read(wsDragFormat); err == nil {
										a.moveWorkspace(string(b), dragName)
									}
								}
							}
							for j := len(row); j < cols; j++ {
								ui.Row(c).Width(tileW).Height(tileH)
							}
						})
					}
				})
				uiCaption(c, "Drag the cards to reorder (shortcut "+a.firstKey("ws.1")+"–"+a.firstKey("ws.9")+")", "muted")
				ui.Divider(c)
				isDef := a.wsPick == a.cfg.DefaultWorkspace
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					del := ui.Button(c.Key("wsdelete"), "Delete").Disabled(isDef)
					if isDef {
						del.Tooltip("The default workspace can't be deleted, only renamed")
					}
					if del.Clicked() {
						a.deleteWorkspace(a.wsPick)
					}
					if ui.Button(c.Key("wsrename"), "Rename").Clicked() {
						a.workspaceRenameDialog(a.wsPick)
					}
					if ui.PrimaryButton(c.Key("wsoverwrite"), "Save Over").Clicked() {
						a.dlgOpen = false
						a.saveWorkspace(a.wsPick)
					}
					if isDef {
						uiCaption(c, "Default workspace", "muted")
					}
				})
				ui.Divider(c)
			}
			ui.Text(c, "Save the current layout and paths as a new workspace (press "+a.firstKey("ws.1")+"–"+a.firstKey("ws.9")+", "+a.firstKey("ws.prev")+" "+a.firstKey("ws.next")+" to switch):").FontSize(12)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				in := ui.TextInput(c.Key("wsname"), &a.dlgText).Label("Name").Placeholder("Name").AutoFocus().Grow(1)
				if ui.Button(c.Key("wssave"), "Save").Clicked() || in.Submitted() {
					a.dlgOpen = false
					a.saveWorkspace(a.dlgText)
				}
			})
			ui.Row(c).Justify(ui.End).Children(func() {
				if ui.Button(c.Key("wsclose"), "Close").Clicked() {
					a.dlgOpen = false
				}
			})
		})
	})
	if !a.dlgOpen {
		a.wantFocus = true
	}
}
