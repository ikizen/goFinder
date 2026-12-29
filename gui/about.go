package gui

import (
	_ "embed"
	"strings"
	"sync"

	"github.com/egoist/mygo/plugins/sfsymbols"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"
)

// 关于页的内容取自作者的 AboutKit（github.com/aoyamashou/AboutKit）：
// 项目仓库、简介、作者与链接、头像、致谢开源项目、声明，按 goFinder 的
// 设计系统重画，不照搬代码。

const repoURL = "https://github.com/aoyamashou/goFinder"

const aboutSummary = "A lightweight macOS file manager that puts keyboard and mouse first, taking the best of Finder and Yazi:" +
	"Yazi-style three columns, single-key operation, filter as you type — written with MyGo's native UI, pure Go, no WebView."

const aboutDisclaimer = "goFinder is personal open-source software and is not affiliated with Apple, Finder, or the Yazi project." +
	"Deleting only ever moves files to the Trash; nothing is permanently deleted."

// aboutLink is a link button: an SF Symbol, or a glyph when sym is "".
type aboutLink struct{ title, url, sym, glyph string }

var authorLinks = []aboutLink{
	{"Author's Website", "https://ryou.im", "globe", ""},
	{"X Profile", "https://x.com/corndogjpn2", "", "𝕏"},
	{"Xiaohongshu", "https://xhslink.cn/o/2M9LOaUzn01", "", "书"},
	{"GitHub", "https://github.com/aoyamashou", "person.crop.circle", ""},
}

// credit is an open-source project goFinder uses or learned from.
type credit struct{ name, url, author, license, usage string }

var credits = []credit{
	{"MyGo", "https://github.com/egoist/mygo", "egoist", "MIT", "Native UI framework"},
	{"Yazi", "https://github.com/sxyazi/yazi", "sxyazi", "MIT", "Inspiration for the three-column layout and single-key shortcuts"},
	{"Nerd Fonts", "https://github.com/ryanoasis/nerd-fonts", "Ryan L McIntyre", "MIT", "File icon glyphs"},
	{"JetBrains Mono", "https://github.com/JetBrains/JetBrainsMono", "JetBrains", "OFL-1.1", "List font"},
}

//go:embed author.jpg
var authorJPG []byte

// authorAvatar is the author's picture, decoded once.
var authorAvatar = sync.OnceValue(func() *ui.Bitmap {
	b, err := ui.DecodeBitmap(authorJPG)
	if err != nil {
		return nil
	}
	return b
})

const avatarSize = 94

func (a *app) aboutPage(c *ui.Context) {
	ui.Row(c).Gap(px("space-3")).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Gap(px("space-1")).Children(func() {
			ui.Text(c, "goFinder").Bold()
			uiCaption(c, "Version "+appVersion(), "muted")
		})
		a.linkButton(c, aboutLink{"Project Repository", repoURL, "chevron.left.forwardslash.chevron.right", ""})
	})
	ui.Text(c, aboutSummary).FontSize(fontBody)

	ui.Row(c).Gap(px("space-3")).AlignItems(ui.Start).Children(func() {
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(px("space-2")).Children(func() {
			ui.Text(c, "Developed by Corndog with Claude Code.").Bold()
			ui.Text(c, "aka. 狗大V | リョウ | aoyamashou | 性感玉米。").FontSize(fontBody)
			ui.Row(c).Gap(px("space-2")).Wrap().Children(func() {
				for _, l := range authorLinks {
					a.linkButton(c, l)
				}
			})
		})
		if bmp := authorAvatar(); bmp != nil {
			ui.Image(c.Key("about.avatar"), bmp).Fit(ui.Cover).Width(avatarSize).Height(avatarSize).
				Radius(px("radius-row") + 3).Clip().Shrink(0)
		}
	})

	ui.Divider(c)
	ui.Text(c, "Version Info").Bold()
	a.aboutInfo(c)

	ui.Divider(c)
	ui.Text(c, "Open-Source Credits").Bold()
	for _, cr := range credits {
		ui.Row(c).Gap(px("space-1.5")).AlignItems(ui.Center).Children(func() {
			b := ui.ButtonBase(c.Key("credit." + cr.name)).Label(cr.name).Tooltip(cr.url).Cursor(ui.CursorPointer)
			if b.Clicked() {
				a.openLink(cr.url)
			}
			b.Children(func() {
				ui.Text(c, cr.name).FontSize(fontBody).Underline().SingleLine()
			})
			uiCaption(c, strings.Join([]string{"by " + cr.author, cr.license + " license", cr.usage}, " · "), "muted").
				SingleLine().Shrink(1).MinWidth(0)
		})
	}

	ui.Divider(c)
	ui.Text(c, "Disclaimer").Bold()
	uiCaption(c, aboutDisclaimer, "muted")

	ui.Divider(c)
	ui.Checkbox(c.Key("about.debug"), &a.debugOn, "Debug IDs")
	uiCaption(c, "Shows a fixed ID at each element's top-left so you can refer to it when reporting; valid for this run only. The ID table is in docs/debug-ids.md", "muted")
}

// aboutInfo is the build's and this Mac's details: build, updates, MyGo,
// bundle ID and the data folder.
func (a *app) aboutInfo(c *ui.Context) {
	bundle := a.bundleID
	if bundle == "" {
		bundle = fallbackBundleID
	}
	row := func(label, value string) {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, label).Width(72).TextColor(tok(c, "muted"))
			ui.Text(c, value).Font("").FontSize(12).SingleLine().Shrink(1).MinWidth(0)
		})
	}
	if b := buildInfo(); b != "" {
		row("Build", b)
	}
	if a.updates {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Updates").Width(72).TextColor(tok(c, "muted"))
			if v := updater.AvailableVersion(); v != "" {
				ui.Text(c, "New version "+v).TextColor(tok(c, "signal"))
			}
			if ui.Button(c.Key("about.update"), "Check for Updates…").Clicked() {
				updater.CheckForUpdates()
			}
		})
	}
	row("MyGo", mygoVersion())
	row("Bundle ID", bundle)
	if a.dataDir != "" {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Data Folder").Width(72).TextColor(tok(c, "muted"))
			if ui.Button(c.Key("about.datadir"), a.dataDir).Tooltip("Click to copy the path").Clicked() {
				if a.hasSvc {
					a.svc.WriteClipboard(a.dataDir)
				}
				a.status = "Data folder path copied"
			}
		})
	}
}

// linkButton is faceButton with a 14px icon before the title; it opens
// the URL, which is its tooltip.
func (a *app) linkButton(c *ui.Context, l aboutLink) {
	const s = 14
	b := ui.ButtonBase(c.Key("link."+l.title)).Height(toolbarButtonH).Radius(px("radius-control")).
		Padding(0, px("space-2")).Label(l.title).Tooltip(l.url)
	bg := tok(c, "surface-200")
	if b.Hovered() {
		bg = tok(c, "separator")
	}
	col := tok(c, "ink")
	b.Background(bg).TextColor(col).Shrink(0).Children(func() {
		ui.Row(c).Gap(px("space-1.5")).AlignItems(ui.Center).Children(func() {
			switch {
			case l.sym != "" && sfsymbols.Available():
				ui.Box(c).Width(s).Height(s).Draw(func(p *ui.Painter, r ui.Rect) {
					if src, ok := sfsymbols.Image(l.sym, int(s*max(p.Scale(), 1)+0.5), col, sfsymbols.Options{Natural: true}); ok {
						p.Image(src, r, ui.Contain)
					}
				})
			case l.glyph != "":
				ui.Text(c, l.glyph).FontSize(fontBody).Bold().SingleLine().Width(s).Center()
			}
			ui.Text(c, l.title).FontSize(fontBody).SingleLine()
		})
	})
	if b.Clicked() {
		a.openLink(l.url)
	}
}

// openLink opens url in the browser and says so.
func (a *app) openLink(url string) {
	if err := a.sys.OpenURL(url); err != nil {
		a.status = "Unable to open: " + err.Error()
	}
}
