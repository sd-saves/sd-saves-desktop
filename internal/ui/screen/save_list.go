package screen

import (
	_ "embed"
	"image/color"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"sd-saves/internal/locale"
	uitheme "sd-saves/internal/ui/theme"
)

//go:embed assets/logo.png
var logoBytes []byte

const (
	colCheckWidth  float32 = 30
	colSaveWidth   float32 = 200
	colTimeWidth   float32 = 105
	colStatusWidth float32 = 150
	colActionWidth float32 = 290
)

var logoResource = fyne.NewStaticResource("logo.png", logoBytes)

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

// saveListScreen holds all state for the save list screen.
type saveListScreen struct {
	saves        []*saveEntry
	window       fyne.Window
	countLabel   *widget.Label
	rowChecks    []*widget.Check
	rowRefreshes []func()
	rowsBox      *fyne.Container
	menuBtn      *widget.Button
}

func NewSaveList(w fyne.Window) fyne.CanvasObject {
	s := &saveListScreen{window: w, saves: mockSaves}
	return s.build()
}

func (s *saveListScreen) build() fyne.CanvasObject {
	s.countLabel = widget.NewLabel("")
	s.rowChecks = make([]*widget.Check, len(s.saves))
	s.rowRefreshes = make([]func(), len(s.saves))
	s.menuBtn = widget.NewButton("▼", func() { s.onDownloadMenu(s.menuBtn) })
	s.rowsBox = s.buildRows()

	return container.NewBorder(
		container.NewVBox(
			hPadded(16, newAppHeader()),
			widget.NewSeparator(),
			hPadded(16, s.pathBar()),
		),
		container.NewVBox(
			widget.NewSeparator(),
			hPadded(16, s.footer()),
		),
		nil, nil,
		container.NewVScroll(s.rowsBox),
	)
}

func (s *saveListScreen) buildRows() *fyne.Container {
	rows := make([]fyne.CanvasObject, 0, len(s.saves)+2)
	rows = append(rows, paddedRow(hPadded(16, newTableHeader(s.onSelectAll))), widget.NewSeparator())
	for i, entry := range s.saves {
		chk, row, refresh := newTableRow(entry, s.updateCount, s.onDownloadMenu)
		s.rowChecks[i] = chk
		s.rowRefreshes[i] = refresh
		rows = append(rows, row)
	}
	return container.NewVBox(rows...)
}

func (s *saveListScreen) refreshRows() {
	s.rowChecks = make([]*widget.Check, len(s.saves))
	s.rowRefreshes = make([]func(), len(s.saves))
	newBox := s.buildRows()
	s.rowsBox.Objects = newBox.Objects
	s.rowsBox.Refresh()
}

func (s *saveListScreen) onSelectAll(v bool) {
	for i, entry := range s.saves {
		entry.selected = v
		if s.rowChecks[i] != nil {
			s.rowChecks[i].SetChecked(v)
		}
		if s.rowRefreshes[i] != nil {
			s.rowRefreshes[i]()
		}
	}
	s.updateCount()
}

func (s *saveListScreen) onFilter(newest bool) {
	// TODO: LocalAt is a display string (DD/MM HH:MM); replace with time.Time when real data is wired.
	if newest {
		sort.Slice(s.saves, func(i, j int) bool { return s.saves[i].LocalAt > s.saves[j].LocalAt })
	} else {
		sort.Slice(s.saves, func(i, j int) bool { return s.saves[i].LocalAt < s.saves[j].LocalAt })
	}
	s.refreshRows()
}

func (s *saveListScreen) onDownloadMenu(anchor fyne.CanvasObject) {
	menu := fyne.NewMenu("",
		fyne.NewMenuItem(locale.T("menu_save_to_game"), func() {}),
		fyne.NewMenuItem(locale.T("menu_save_to_downloads"), func() {}),
	)
	abs := fyne.CurrentApp().Driver().AbsolutePositionForObject(anchor)
	pos := fyne.NewPos(abs.X, abs.Y+anchor.Size().Height)
	widget.ShowPopUpMenuAtPosition(menu, s.window.Canvas(), pos)
}

func (s *saveListScreen) updateCount() {
	n := 0
	for _, entry := range s.saves {
		if entry.selected {
			n++
		}
	}
	if n == 0 {
		s.countLabel.SetText("")
	} else {
		s.countLabel.SetText(locale.T("saves_selected_count", map[string]any{"Count": n}))
	}
}

func (s *saveListScreen) pathBar() fyne.CanvasObject {
	pathLbl := canvas.NewText("~/.config/StardewValley/Saves", uitheme.ColorTextSec)
	pathLbl.TextSize = 12

	opts := []string{locale.T("filter_newest"), locale.T("filter_oldest")}
	filter := indexedRadioGroup(opts, func(i int) { s.onFilter(i == 0) })
	filter.SetSelected(opts[0])
	filter.Horizontal = true

	return container.New(layout.NewHBoxLayout(),
		pathLbl,
		layout.NewSpacer(),
		filter,
	)
}

func (s *saveListScreen) footer() fyne.CanvasObject {
	downloadBtn := widget.NewButton(locale.T("btn_download"), func() {})
	downloadBtn.Importance = widget.HighImportance

	uploadBtn := widget.NewButton(locale.T("btn_upload"), func() {})
	uploadBtn.Importance = widget.HighImportance

	return container.New(layout.NewHBoxLayout(),
		s.countLabel,
		layout.NewSpacer(),
		downloadBtn,
		s.menuBtn,
		uploadBtn,
	)
}

// — pure helpers — //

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

func newTableRow(s *saveEntry, onSelect func(), onDownloadMenu func(fyne.CanvasObject)) (*widget.Check, fyne.CanvasObject, func()) {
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
		fixedCell(colActionWidth, newActionCell(s, onDownloadMenu)),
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

func statusLabel(s saveStatus) string {
	switch s {
	case statusLocalNewer:
		return locale.T("save_status_local_newer")
	case statusCloudNewer:
		return locale.T("save_status_cloud_newer")
	case statusLocalOnly:
		return locale.T("save_status_local_only")
	case statusCloudOnly:
		return locale.T("save_status_cloud_only")
	case statusSynced:
		return locale.T("save_status_synced")
	default:
		return string(s)
	}
}

func newStatusBadge(s saveStatus) fyne.CanvasObject {
	text := statusLabel(s)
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

func newActionCell(s *saveEntry, onDownloadMenu func(fyne.CanvasObject)) fyne.CanvasObject {
	primary := func(key string) *widget.Button {
		btn := widget.NewButton(locale.T(key), func() {})
		btn.Importance = widget.HighImportance
		return btn
	}
	secondary := func(key string) *widget.Button {
		return widget.NewButton(locale.T(key), func() {})
	}

	splitDownload := func(btn *widget.Button) fyne.CanvasObject {
		menuBtn := widget.NewButton("▼", nil)
		menuBtn.OnTapped = func() { onDownloadMenu(menuBtn) }
		return container.NewHBox(btn, menuBtn)
	}

	switch s.Status {
	case statusLocalNewer:
		return container.NewHBox(primary("action_overwrite_cloud"), splitDownload(secondary("action_overwrite_local")))
	case statusCloudNewer:
		return container.NewHBox(splitDownload(primary("action_overwrite_local")), secondary("action_overwrite_cloud"))
	case statusLocalOnly:
		return primary("action_send")
	case statusCloudOnly:
		return splitDownload(primary("action_download"))
	default:
		lbl := canvas.NewText(locale.T("saves_nothing_to_do"), uitheme.ColorTextSec)
		lbl.TextSize = 13
		return lbl
	}
}
