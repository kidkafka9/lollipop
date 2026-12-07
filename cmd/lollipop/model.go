package main

import (
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/kidkafka9/lollipop/internal/config"
	"github.com/kidkafka9/lollipop/internal/source/gitrepo"
)

// model is the whole state of the program: the config, the terminal size,
// what has been loaded for each source, and the scrollable area that shows it.
type model struct {
	width, height int
	now           time.Time // updated every minute by clockMsg
	frame         int       // animation frame, counted up by frameMsg
	cfg           config.Config
	sources       []sourceState
	viewport      viewport.Model
	page          page
	selectedCard  cardID   // the selected card on the overview
	subpanel      subpanel // the active subpanel on the Git page
	inPanel       bool     // true when the arrows move inside a card or subpanel
	repoTop       int      // index of the first repo row shown in the Repos box
	repoCursor    int      // index of the selected repo row
	weather       weatherState
	activity      activityState
}

// sourceState is what has been loaded for one source. It has the same index
// as the source in cfg.Sources.
type sourceState struct {
	loading  bool
	repos    []repoRow
	problems []error
}

// repoRow is one repo as the screen shows it: the name of the config source it
// belongs to, its name relative to the folder it was found in, and its state.
type repoRow struct {
	name   string
	repo   gitrepo.Repo
	source string
}

// newModel returns the model before anything has loaded: every source starts
// out loading.
func newModel(cfg config.Config) model {
	sources := make([]sourceState, len(cfg.Sources))
	for i := range sources {
		sources[i].loading = true
	}

	return model{now: time.Now(), cfg: cfg, sources: sources, viewport: viewport.New()}
}

// isLoading reports whether any source is still loading.
func (m model) isLoading() bool {
	for _, source := range m.sources {
		if source.loading {
			return true
		}
	}
	return false
}

// Init starts loading every source and the weather, the clock and the
// animation.
func (m model) Init() tea.Cmd {
	return tea.Batch(m.loadAll(), tickClock(), tickFrame(), loadWeather(m.cfg.Weather))
}

// loadAll returns one command that loads every source in the background.
func (m model) loadAll() tea.Cmd {
	cmds := make([]tea.Cmd, len(m.cfg.Sources))
	for i, src := range m.cfg.Sources {
		cmds[i] = loadSource(i, src)
	}

	return tea.Batch(cmds...)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m = m.syncViewport()
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "r":
			if m.isLoading() {
				return m, nil
			}
			for i := range m.sources {
				m.sources[i].loading = true
			}
			m = m.syncViewport()
			return m, m.loadAll()
		case "tab":
			return m.open((m.page + 1) % pageCount), nil
		case "shift+tab":
			return m.open((m.page + pageCount - 1) % pageCount), nil
		case "esc":
			if m.inPanel {
				m.inPanel = false
				return m.syncViewport(), nil
			}
			return m.open(pageOverview), nil
		case "left", "h":
			if m.page == pageOverview && !m.inPanel {
				m.selectedCard = m.selectedCard.move("left")
				return m.syncViewport(), nil
			}
			if m.page == pageGit && !m.inPanel {
				m.subpanel = m.subpanel.move("left")
				return m.syncViewport(), nil
			}
		case "right", "l":
			if m.page == pageOverview && !m.inPanel {
				m.selectedCard = m.selectedCard.move("right")
				return m.syncViewport(), nil
			}
			if m.page == pageGit && !m.inPanel {
				m.subpanel = m.subpanel.move("right")
				return m.syncViewport(), nil
			}
		case "enter":
			if m.page != pageGrafana && !m.inPanel {
				m.inPanel = true
				return m.syncViewport(), nil
			}
		case "up", "k":
			if m.page == pageOverview && !m.inPanel {
				m.selectedCard = m.selectedCard.move("up")
				return m.syncViewport(), nil
			}
			if m.page == pageGit && !m.inPanel {
				m.subpanel = m.subpanel.move("up")
				return m.syncViewport(), nil
			}
			if m.page == pageGit && m.subpanel == panelRepos {
				return m.scrollRepos(-1), nil
			}
		case "down", "j":
			if m.page == pageOverview && !m.inPanel {
				m.selectedCard = m.selectedCard.move("down")
				return m.syncViewport(), nil
			}
			if m.page == pageGit && !m.inPanel {
				m.subpanel = m.subpanel.move("down")
				return m.syncViewport(), nil
			}
			if m.page == pageGit && m.subpanel == panelRepos {
				return m.scrollRepos(+1), nil
			}
		}

	case clockMsg:
		// tea.Every sends one message only; asking again keeps it going.
		m.now = time.Time(msg)
		return m.syncViewport(), tickClock()

	case frameMsg:
		m.frame++
		// Only the overview animates; elsewhere skip the redraw but keep ticking.
		if m.page != pageOverview {
			return m, tickFrame()
		}
		return m.syncViewport(), tickFrame()

	case sourceLoadedMsg:
		m.sources[msg.index].repos = msg.repos
		m.sources[msg.index].problems = msg.problems
		m.sources[msg.index].loading = false

		// Once the last source is in, every repo's path is known, so the
		// commits can be counted. After r, this runs again by itself.
		if !m.isLoading() && m.cfg.Activity != nil {
			return m.syncViewport(), loadActivity(m.repoPaths(), m.cfg.Activity.Author, m.now)
		}
		return m.syncViewport(), nil

	case activityMsg:
		m.activity = activityState{
			loaded:   true,
			perDay:   msg.perDay,
			total:    msg.total,
			touched:  msg.touched,
			problems: msg.problems,
		}
		return m.syncViewport(), nil

	case weatherMsg:
		// A failed fetch keeps the last forecast; the card adds a warning.
		m.weather.loaded = true
		m.weather.err = msg.err
		if msg.err == nil {
			m.weather.forecast = msg.forecast
			m.weather.updated = msg.at
		}
		return m.syncViewport(), reloadWeather(m.cfg.Weather)
	}

	// Everything else (scroll keys, mouse wheel) is for the viewport.
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	problems := m.problems()

	v := tea.NewView(m.tabs() + "\n" + m.viewport.View() + "\n" + statusLine(problems, m.width, m.isLoading()))
	v.AltScreen = true
	return v
}

// syncViewport returns m with the viewport given the current panels and the
// space left above the status line. Call it whenever the size or the data
// changes.
func (m model) syncViewport() model {
	problems := m.problems()
	status := statusLine(problems, m.width, m.isLoading())

	m.viewport.SetWidth(m.width)
	m.viewport.SetHeight(max(0, m.height-lipgloss.Height(m.tabs())-lipgloss.Height(status)))
	m.viewport.SetContent(m.pageBody())

	return m
}
