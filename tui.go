package main

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ---------- styles ----------

var (
	titleBarStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("62")).
			Foreground(lipgloss.Color("230")).
			Bold(true).
			Padding(0, 1)
	weekBarStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("252")).
			Padding(0, 1)
	dayStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Bold(true)
	dimStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	timeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	roomStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	lecStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Background(lipgloss.Color("236")).
			Padding(0, 1)
	selStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("62")).
			Foreground(lipgloss.Color("230"))
	errStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Bold(true)
)

func kindStyle(kind string) lipgloss.Style {
	switch {
	case strings.HasPrefix(kind, "Лекц"):
		return lipgloss.NewStyle().Foreground(lipgloss.Color("220"))
	case strings.HasPrefix(kind, "Практ"):
		return lipgloss.NewStyle().Foreground(lipgloss.Color("114"))
	case strings.HasPrefix(kind, "Лаб"):
		return lipgloss.NewStyle().Foreground(lipgloss.Color("81"))
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	}
}

// ---------- helpers ----------

// fit truncates or right-pads s to exactly w runes (Cyrillic and ASCII are
// single-width, so rune counting matches terminal cells for our data).
func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) > w {
		if w == 1 {
			return "…"
		}
		return string(r[:w-1]) + "…"
	}
	return s + strings.Repeat(" ", w-len(r))
}

func cut(s string, w int) string {
	if w <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) > w {
		if w == 1 {
			return "…"
		}
		return string(r[:w-1]) + "…"
	}
	return s
}

func mondayOf(t time.Time) time.Time {
	wd := int(t.Weekday()) // Sunday == 0
	if wd == 0 {
		wd = 7
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()).
		AddDate(0, 0, -(wd - 1))
}

func ruWeekday(t time.Time) string {
	return [...]string{"Вс", "Пн", "Вт", "Ср", "Чт", "Пт", "Сб"}[int(t.Weekday())]
}

func shortKind(k string) string {
	switch {
	case strings.HasPrefix(k, "Практ"):
		return "Практ."
	case strings.HasPrefix(k, "Лаб"):
		return "Лаб."
	case strings.HasPrefix(k, "Лекц"):
		return "Лекция"
	case k == "":
		return "—"
	default:
		return k
	}
}

// ---------- model ----------

type state int

const (
	stateLoading state = iota
	stateSchedule
	stateSearch
	stateError
)

type model struct {
	client ScheduleAPI
	cfg    *Config
	st     state

	weekStart time.Time
	lessons   []Lesson
	scroll    int
	loadSeq   int

	// search
	searchType string // "group" | "lecturer"
	input      textinput.Model
	results    []SearchResult
	cursor     int
	searchSeq  int

	spinner spinner.Model

	width, height int
	err           error
}

type lessonsMsg struct {
	lessons []Lesson
	err     error
	week    time.Time
	seq     int
}

type searchMsg struct {
	seq     int
	typ     string
	results []SearchResult
	err     error
}

func newModel(c ScheduleAPI, cfg *Config) model {
	ti := textinput.New()
	ti.Placeholder = "Название группы или фамилия…"
	ti.CharLimit = 64
	ti.Width = 48
	ti.Prompt = "🔎 "

	sp := spinner.New()
	sp.Spinner = spinner.Dot

	m := model{
		client:     c,
		cfg:        cfg,
		weekStart:  mondayOf(time.Now()),
		input:      ti,
		searchType: "group",
		spinner:    sp,
		width:      80,
		height:     24,
	}

	if cfg != nil {
		m.st = stateLoading
		m.loadSeq = 1
	} else {
		m.st = stateSearch
		m.input.Focus()
	}
	return m
}

func loadCmd(c ScheduleAPI, cfg *Config, week time.Time, seq int) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		finish := week.AddDate(0, 0, 6)
		var (
			lessons []Lesson
			err     error
		)
		if cfg.Type == "lecturer" {
			lessons, err = c.LecturerSchedule(ctx, cfg.ID, week, finish)
		} else {
			lessons, err = c.GroupSchedule(ctx, cfg.ID, week, finish)
		}
		return lessonsMsg{lessons: lessons, err: err, week: week, seq: seq}
	}
}

func searchCmd(c ScheduleAPI, term, typ string, seq int) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		results, err := c.Search(ctx, term, typ)
		return searchMsg{seq: seq, typ: typ, results: results, err: err}
	}
}

func (m model) Init() tea.Cmd {
	var cmds []tea.Cmd
	switch m.st {
	case stateLoading:
		if m.cfg != nil {
			cmds = append(cmds, loadCmd(m.client, m.cfg, m.weekStart, m.loadSeq), m.spinner.Tick)
		}
	case stateSearch:
		cmds = append(cmds, searchCmd(m.client, "", m.searchType, m.searchSeq))
	}
	return tea.Batch(cmds...)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case spinner.TickMsg:
		if m.st == stateLoading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil

	case lessonsMsg:
		if msg.seq != m.loadSeq {
			return m, nil // stale response
		}
		if msg.err != nil {
			m.err = msg.err
			m.st = stateError
			return m, nil
		}
		m.lessons = msg.lessons
		m.weekStart = msg.week
		m.scroll = 0
		m.st = stateSchedule
		return m, nil

	case searchMsg:
		if msg.seq != m.searchSeq || msg.typ != m.searchType {
			return m, nil // stale response
		}
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.results = msg.results
		m.cursor = 0
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if key == "ctrl+c" {
		return m, tea.Quit
	}

	switch m.st {
	case stateSchedule:
		switch key {
		case "q", "esc":
			return m, tea.Quit
		case "left", "h":
			m.weekStart = m.weekStart.AddDate(0, 0, -7)
			return m, m.startLoad()
		case "right", "l":
			m.weekStart = m.weekStart.AddDate(0, 0, 7)
			return m, m.startLoad()
		case "t":
			m.weekStart = mondayOf(time.Now())
			return m, m.startLoad()
		case "r":
			return m, m.startLoad()
		case "s":
			return m, m.enterSearch()
		case "up", "k":
			m.scroll--
		case "down", "j":
			m.scroll++
		case "pgup":
			m.scroll -= m.viewportHeight()
		case "pgdown":
			m.scroll += m.viewportHeight()
		case "g", "home":
			m.scroll = 0
		case "G", "end":
			m.scroll = 1 << 20
		}
		return m, nil

	case stateError:
		switch key {
		case "q", "esc":
			return m, tea.Quit
		case "r":
			return m, m.startLoad()
		case "s":
			return m, m.enterSearch()
		}
		return m, nil

	case stateLoading:
		if key == "q" {
			return m, tea.Quit
		}
		return m, nil

	case stateSearch:
		switch key {
		case "esc":
			if m.cfg != nil {
				m.st = stateSchedule
			} else {
				return m, tea.Quit
			}
			m.input.Blur()
			return m, nil
		case "enter":
			if len(m.results) > 0 && m.cursor < len(m.results) {
				r := m.results[m.cursor]
				m.cfg = &Config{Type: r.Type, ID: r.ID, Label: r.Label}
				_ = SaveConfig(m.cfg)
				m.input.Blur()
				m.results = nil
				m.scroll = 0
				m.weekStart = mondayOf(time.Now())
				return m, m.startLoad()
			}
			return m, nil
		case "tab":
			if m.searchType == "group" {
				m.searchType = "lecturer"
			} else {
				m.searchType = "group"
			}
			m.results = nil
			m.cursor = 0
			m.searchSeq++
			return m, searchCmd(m.client, m.input.Value(), m.searchType, m.searchSeq)
		case "up":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case "down":
			if m.cursor < len(m.results)-1 {
				m.cursor++
			}
			return m, nil
		}

		prev := m.input.Value()
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		if m.input.Value() != prev {
			m.searchSeq++
			return m, tea.Batch(cmd, searchCmd(m.client, m.input.Value(), m.searchType, m.searchSeq))
		}
		return m, cmd
	}
	return m, nil
}

// startLoad bumps the load sequence and enters the loading state.
func (m *model) startLoad() tea.Cmd {
	m.st = stateLoading
	m.err = nil
	m.loadSeq++
	return tea.Batch(loadCmd(m.client, m.cfg, m.weekStart, m.loadSeq), m.spinner.Tick)
}

func (m *model) enterSearch() tea.Cmd {
	m.st = stateSearch
	m.input.SetValue("")
	m.input.Focus()
	m.results = nil
	m.cursor = 0
	if m.cfg != nil {
		m.searchType = m.cfg.Type
	}
	m.searchSeq++
	return searchCmd(m.client, "", m.searchType, m.searchSeq)
}

// ---------- widths / positioning ----------

func (m model) colWidths() (timeW, discW, typeW, roomW, lecW int) {
	width := m.width
	if width < 60 {
		width = 60
	}
	timeW, typeW, roomW, lecW = 13, 9, 12, 20
	discW = width - (2 + timeW + typeW + roomW + lecW + 4*2)
	if discW < 16 {
		discW = 16
	}
	return
}

func (m model) barWidth() int {
	w := m.width - 2
	if w < 20 {
		w = 20
	}
	return w
}

func (m model) viewportHeight() int {
	visible := m.height - lipgloss.Height(m.viewHeader()) - lipgloss.Height(m.viewFooter(0, 0))
	if visible < 3 {
		visible = 3
	}
	return visible
}

// ---------- views ----------

func (m model) titleBar() string {
	label, mode := "—", "группа"
	if m.cfg != nil {
		label = m.cfg.Label
		if m.cfg.Type == "lecturer" {
			mode = "преподаватель"
		}
	}
	txt := fmt.Sprintf(" РАСПИСАНИЕ  •  %s  (%s)", label, mode)
	return titleBarStyle.Width(m.barWidth()).Render(txt)
}

func (m model) weekBar() string {
	end := m.weekStart.AddDate(0, 0, 6)
	txt := fmt.Sprintf(" Неделя %s – %s", m.weekStart.Format("02.01"), end.Format("02.01.2006"))
	return weekBarStyle.Width(m.barWidth()).Render(txt)
}

func (m model) columnHeader() string {
	tw, dw, yw, rw, lw := m.colWidths()
	line := "  " +
		fit("Время", tw) + "  " +
		fit("Дисциплина", dw) + "  " +
		fit("Тип", yw) + "  " +
		fit("Ауд.", rw) + "  " +
		fit("Преподаватель", lw)
	return dimStyle.Render(line)
}

func (m model) viewHeader() string {
	return m.titleBar() + "\n" + m.weekBar() + "\n" + m.columnHeader()
}

func (m model) viewFooter(off, maxScroll int) string {
	help := " h/l ←/→ неделя   j/k ↑/↓ скролл   t сегодня   s поиск   r обновить   q выход"
	if maxScroll > 0 {
		help += fmt.Sprintf("   [%d/%d]", off, maxScroll)
	}
	return helpStyle.Width(m.barWidth()).Render(help)
}

func (m model) lessonRow(l Lesson) string {
	tw, dw, yw, rw, lw := m.colWidths()

	disc := l.Discipline
	if l.SubGroup != "" {
		disc += "  · " + l.SubGroup
	}

	room := l.Auditorium
	if room == "" {
		room = l.Building
	}

	timeStr := fit(l.BeginLesson+"–"+l.EndLesson, tw)
	discStr := fit(disc, dw)
	typeStr := fit(shortKind(l.KindOfWork), yw)
	roomStr := fit(room, rw)
	lecStr := fit(l.LecturerTitle, lw)

	return "  " +
		timeStyle.Render(timeStr) + "  " +
		discStr + "  " +
		kindStyle(l.KindOfWork).Render(typeStr) + "  " +
		roomStyle.Render(roomStr) + "  " +
		lecStyle.Render(lecStr)
}

func (m model) scheduleLines() []string {
	byDate := map[string][]Lesson{}
	for _, l := range m.lessons {
		byDate[l.Date] = append(byDate[l.Date], l)
	}
	for _, v := range byDate {
		sort.SliceStable(v, func(i, j int) bool {
			return v[i].BeginLesson < v[j].BeginLesson
		})
	}

	today := time.Now().Format("2006.01.02")
	var lines []string
	for d := 0; d < 7; d++ {
		day := m.weekStart.AddDate(0, 0, d)
		date := day.Format("2006.01.02")

		title := fmt.Sprintf("%s, %s", ruWeekday(day), day.Format("02.01"))
		if date == today {
			title += "  (сегодня)"
		}
		lines = append(lines, dayStyle.Render(" "+title))

		ls := byDate[date]
		if len(ls) == 0 {
			lines = append(lines, "   "+dimStyle.Render("пар нет"))
			lines = append(lines, "")
			continue
		}
		for _, l := range ls {
			lines = append(lines, m.lessonRow(l))
		}
		lines = append(lines, "")
	}
	return lines
}

func (m model) viewSchedule() string {
	header := m.viewHeader()
	body := m.scheduleLines()

	visible := m.viewportHeight()
	// footer width may change with the scroll indicator; use the widest form
	footer := m.viewFooter(0, len(body))
	visible = m.height - lipgloss.Height(header) - lipgloss.Height(footer)
	if visible < 3 {
		visible = 3
	}

	maxScroll := len(body) - visible
	if maxScroll < 0 {
		maxScroll = 0
	}
	off := m.scroll
	if off > maxScroll {
		off = maxScroll
	}
	if off < 0 {
		off = 0
	}
	footer = m.viewFooter(off, maxScroll)

	var b strings.Builder
	b.WriteString(header)
	b.WriteString("\n")
	for i := 0; i < visible; i++ {
		if off+i < len(body) {
			b.WriteString(body[off+i])
		}
		b.WriteString("\n")
	}
	b.WriteString(footer)
	return b.String()
}

func (m model) viewLoading() string {
	msg := fmt.Sprintf("%s  Загрузка расписания…", m.spinner.View())
	body := lipgloss.NewStyle().MarginTop(3).MarginLeft(2).Render(msg)
	return m.titleBar() + "\n" + m.weekBar() + "\n\n" + body +
		"\n\n" + dimStyle.Render("  q — выход")
}

func (m model) viewError() string {
	text := "Ошибка"
	if m.err != nil {
		text = m.err.Error()
	}
	body := lipgloss.NewStyle().MarginTop(3).MarginLeft(2).Render(errStyle.Render("✗ " + text))
	return m.titleBar() + "\n" + m.weekBar() + "\n" + body +
		"\n\n" + dimStyle.Render("  r — повторить   s — поиск   q — выход")
}

func (m model) viewSearch() string {
	typeLabel := "группы"
	if m.searchType == "lecturer" {
		typeLabel = "преподавателя"
	}

	var b strings.Builder
	b.WriteString(m.titleBar())
	b.WriteString("\n")
	b.WriteString(weekBarStyle.Width(m.barWidth()).Render(
		fmt.Sprintf(" Поиск %s", typeLabel)))
	b.WriteString("\n\n")
	b.WriteString("  " + m.input.View())
	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render("  Tab — переключить группу/преподавателя · ↑/↓ — выбор · Enter — ОК · Esc — назад"))
	b.WriteString("\n\n")

	if m.err != nil {
		b.WriteString("  " + errStyle.Render(m.err.Error()))
		b.WriteString("\n")
	}

	if len(m.results) == 0 {
		b.WriteString("  " + dimStyle.Render("ничего не найдено"))
		b.WriteString("\n")
		return b.String()
	}

	listH := m.height - 10
	if listH < 3 {
		listH = 3
	}
	start := 0
	if m.cursor >= start+listH {
		start = m.cursor - listH + 1
	}
	end := start + listH
	if end > len(m.results) {
		end = len(m.results)
	}

	for i := start; i < end; i++ {
		r := m.results[i]
		plain := cut(r.Label+"  "+r.Description, m.width-6)
		if i == m.cursor {
			b.WriteString(selStyle.Render(" > " + plain))
		} else {
			b.WriteString("   " + plain)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func (m model) View() string {
	switch m.st {
	case stateSearch:
		return m.viewSearch()
	case stateLoading:
		return m.viewLoading()
	case stateError:
		return m.viewError()
	default:
		return m.viewSchedule()
	}
}
