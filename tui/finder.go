package tui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/lamnguyenx/gg/finder"
	"github.com/lamnguyenx/gg/models"
	"github.com/rivo/tview"
)

// FinderUI represents the fuzzy finder TUI
type FinderUI struct {
	app         *tview.Application
	finder      *finder.Finder
	allRepos    []models.Repository
	results     []models.Repository
	selectedIdx int
	query       string
	selected    *models.Repository
	listView    *tview.List
	infoBar     *tview.TextView
}

// NewFinder creates a new finder UI
func NewFinder(repos []models.Repository) *FinderUI {
	return &FinderUI{
		app:      tview.NewApplication(),
		finder:   finder.New(repos),
		allRepos: repos,
		results:  repos,
		query:    "",
	}
}

// Run starts the finder UI and waits for selection
func (f *FinderUI) Run() (*models.Repository, error) {
	// Create layout
	grid := tview.NewGrid().
		SetRows(1, -1, 1).
		SetColumns(0)

	// Search input
	inputField := tview.NewInputField().
		SetLabel("> ").
		SetFieldWidth(0)

	// Results list
	f.listView = tview.NewList().
		ShowSecondaryText(false)
	f.updateListView()

	// Info bar
	f.infoBar = tview.NewTextView().
		SetText(f.getInfoText())

	// Set up input handler
	inputField.SetChangedFunc(func(text string) {
		f.query = text
		f.results = f.finder.Search(text)
		f.selectedIdx = 0
		f.updateListView()
		f.infoBar.SetText(f.getInfoText())
	})

	grid.AddItem(inputField, 0, 0, 1, 1, 1, 10, false).
		AddItem(f.listView, 1, 0, 1, 1, 1, 10, true).
		AddItem(f.infoBar, 2, 0, 1, 1, 1, 10, false)

	// Set keybindings
	f.app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEnter:
			if len(f.results) > 0 && f.selectedIdx < len(f.results) {
				f.selected = &f.results[f.selectedIdx]
			}
			f.app.Stop()
			return nil
		case tcell.KeyEscape, tcell.KeyCtrlC:
			f.app.Stop()
			return nil
		case tcell.KeyUp:
			if f.selectedIdx > 0 {
				f.selectedIdx--
				f.listView.SetCurrentItem(f.selectedIdx)
			}
			return nil
		case tcell.KeyDown:
			if f.selectedIdx < len(f.results)-1 {
				f.selectedIdx++
				f.listView.SetCurrentItem(f.selectedIdx)
			}
			return nil
		case tcell.KeyCtrlU:
			inputField.SetText("")
			return nil
		case tcell.KeyCtrlK:
			if f.selectedIdx > 0 {
				f.selectedIdx--
				f.listView.SetCurrentItem(f.selectedIdx)
			}
			return nil
		case tcell.KeyCtrlJ:
			if f.selectedIdx < len(f.results)-1 {
				f.selectedIdx++
				f.listView.SetCurrentItem(f.selectedIdx)
			}
			return nil
		}
		return event
	})

	// Focus on input
	f.app.SetFocus(inputField)

	if err := f.app.SetRoot(grid, true).Run(); err != nil {
		return nil, err
	}

	return f.selected, nil
}

// updateListView updates the tview list with current results
func (f *FinderUI) updateListView() {
	f.listView.Clear()
	for _, repo := range f.results {
		display := fmt.Sprintf("%s [%s] (%s)", repo.Name, repo.Status, repo.Branch)
		f.listView.AddItem(display, "", 0, nil)
	}
	// Set current item
	if len(f.results) > 0 {
		f.listView.SetCurrentItem(f.selectedIdx)
	}
}

// getInfoText returns the info bar text
func (f *FinderUI) getInfoText() string {
	return fmt.Sprintf("%d/%d", len(f.results), len(f.allRepos))
}
