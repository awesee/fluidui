# FluidUI

A native Wails application written by hand in Go: a complete FluidUI demo in one
window. Wails draws every widget on the GPU, with no web frontend, no `views/`
folder and nothing generated. The interface labels are in Chinese.

## Screenshots

The same overview page in the light and dark themes:

| Light | Dark |
| --- | --- |
| <img src="docs/screenshots/overview.png" alt="Overview page in the light theme" width="430"> | <img src="docs/screenshots/overview-dark.png" alt="Overview page in the dark theme" width="430"> |

Every page, captured with `wails3 shot`:

| Page | Preview | Page | Preview |
| --- | --- | --- | --- |
| 基础控件 Controls | <img src="docs/screenshots/controls.png" alt="Controls page" width="330"> | 表单校验 Forms | <img src="docs/screenshots/forms.png" alt="Forms page" width="330"> |
| 列表与表格 Lists & tables | <img src="docs/screenshots/lists.png" alt="Lists and tables page" width="330"> | 状态与任务 State & jobs | <img src="docs/screenshots/state.png" alt="State and jobs page" width="330"> |
| 数据图表 Charts | <img src="docs/screenshots/charts.png" alt="Charts page" width="330"> | 动效与过渡 Motion | <img src="docs/screenshots/motion.png" alt="Motion page" width="330"> |
| 主题与外观 Look & feel | <img src="docs/screenshots/look.png" alt="Look and feel page" width="330"> | 应用图标 App icon | <img src="build/appicon.svg" alt="Application icon" width="120"> |

The images are in [`docs/screenshots/`](docs/screenshots/). Click one to open it at full size.

## What the demo shows

The sidebar switches between eight pages, and the footer holds switches for dark
mode and reduced motion.

| Page | Shows |
| --- | --- |
| 概览 Overview | A gradient hero, live statistics and feature cards bound to Go properties, plus shortcuts to every page. |
| 基础控件 Controls | Buttons in every variant, inputs and textarea, select, checkbox, switch, toggle, radio group, slider, progress, toggle group, tabs, badges, an alert, spinner, skeleton and an avatar group. |
| 表单校验 Forms | A `FormOf` registration form with required fields, a `*fluidui.FieldError` on one field, an async submit and a live view of the struct being edited. |
| 列表与表格 Lists & tables | A searchable keyed `List` and a `TableOf` table over the same filtered rows and selection, with add, delete and restock. |
| 状态与任务 State & jobs | A `Property`/`Computed` counter, a `Job` with progress and cancel, toasts (including one with an action), a failing action, a `Dialog`, an `AlertDialog` and a `Sheet`. |
| 数据图表 Charts | Native bar, donut and area `NewChart` charts. |
| 动效与过渡 Motion | Named animation presets, enter/exit and hover motion, component transitions and per-grapheme text motion. |
| 主题与外观 Look | Theme colour tokens, gradients, radius and elevation samples, theme text styles and notes on skins. |

The code is plain `package main`:

- `main.go` opens the window, builds the sidebar and mounts the pages and the toaster.
- `page_overview.go`, `page_controls.go`, `page_forms.go`, `page_lists.go`,
  `page_state.go`, `page_charts.go`, `page_motion.go` and `page_look.go` each build one page.
- `ui.go` holds shared helpers (page layout, cards, colours, toasts) and `ids.go`
  holds every widget ID in one place.

The application icon comes from `build/appicon.svg`: `build/appicon.png` is the
1024px copy Wails packages, and `build/appicon-128.png` is embedded in the binary
for the sidebar brand. After editing the SVG, rasterize it again with Edge or
another SVG renderer.

## Run

```sh
wails3 dev
```

Save a `.go` file and the application rebuilds and restarts.

## See it without a window

```sh
wails3 shot
```

This draws the first window to `shot.png`. Add `--dark`, `--width`, `--height` or `--out`.

## Let an agent use it

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

In PowerShell on Windows:

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

An AI agent can then connect to the MCP server at `http://127.0.0.1:8765/mcp` to inspect
the running application, click, type, take a screenshot and read what happened.
`AGENTS.md` explains how. It is off unless you set the address, because anything on your
computer could reach it, and a production build does not contain it.

## Find a widget

```sh
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
```

`Background` paints any element with a colour, gradient or image, and takes one line:

```go
fluidui.Card(title).Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.ColorAccent)).Radius(12)
```

`AGENTS.md` explains the project to AI agents, and is a short guide for people too.

## Build

```sh
wails3 build
```

The application is in `bin/`.

## Package

```sh
wails3 package
```

This makes a production build you can hand to someone, in `bin/`:

- macOS: `FluidUI.app`, signed ad hoc. Try it with `open bin/FluidUI.app`.
  Someone you send it to sees "Not Opened", with only Move to Trash and Done. System
  Settings > Privacy & Security then lists it with an Open Anyway button, which has not
  been tested. The real answer is a Developer ID certificate and notarization: put them
  under `signing` and `notarization` in the `darwin` block of `wails.yaml`, then run
  `wails3 sign`.
- Windows: `FluidUI.exe`, and an installer made in Go. Both carry the icon and
  version. NSIS is needed only for what only NSIS does, such as your own installer script.
- Linux: `.deb`, `.rpm` and Arch packages, which install GTK 4 and WebKitGTK as
  dependencies, and an AppImage that bundles them. The AppImage can only be made on Linux,
  and needs an internet connection the first time; if it cannot be made you are told why,
  and the packages are still there.

The name, version and identifier come from `project` in `wails.yaml`. Everything a build
generates goes in `.wails/`, which is yours to delete and is not in Git. The icons come
from `build/appicon.png`, and the disk image's window shows
`build/darwin/dmg-background.png`.

## Requirements

This project builds against the FluidUI folder you installed from, through the
`replace` lines in `go.mod`, so keep that folder where it is. If you move this project,
or that folder, run `wails3 edit toolkit` here to rewrite those lines.

## Editors and plain go commands

`wails3 build` and `wails3 dev` build this project with cgo on macOS and Linux, as a plain
`go build` does: on Linux that needs a C compiler and the GTK 4 and WebKitGTK 6.0
development packages, which `wails3 doctor` lists. To build without cgo, set
`CGO_ENABLED: "0"` on each macOS and Linux target under `targets:` in `wails.yaml`, since phones build with cgo. The settings in `.vscode/`
and `.zed/` give gopls the experimental `fluidui` tag, so the editor works without those
packages too. For another editor, give gopls `buildFlags` of `-tags=fluidui`.
