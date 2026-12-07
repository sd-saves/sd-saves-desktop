package screen

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func indexedRadioGroup(options []string, onChange func(int)) *widget.RadioGroup {
	return widget.NewRadioGroup(options, func(selected string) {
		for i, o := range options {
			if o == selected {
				onChange(i)
				return
			}
		}
	})
}

type fixedWidthLayout struct{ width float32 }

func (l *fixedWidthLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(fyne.NewSize(l.width, size.Height))
	}
}

func (l *fixedWidthLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	h := float32(0)
	for _, o := range objects {
		if minSize := o.MinSize(); minSize.Height > h {
			h = minSize.Height
		}
	}
	return fyne.NewSize(l.width, h)
}

func fixedCell(width float32, obj fyne.CanvasObject) fyne.CanvasObject {
	return container.New(&fixedWidthLayout{width: width}, obj)
}

type vertPadLayout struct{ pad float32 }

func (l *vertPadLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		o.Move(fyne.NewPos(0, l.pad))
		o.Resize(fyne.NewSize(size.Width, size.Height-2*l.pad))
	}
}

func (l *vertPadLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	h := float32(0)
	for _, o := range objects {
		if minSize := o.MinSize(); minSize.Height > h {
			h = minSize.Height
		}
	}
	return fyne.NewSize(0, h+2*l.pad)
}

func paddedRow(obj fyne.CanvasObject) fyne.CanvasObject {
	return container.New(&vertPadLayout{pad: 6}, obj)
}

type hPadLayout struct{ pad float32 }

func (l *hPadLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		o.Move(fyne.NewPos(l.pad, 0))
		o.Resize(fyne.NewSize(size.Width-2*l.pad, size.Height))
	}
}

func (l *hPadLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	for _, o := range objects {
		minSize := o.MinSize()
		if minSize.Width > w {
			w = minSize.Width
		}
		if minSize.Height > h {
			h = minSize.Height
		}
	}
	return fyne.NewSize(w+2*l.pad, h)
}

func hPadded(pad float32, obj fyne.CanvasObject) fyne.CanvasObject {
	return container.New(&hPadLayout{pad: pad}, obj)
}
