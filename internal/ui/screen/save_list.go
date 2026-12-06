package screen

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"sd-saves/internal/locale"
	uitheme "sd-saves/internal/ui/theme"
)

const (
	colCheckWidth  float32 = 30
	colSaveWidth   float32 = 200
	colTimeWidth   float32 = 105
	colStatusWidth float32 = 150
	colActionWidth float32 = 290
)

var logoResource = fyne.NewStaticResource("logo.png", generateLogoPNG())

func generateLogoPNG() []byte {
	const size = 64
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	amber := color.NRGBA{R: 0xe8, G: 0xa9, B: 0x3a, A: 0xff}
	scale := float64(size) / 100.0

	stroke := func(x0, y0, x1, y1, x2, y2, x3, y3 float64) {
		for i := 0; i <= 120; i++ {
			t := float64(i) / 120.0
			mt := 1 - t
			px := mt*mt*mt*x0 + 3*mt*mt*t*x1 + 3*mt*t*t*x2 + t*t*t*x3
			py := mt*mt*mt*y0 + 3*mt*mt*t*y1 + 3*mt*t*t*y2 + t*t*t*y3
			cx, cy := int(math.Round(px*scale)), int(math.Round(py*scale))
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					if dx*dx+dy*dy <= 5 {
						nx, ny := cx+dx, cy+dy
						if nx >= 0 && nx < size && ny >= 0 && ny < size {
							img.Set(nx, ny, amber)
						}
					}
				}
			}
		}
	}

	// caule
	stroke(50, 90, 50, 78, 49, 68, 47, 58)
	// folha esquerda
	stroke(47, 58, 34, 62, 20, 56, 14, 42)
	stroke(14, 42, 28, 38, 42, 44, 47, 58)
	// folha direita
	stroke(47, 58, 46, 40, 56, 22, 76, 14)
	stroke(76, 14, 80, 34, 68, 52, 47, 58)

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

type saveStatus string

const (
	statusLocalNewer saveStatus = "local_newer"
	statusCloudNewer saveStatus = "cloud_newer"
	statusLocalOnly  saveStatus = "local_only"
	statusCloudOnly  saveStatus = "cloud_only"
	statusSynced     saveStatus = "synced"
)

type saveEntry struct {
	Name     string
	Subtitle string
	LocalAt  string
	CloudAt  string
	Status   saveStatus
	selected bool
}

var mockSaves = []*saveEntry{
	{Name: "Fazenda Sol", Subtitle: "Sol_312435001 · Ano 3 · Verão 14", LocalAt: "02/10 12:41", CloudAt: "28/09 21:10", Status: statusLocalNewer},
	{Name: "Vale Verde", Subtitle: "Vale_280014763 · Ano 1 · Outono 3", LocalAt: "15/09 19:02", CloudAt: "01/10 23:47", Status: statusCloudNewer},
	{Name: "Rancho dos Gatos", Subtitle: "Rancho_401223190 · Ano 2 · Inverno 9", LocalAt: "30/09 08:15", CloudAt: "—", Status: statusLocalOnly},
	{Name: "Ilha Gengibre", Subtitle: "Ilha_190865982 · Ano 4 · Primavera 1", LocalAt: "—", CloudAt: "20/09 17:30", Status: statusCloudOnly},
	{Name: "Cooperativa", Subtitle: "Coop_305100077 · Ano 1 · Primavera 22", LocalAt: "12/09 22:05", CloudAt: "12/09 22:05", Status: statusSynced},
}

func NewSaveList(w fyne.Window) fyne.CanvasObject {
	saves := mockSaves
	countLabel := widget.NewLabel("")

	rowChecks    := make([]*widget.Check, len(saves))
	rowRefreshes := make([]func(), len(saves))
	onSelect := func() { updateCount(saves, countLabel) }
	onSelectAll := func(v bool) {
		for i, s := range saves {
			s.selected = v
			if rowChecks[i] != nil {
				rowChecks[i].SetChecked(v)
			}
			if rowRefreshes[i] != nil {
				rowRefreshes[i]()
			}
		}
		updateCount(saves, countLabel)
	}

	rows := make([]fyne.CanvasObject, 0, len(saves)+2)
	rows = append(rows, paddedRow(hPadded(16, newTableHeader(onSelectAll))), widget.NewSeparator())
	for i, s := range saves {
		chk, row, refresh := newTableRow(s, onSelect)
		rowChecks[i] = chk
		rowRefreshes[i] = refresh
		rows = append(rows, row)
	}

	var menuBtn *widget.Button
	menuBtn = widget.NewButton("▼", func() {
		menu := fyne.NewMenu("",
			fyne.NewMenuItem(locale.T("menu_save_to_game"), func() {}),
			fyne.NewMenuItem(locale.T("menu_save_to_downloads"), func() {}),
		)
		abs := fyne.CurrentApp().Driver().AbsolutePositionForObject(menuBtn)
		pos := fyne.NewPos(abs.X, abs.Y+menuBtn.Size().Height)
		widget.ShowPopUpMenuAtPosition(menu, w.Canvas(), pos)
	})

	return container.NewBorder(
		container.NewVBox(
			hPadded(16, newAppHeader()),
			widget.NewSeparator(),
			hPadded(16, newPathBar()),
		),
		container.NewVBox(
			widget.NewSeparator(),
			hPadded(16, newFooter(countLabel, menuBtn)),
		),
		nil, nil,
		container.NewVScroll(container.NewVBox(rows...)),
	)
}

func newAppHeader() fyne.CanvasObject {
	logo := canvas.NewImageFromResource(logoResource)
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(28, 28))

	title := canvas.NewText(locale.T("app_title"), uitheme.ColorTextPrim)
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.TextSize = 16

	subtitle := canvas.NewText(locale.T("app_subtitle"), uitheme.ColorTextSec)
	subtitle.TextSize = 11

	titleBlock := container.NewHBox(logo, container.NewVBox(title, subtitle))

	dot := canvas.NewText("●", uitheme.ColorGreen)
	dot.TextSize = 10
	driveLabel := canvas.NewText(locale.T("drive_connected"), uitheme.ColorTextSec)
	driveLabel.TextSize = 13
	driveStatus := container.NewHBox(dot, driveLabel)

	refreshBtn := widget.NewButton(locale.T("btn_refresh"), func() {})
	settingsBtn := widget.NewButtonWithIcon("", theme.SettingsIcon(), func() {})

	return container.New(layout.NewHBoxLayout(),
		titleBlock,
		layout.NewSpacer(),
		driveStatus,
		refreshBtn,
		settingsBtn,
	)
}

func newPathBar() fyne.CanvasObject {
	pathLbl := canvas.NewText("~/.config/StardewValley/Saves", uitheme.ColorTextSec)
	pathLbl.TextSize = 12

	filter := widget.NewRadioGroup([]string{
		locale.T("filter_newest"),
		locale.T("filter_oldest"),
	}, func(string) {})
	filter.SetSelected(locale.T("filter_newest"))
	filter.Horizontal = true

	return container.New(layout.NewHBoxLayout(),
		pathLbl,
		layout.NewSpacer(),
		filter,
	)
}

func newTableHeader(onSelectAll func(bool)) fyne.CanvasObject {
	hdr := func(text string) fyne.CanvasObject {
		lbl := canvas.NewText(text, uitheme.ColorTextSec)
		lbl.TextSize = 11
		lbl.TextStyle = fyne.TextStyle{Bold: true}
		return lbl
	}
	return container.NewHBox(
		fixedCell(colCheckWidth, widget.NewCheck("", onSelectAll)),
		fixedCell(colSaveWidth, hdr(locale.T("col_save"))),
		fixedCell(colTimeWidth, hdr(locale.T("col_local"))),
		fixedCell(colTimeWidth, hdr(locale.T("col_cloud"))),
		fixedCell(colStatusWidth, hdr(locale.T("col_status"))),
		fixedCell(colActionWidth, hdr(locale.T("col_action"))),
	)
}

func newTableRow(s *saveEntry, onSelect func()) (*widget.Check, fyne.CanvasObject, func()) {
	bg := canvas.NewRectangle(color.Transparent)

	refreshBg := func() {
		if s.selected {
			bg.FillColor = uitheme.ColorRowSelected
		} else {
			bg.FillColor = color.Transparent
		}
		bg.Refresh()
	}

	chk := widget.NewCheck("", func(v bool) {
		s.selected = v
		refreshBg()
		onSelect()
	})
	chk.SetChecked(s.selected)

	innerRow := container.NewHBox(
		fixedCell(colCheckWidth, chk),
		fixedCell(colSaveWidth, newSaveCell(s.Name, s.Subtitle)),
		fixedCell(colTimeWidth, newTimestamp(s.LocalAt, s.Status == statusLocalNewer)),
		fixedCell(colTimeWidth, newTimestamp(s.CloudAt, s.Status == statusCloudNewer)),
		fixedCell(colStatusWidth, newStatusBadge(s.Status)),
		fixedCell(colActionWidth, newActionCell(s)),
	)
	return chk, container.NewStack(bg, paddedRow(hPadded(16, innerRow))), refreshBg
}

func newSaveCell(name, subtitle string) fyne.CanvasObject {
	nameLbl := canvas.NewText(name, uitheme.ColorTextPrim)
	nameLbl.TextStyle = fyne.TextStyle{Bold: true}
	nameLbl.TextSize = 13

	subLbl := canvas.NewText(subtitle, uitheme.ColorTextSec)
	subLbl.TextSize = 11

	return container.NewVBox(nameLbl, subLbl)
}

func newTimestamp(t string, isNewer bool) fyne.CanvasObject {
	c := color.Color(uitheme.ColorTextSec)
	if isNewer {
		c = uitheme.ColorAmber
	}
	lbl := canvas.NewText(t, c)
	lbl.TextSize = 13
	return lbl
}

func newStatusBadge(s saveStatus) fyne.CanvasObject {
	text := locale.T("save_status_" + string(s))
	var c color.NRGBA
	switch s {
	case statusLocalNewer:
		c = uitheme.ColorAmber
	case statusCloudNewer:
		c = uitheme.ColorBlue
	case statusSynced:
		c = uitheme.ColorGreen
	default:
		c = uitheme.ColorGray
	}
	lbl := canvas.NewText(text, c)
	lbl.TextSize = 11
	return lbl
}

func newActionCell(s *saveEntry) fyne.CanvasObject {
	primary := func(key string) *widget.Button {
		btn := widget.NewButton(locale.T(key), func() {})
		btn.Importance = widget.HighImportance
		return btn
	}
	secondary := func(key string) *widget.Button {
		return widget.NewButton(locale.T(key), func() {})
	}

	switch s.Status {
	case statusLocalNewer:
		return container.NewHBox(primary("action_overwrite_cloud"), secondary("action_overwrite_local"))
	case statusCloudNewer:
		return container.NewHBox(primary("action_overwrite_local"), secondary("action_overwrite_cloud"))
	case statusLocalOnly:
		return primary("action_send")
	case statusCloudOnly:
		return primary("action_download")
	default:
		lbl := canvas.NewText(locale.T("saves_nothing_to_do"), uitheme.ColorTextSec)
		lbl.TextSize = 13
		return lbl
	}
}

func newFooter(countLabel *widget.Label, menuBtn *widget.Button) fyne.CanvasObject {
	downloadBtn := widget.NewButton(locale.T("btn_download"), func() {})
	downloadBtn.Importance = widget.HighImportance

	uploadBtn := widget.NewButton(locale.T("btn_upload"), func() {})
	uploadBtn.Importance = widget.HighImportance

	return container.New(layout.NewHBoxLayout(),
		countLabel,
		layout.NewSpacer(),
		downloadBtn,
		menuBtn,
		uploadBtn,
	)
}

func updateCount(saves []*saveEntry, countLabel *widget.Label) {
	n := 0
	for _, s := range saves {
		if s.selected {
			n++
		}
	}
	if n == 0 {
		countLabel.SetText("")
	} else {
		countLabel.SetText(locale.T("saves_selected_count", map[string]any{"Count": n}))
	}
}
