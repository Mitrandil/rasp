package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

// ---------- test helpers ----------

// fakeAPI is a controllable ScheduleAPI used by the TUI tests.
type fakeAPI struct {
	searchFn func(ctx context.Context, term, typ string) ([]SearchResult, error)
	groupFn  func(ctx context.Context, id int, start, finish time.Time) ([]Lesson, error)
	lectFn   func(ctx context.Context, id int, start, finish time.Time) ([]Lesson, error)
}

func (f fakeAPI) Search(ctx context.Context, term, typ string) ([]SearchResult, error) {
	if f.searchFn != nil {
		return f.searchFn(ctx, term, typ)
	}
	return nil, nil
}

func (f fakeAPI) GroupSchedule(ctx context.Context, id int, start, finish time.Time) ([]Lesson, error) {
	if f.groupFn != nil {
		return f.groupFn(ctx, id, start, finish)
	}
	return nil, nil
}

func (f fakeAPI) LecturerSchedule(ctx context.Context, id int, start, finish time.Time) ([]Lesson, error) {
	if f.lectFn != nil {
		return f.lectFn(ctx, id, start, finish)
	}
	return nil, nil
}

func runeKey(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func specialKey(t tea.KeyType) tea.KeyMsg {
	return tea.KeyMsg{Type: t}
}

func spinnerTick() tea.Msg {
	return spinner.TickMsg{}
}

func testWeek() time.Time {
	return time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC)
}

func sampleLessons() []Lesson {
	return []Lesson{
		{
			Date: "2026.12.07", DayOfWeekString: "Пн",
			BeginLesson: "09:40", EndLesson: "11:10",
			Discipline: "Физика", KindOfWork: "Лекция",
			Auditorium: "6-429", Building: "УЛК-6", LecturerTitle: "ПЕТРОВ П.П.",
		},
		{
			Date: "2026.12.11", DayOfWeekString: "Пт",
			BeginLesson: "13:15", EndLesson: "14:45",
			Discipline: "Иностранный язык", KindOfWork: "Практические занятия",
			Auditorium: "8-320", Building: "УЛК-8", LecturerTitle: "ИВАНОВА И.И.",
			SubGroup: "ТЕСТ-101/1", TypeOfContingent: 1,
		},
	}
}

// ---------- pure helpers ----------

func TestFit(t *testing.T) {
	if got := fit("abc", 5); got != "abc  " {
		t.Fatalf("fit pad = %q", got)
	}
	if got := fit("abcdef", 4); got != "abc…" {
		t.Fatalf("fit trunc = %q", got)
	}
	if got := fit("abc", 0); got != "" {
		t.Fatalf("fit zero = %q", got)
	}
	if got := fit("abc", 1); got != "…" {
		t.Fatalf("fit one = %q", got)
	}
	// Cyrillic runes must count as single cells.
	if got := fit("абв", 4); got != "абв " {
		t.Fatalf("fit cyrillic = %q", got)
	}
}

func TestCut(t *testing.T) {
	if got := cut("abc", 5); got != "abc" {
		t.Fatalf("cut keeps short = %q", got)
	}
	if got := cut("abcdef", 4); got != "abc…" {
		t.Fatalf("cut trunc = %q", got)
	}
	if got := cut("abc", 0); got != "" {
		t.Fatalf("cut zero = %q", got)
	}
	if got := cut("abc", 1); got != "…" {
		t.Fatalf("cut one = %q", got)
	}
}

func TestMondayOf(t *testing.T) {
	want := time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC)

	thu := time.Date(2026, time.December, 10, 15, 0, 0, 0, time.UTC)
	if got := mondayOf(thu); !got.Equal(want) {
		t.Fatalf("mondayOf(thu) = %v, want %v", got, want)
	}
	// A Sunday must map to the previous Monday, not the next one.
	sun := time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC)
	if got := mondayOf(sun); !got.Equal(want) {
		t.Fatalf("mondayOf(sun) = %v, want %v", got, want)
	}
	// A Monday maps to itself.
	mon := time.Date(2026, time.December, 7, 8, 30, 0, 0, time.UTC)
	if got := mondayOf(mon); !got.Equal(want) {
		t.Fatalf("mondayOf(mon) = %v, want %v", got, want)
	}
}

func TestRuWeekday(t *testing.T) {
	week := []string{"Вс", "Пн", "Вт", "Ср", "Чт", "Пт", "Сб"}
	for i, want := range week {
		day := time.Date(2026, time.December, 6+i, 0, 0, 0, 0, time.UTC)
		if got := ruWeekday(day); got != want {
			t.Fatalf("ruWeekday(%v) = %q, want %q", day, got, want)
		}
	}
}

func TestShortKind(t *testing.T) {
	cases := map[string]string{
		"Практические занятия": "Практ.",
		"Лабораторные работы":  "Лаб.",
		"Лекция":               "Лекция",
		"":                     "—",
		"Зачёт":                "Зачёт",
	}
	for in, want := range cases {
		if got := shortKind(in); got != want {
			t.Fatalf("shortKind(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestColWidths(t *testing.T) {
	m := model{width: 20}
	tw, dw, yw, rw, lw := m.colWidths()
	if tw <= 0 || dw <= 0 || yw <= 0 || rw <= 0 || lw <= 0 {
		t.Fatalf("bad widths: %d %d %d %d %d", tw, dw, yw, rw, lw)
	}
	if dw < 16 {
		t.Fatalf("discipline width = %d, want >= 16", dw)
	}
}

func TestBarWidth(t *testing.T) {
	if got := (model{width: 0}).barWidth(); got != 20 {
		t.Fatalf("barWidth(0) = %d, want 20", got)
	}
	if got := (model{width: 80}).barWidth(); got != 78 {
		t.Fatalf("barWidth(80) = %d, want 78", got)
	}
}

func TestViewportHeightFloor(t *testing.T) {
	m := model{width: 80, height: 2}
	if got := m.viewportHeight(); got < 3 {
		t.Fatalf("viewportHeight = %d, want >= 3", got)
	}
}

// ---------- rendering ----------

func TestLessonRow(t *testing.T) {
	m := model{width: 140}
	row := m.lessonRow(Lesson{
		BeginLesson: "09:40", EndLesson: "11:10",
		Discipline: "Физика", KindOfWork: "Лекция",
		Auditorium: "6-429", Building: "УЛК-6",
		LecturerTitle: "ПЕТРОВ П.П.",
	})
	for _, want := range []string{"09:40–11:10", "Физика", "Лекция", "6-429", "ПЕТРОВ П.П."} {
		if !strings.Contains(row, want) {
			t.Fatalf("row missing %q:\n%s", want, row)
		}
	}
}

func TestLessonRowFallsBackToBuilding(t *testing.T) {
	m := model{width: 140}
	row := m.lessonRow(Lesson{Discipline: "X", Auditorium: "", Building: "УЛК-6"})
	if !strings.Contains(row, "УЛК-6") {
		t.Fatalf("row should fall back to building:\n%s", row)
	}
}

func TestLessonRowShowsSubGroup(t *testing.T) {
	m := model{width: 140}
	row := m.lessonRow(Lesson{Discipline: "X", SubGroup: "ТЕСТ-101/1"})
	if !strings.Contains(row, "ТЕСТ-101/1") {
		t.Fatalf("row should include subgroup:\n%s", row)
	}
}

func TestLessonRowTruncatesLongDiscipline(t *testing.T) {
	m := model{width: 60}
	long := strings.Repeat("Дисциплина", 20)
	row := m.lessonRow(Lesson{Discipline: long})
	if !strings.Contains(row, "…") {
		t.Fatalf("long discipline should be truncated:\n%s", row)
	}
}

func TestScheduleLinesSortedWithinDay(t *testing.T) {
	m := model{
		width:     120,
		weekStart: testWeek(),
		lessons: []Lesson{
			{Date: "2026.12.07", BeginLesson: "11:10", Discipline: "Поздняя"},
			{Date: "2026.12.07", BeginLesson: "09:40", Discipline: "Ранняя"},
		},
	}
	out := strings.Join(m.scheduleLines(), "\n")
	if strings.Index(out, "Ранняя") > strings.Index(out, "Поздняя") {
		t.Fatalf("lessons are not sorted by start time:\n%s", out)
	}
}

func TestScheduleLinesEmptyDays(t *testing.T) {
	m := model{
		width:     120,
		weekStart: testWeek(),
		lessons:   []Lesson{{Date: "2026.12.07", BeginLesson: "09:40", Discipline: "Физика"}},
	}
	out := strings.Join(m.scheduleLines(), "\n")
	if !strings.Contains(out, "Пн, 07.12") {
		t.Fatalf("week day header missing:\n%s", out)
	}
	if got := strings.Count(out, "пар нет"); got != 6 {
		t.Fatalf("empty-day count = %d, want 6:\n%s", got, out)
	}
}

func TestScheduleLinesEmptyWeek(t *testing.T) {
	m := model{width: 120, weekStart: testWeek()}
	out := strings.Join(m.scheduleLines(), "\n")
	if got := strings.Count(out, "пар нет"); got != 7 {
		t.Fatalf("empty-day count = %d, want 7:\n%s", got, out)
	}
}

func TestScheduleLinesTodayMarker(t *testing.T) {
	m := model{
		width:     120,
		weekStart: mondayOf(time.Now()),
		lessons: []Lesson{{
			Date: time.Now().Format("2006.01.02"), BeginLesson: "09:40", Discipline: "Физика",
		}},
	}
	out := strings.Join(m.scheduleLines(), "\n")
	if !strings.Contains(out, "(сегодня)") {
		t.Fatalf("today marker missing:\n%s", out)
	}
}

func TestTitleBar(t *testing.T) {
	if got := (model{width: 80}).titleBar(); !strings.Contains(got, "—") || !strings.Contains(got, "группа") {
		t.Fatalf("nil cfg title = %q", got)
	}
	group := model{width: 80, cfg: &Config{Type: "group", ID: 1, Label: "ТЕСТ-101"}}
	if got := group.titleBar(); !strings.Contains(got, "ТЕСТ-101") || !strings.Contains(got, "группа") {
		t.Fatalf("group title = %q", got)
	}
	lect := model{width: 80, cfg: &Config{Type: "lecturer", ID: 1, Label: "Иванов И.И."}}
	if got := lect.titleBar(); !strings.Contains(got, "преподаватель") {
		t.Fatalf("lecturer title = %q", got)
	}
}

func TestWeekBar(t *testing.T) {
	m := model{width: 80, weekStart: testWeek()}
	if got := m.weekBar(); !strings.Contains(got, "07.12 – 13.12.2026") {
		t.Fatalf("weekBar = %q", got)
	}
}

func TestColumnHeader(t *testing.T) {
	m := model{width: 100}
	header := m.columnHeader()
	for _, want := range []string{"Время", "Дисциплина", "Тип", "Ауд.", "Преподаватель"} {
		if !strings.Contains(header, want) {
			t.Fatalf("column header missing %q:\n%s", want, header)
		}
	}
}

func TestViewFooterScrollIndicator(t *testing.T) {
	m := model{width: 80}
	if got := m.viewFooter(0, 0); strings.Contains(got, "[") {
		t.Fatalf("footer should have no indicator when maxScroll=0: %q", got)
	}
	if got := m.viewFooter(2, 5); !strings.Contains(got, "[2/5]") {
		t.Fatalf("footer missing scroll indicator: %q", got)
	}
}

func TestViewsDoNotPanic(t *testing.T) {
	m := newModel(fakeAPI{}, &Config{Type: "group", ID: 42, Label: "ТЕСТ-101"})
	m.width, m.height = 100, 30
	m.weekStart = testWeek()
	m.lessons = sampleLessons()

	for name, st := range map[string]state{
		"schedule": stateSchedule,
		"loading":  stateLoading,
		"error":    stateError,
		"search":   stateSearch,
	} {
		m.st = st
		m.err = nil
		if out := m.View(); out == "" {
			t.Fatalf("%s view is empty", name)
		}
	}
}

func TestViewScheduleScrollClamp(t *testing.T) {
	var lessons []Lesson
	for i := 0; i < 40; i++ {
		lessons = append(lessons, Lesson{
			Date: "2026.12.07", BeginLesson: "09:40", Discipline: "Физика",
		})
	}
	m := model{width: 100, height: 24, st: stateSchedule, weekStart: testWeek(), lessons: lessons}
	m.scroll = 1 << 20
	out := m.View()
	if out == "" {
		t.Fatal("schedule view is empty")
	}
	if !strings.Contains(out, "[") {
		t.Fatalf("expected a scroll indicator in the footer:\n%s", out)
	}
}

func TestViewSearchRenders(t *testing.T) {
	m := newModel(fakeAPI{}, nil)
	m.width, m.height = 80, 20

	if out := m.View(); !strings.Contains(out, "ничего не найдено") {
		t.Fatalf("empty search view:\n%s", out)
	}

	m.searchType = "lecturer"
	if out := m.View(); !strings.Contains(out, "преподавателя") {
		t.Fatalf("lecturer search label missing:\n%s", out)
	}

	m.err = errors.New("сеть недоступна")
	if out := m.View(); !strings.Contains(out, "сеть недоступна") {
		t.Fatalf("search error missing:\n%s", out)
	}

	m.err = nil
	for i := 0; i < 30; i++ {
		m.results = append(m.results, SearchResult{ID: i, Label: "ТЕСТ", Description: "гр."})
	}
	m.cursor = 29
	out := m.View()
	if !strings.Contains(out, "ТЕСТ") {
		t.Fatalf("search results missing:\n%s", out)
	}
}

func TestViewErrorFallsBack(t *testing.T) {
	m := model{width: 80, height: 20, st: stateError}
	if out := m.View(); !strings.Contains(out, "Ошибка") {
		t.Fatalf("error view fallback text missing:\n%s", out)
	}
}

// ---------- state machine ----------

func TestNewModelStates(t *testing.T) {
	loaded := newModel(fakeAPI{}, &Config{Type: "group", ID: 1, Label: "X"})
	if loaded.st != stateLoading || loaded.loadSeq != 1 {
		t.Fatalf("with cfg: st=%v seq=%d", loaded.st, loaded.loadSeq)
	}
	empty := newModel(fakeAPI{}, nil)
	if empty.st != stateSearch {
		t.Fatalf("without cfg: st=%v, want search", empty.st)
	}
}

func TestInitCommands(t *testing.T) {
	if cmd := newModel(fakeAPI{}, &Config{Type: "group", ID: 1, Label: "X"}).Init(); cmd == nil {
		t.Fatal("loading Init returned nil command")
	}
	if cmd := newModel(fakeAPI{}, nil).Init(); cmd == nil {
		t.Fatal("search Init returned nil command")
	}
}

func TestWindowSizeMsg(t *testing.T) {
	m := newModel(fakeAPI{}, nil)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	nm := next.(model)
	if nm.width != 120 || nm.height != 40 {
		t.Fatalf("size = %dx%d", nm.width, nm.height)
	}
}

func TestSpinnerOnlyWhileLoading(t *testing.T) {
	m := newModel(fakeAPI{}, &Config{Type: "group", ID: 1, Label: "X"})
	m.st = stateLoading
	if _, cmd := m.Update(spinnerTick()); cmd == nil {
		t.Fatal("spinner tick should return a command while loading")
	}
	m.st = stateSchedule
	if _, cmd := m.Update(spinnerTick()); cmd != nil {
		t.Fatal("spinner tick should be ignored outside loading")
	}
}

func TestLessonsMsgStaleIgnored(t *testing.T) {
	m := newModel(fakeAPI{}, &Config{Type: "group", ID: 1, Label: "X"})
	m.st = stateLoading
	m.loadSeq = 5
	next, _ := m.Update(lessonsMsg{seq: 4, lessons: []Lesson{{Discipline: "stale"}}})
	nm := next.(model)
	if nm.st != stateLoading || len(nm.lessons) != 0 {
		t.Fatalf("stale response applied: st=%v lessons=%+v", nm.st, nm.lessons)
	}
}

func TestLessonsMsgSuccess(t *testing.T) {
	m := newModel(fakeAPI{}, &Config{Type: "group", ID: 1, Label: "X"})
	m.st = stateLoading
	m.loadSeq = 2
	m.scroll = 10
	week := testWeek()
	next, _ := m.Update(lessonsMsg{seq: 2, week: week, lessons: sampleLessons()})
	nm := next.(model)
	if nm.st != stateSchedule {
		t.Fatalf("st = %v, want schedule", nm.st)
	}
	if len(nm.lessons) != 2 || nm.scroll != 0 || !nm.weekStart.Equal(week) {
		t.Fatalf("state not applied: %+v", nm)
	}
}

func TestLessonsMsgError(t *testing.T) {
	m := newModel(fakeAPI{}, &Config{Type: "group", ID: 1, Label: "X"})
	m.st = stateLoading
	m.loadSeq = 3
	next, _ := m.Update(lessonsMsg{seq: 3, err: errors.New("boom")})
	nm := next.(model)
	if nm.st != stateError || nm.err == nil {
		t.Fatalf("st=%v err=%v, want error state", nm.st, nm.err)
	}
}

func TestSearchMsgHandling(t *testing.T) {
	results := []SearchResult{{ID: 1, Label: "ТЕСТ-101", Type: "group"}}

	t.Run("stale seq", func(t *testing.T) {
		m := newModel(fakeAPI{}, nil)
		m.searchSeq = 5
		next, _ := m.Update(searchMsg{seq: 4, typ: "group", results: results})
		if got := next.(model).results; len(got) != 0 {
			t.Fatalf("stale response applied: %+v", got)
		}
	})

	t.Run("wrong type", func(t *testing.T) {
		m := newModel(fakeAPI{}, nil)
		m.searchSeq = 5
		m.searchType = "group"
		next, _ := m.Update(searchMsg{seq: 5, typ: "lecturer", results: results})
		if got := next.(model).results; len(got) != 0 {
			t.Fatalf("wrong-type response applied: %+v", got)
		}
	})

	t.Run("success", func(t *testing.T) {
		m := newModel(fakeAPI{}, nil)
		m.searchSeq = 5
		m.searchType = "group"
		m.cursor = 3
		next, _ := m.Update(searchMsg{seq: 5, typ: "group", results: results})
		nm := next.(model)
		if len(nm.results) != 1 || nm.cursor != 0 {
			t.Fatalf("results not applied: %+v", nm)
		}
	})

	t.Run("error", func(t *testing.T) {
		m := newModel(fakeAPI{}, nil)
		m.searchSeq = 5
		m.searchType = "group"
		next, _ := m.Update(searchMsg{seq: 5, typ: "group", err: errors.New("boom")})
		if next.(model).err == nil {
			t.Fatal("search error not recorded")
		}
	})
}

// ---------- key handling ----------

func TestKeyCtrlCQuits(t *testing.T) {
	for _, st := range []state{stateSchedule, stateLoading, stateError, stateSearch} {
		m := newModel(fakeAPI{}, nil)
		m.st = st
		_, cmd := m.Update(specialKey(tea.KeyCtrlC))
		if !isQuit(cmd) {
			t.Fatalf("ctrl+c did not quit in state %v", st)
		}
	}
}

func TestKeyQuitStates(t *testing.T) {
	for _, st := range []state{stateSchedule, stateLoading, stateError} {
		m := newModel(fakeAPI{}, &Config{Type: "group", ID: 1, Label: "X"})
		m.st = st
		_, cmd := m.Update(runeKey('q'))
		if !isQuit(cmd) {
			t.Fatalf("q did not quit in state %v", st)
		}
	}
}

func TestKeyScheduleWeekNavigation(t *testing.T) {
	base := testWeek()
	cases := map[string]time.Time{
		"h":     base.AddDate(0, 0, -7),
		"left":  base.AddDate(0, 0, -7),
		"l":     base.AddDate(0, 0, 7),
		"right": base.AddDate(0, 0, 7),
	}
	for key, want := range cases {
		m := newModel(fakeAPI{}, &Config{Type: "group", ID: 1, Label: "X"})
		m.st = stateSchedule
		m.weekStart = base

		var msg tea.KeyMsg
		switch key {
		case "h":
			msg = runeKey('h')
		case "l":
			msg = runeKey('l')
		case "left":
			msg = specialKey(tea.KeyLeft)
		case "right":
			msg = specialKey(tea.KeyRight)
		}
		next, _ := m.Update(msg)
		nm := next.(model)
		if !nm.weekStart.Equal(want) {
			t.Fatalf("%s: weekStart = %v, want %v", key, nm.weekStart, want)
		}
		if nm.st != stateLoading {
			t.Fatalf("%s: st = %v, want loading", key, nm.st)
		}
	}
}

func TestKeyScheduleTodayAndRefresh(t *testing.T) {
	m := newModel(fakeAPI{}, &Config{Type: "group", ID: 1, Label: "X"})
	m.st = stateSchedule
	m.weekStart = testWeek()
	next, _ := m.Update(runeKey('t'))
	if got := next.(model).weekStart; !got.Equal(mondayOf(time.Now())) {
		t.Fatalf("t: weekStart = %v", got)
	}

	m.st = stateSchedule
	m.weekStart = testWeek()
	next, _ = m.Update(runeKey('r'))
	if nm := next.(model); nm.st != stateLoading {
		t.Fatalf("r: st = %v, want loading", nm.st)
	}
}

func TestKeyScheduleScroll(t *testing.T) {
	cases := map[string]struct {
		start, want int
	}{
		"j":    {0, 1},
		"down": {0, 1},
		"k":    {2, 1},
		"up":   {2, 1},
		"g":    {5, 0},
		"home": {5, 0},
		"G":    {0, 1 << 20},
		"end":  {0, 1 << 20},
	}
	for key, c := range cases {
		m := newModel(fakeAPI{}, &Config{Type: "group", ID: 1, Label: "X"})
		m.st = stateSchedule
		m.width, m.height = 100, 24
		m.scroll = c.start

		var msg tea.KeyMsg
		switch key {
		case "j":
			msg = runeKey('j')
		case "k":
			msg = runeKey('k')
		case "g":
			msg = runeKey('g')
		case "G":
			msg = runeKey('G')
		case "down":
			msg = specialKey(tea.KeyDown)
		case "up":
			msg = specialKey(tea.KeyUp)
		case "home":
			msg = specialKey(tea.KeyHome)
		case "end":
			msg = specialKey(tea.KeyEnd)
		}
		next, _ := m.Update(msg)
		if got := next.(model).scroll; got != c.want {
			t.Fatalf("%s: scroll = %d, want %d", key, got, c.want)
		}
	}
}

func TestKeySchedulePageScroll(t *testing.T) {
	m := newModel(fakeAPI{}, &Config{Type: "group", ID: 1, Label: "X"})
	m.st = stateSchedule
	m.width, m.height = 100, 24

	next, _ := m.Update(specialKey(tea.KeyPgDown))
	page := next.(model).scroll
	if page <= 0 {
		t.Fatalf("pgdown: scroll = %d, want > 0", page)
	}

	m.scroll = page + 5
	next, _ = m.Update(specialKey(tea.KeyPgUp))
	if got := next.(model).scroll; got != 5 {
		t.Fatalf("pgup: scroll = %d, want 5", got)
	}
}

func TestKeyScheduleEnterSearch(t *testing.T) {
	m := newModel(fakeAPI{}, &Config{Type: "lecturer", ID: 7, Label: "Иванов И.И."})
	m.st = stateSchedule
	next, cmd := m.Update(runeKey('s'))
	nm := next.(model)
	if nm.st != stateSearch {
		t.Fatalf("st = %v, want search", nm.st)
	}
	if nm.searchType != "lecturer" {
		t.Fatalf("searchType = %q, want lecturer", nm.searchType)
	}
	if nm.input.Value() != "" || len(nm.results) != 0 {
		t.Fatalf("search state not reset: %+v", nm)
	}
	if cmd == nil {
		t.Fatal("entering search should issue a search command")
	}
}

func TestKeyErrorRetryAndSearch(t *testing.T) {
	m := newModel(fakeAPI{}, &Config{Type: "group", ID: 1, Label: "X"})
	m.st = stateError
	next, _ := m.Update(runeKey('r'))
	if got := next.(model).st; got != stateLoading {
		t.Fatalf("r in error: st = %v, want loading", got)
	}

	m.st = stateError
	next, _ = m.Update(runeKey('s'))
	if got := next.(model).st; got != stateSearch {
		t.Fatalf("s in error: st = %v, want search", got)
	}
}

func TestKeySearchEscape(t *testing.T) {
	t.Run("with config", func(t *testing.T) {
		m := newModel(fakeAPI{}, &Config{Type: "group", ID: 1, Label: "X"})
		m.st = stateSearch
		next, cmd := m.Update(specialKey(tea.KeyEsc))
		if got := next.(model).st; got != stateSchedule {
			t.Fatalf("st = %v, want schedule", got)
		}
		if cmd != nil {
			t.Fatal("escape should not quit when a config exists")
		}
	})

	t.Run("without config", func(t *testing.T) {
		m := newModel(fakeAPI{}, nil)
		_, cmd := m.Update(specialKey(tea.KeyEsc))
		if !isQuit(cmd) {
			t.Fatal("escape should quit when no config exists")
		}
	})
}

func TestKeySearchTabTogglesType(t *testing.T) {
	m := newModel(fakeAPI{}, nil)
	m.st = stateSearch
	m.searchType = "group"
	m.results = []SearchResult{{ID: 1, Label: "X", Type: "group"}}
	m.cursor = 1

	next, cmd := m.Update(specialKey(tea.KeyTab))
	nm := next.(model)
	if nm.searchType != "lecturer" {
		t.Fatalf("searchType = %q, want lecturer", nm.searchType)
	}
	if nm.results != nil || nm.cursor != 0 {
		t.Fatalf("results not reset: %+v", nm)
	}
	if cmd == nil {
		t.Fatal("tab should issue a search command")
	}
}

func TestKeySearchCursorBounds(t *testing.T) {
	m := newModel(fakeAPI{}, nil)
	m.st = stateSearch
	m.results = []SearchResult{{ID: 1}, {ID: 2}, {ID: 3}}
	m.cursor = 0

	next, _ := m.Update(specialKey(tea.KeyUp))
	if got := next.(model).cursor; got != 0 {
		t.Fatalf("cursor = %d, want 0 (upper bound)", got)
	}

	m.cursor = 2
	next, _ = m.Update(specialKey(tea.KeyDown))
	if got := next.(model).cursor; got != 2 {
		t.Fatalf("cursor = %d, want 2 (lower bound)", got)
	}
}

func TestKeySearchTyping(t *testing.T) {
	m := newModel(fakeAPI{}, nil)
	m.st = stateSearch
	m.input.Focus()

	next, cmd := m.Update(runeKey('а'))
	nm := next.(model)
	if got := nm.input.Value(); got != "а" {
		t.Fatalf("input = %q, want %q", got, "а")
	}
	if nm.searchSeq != m.searchSeq+1 {
		t.Fatalf("searchSeq = %d, want %d", nm.searchSeq, m.searchSeq+1)
	}
	if cmd == nil {
		t.Fatal("typing should issue a search command")
	}
}

func TestKeySearchEnterSelectsResult(t *testing.T) {
	withTempConfigDir(t)
	m := newModel(fakeAPI{}, nil)
	m.st = stateSearch
	m.searchSeq = 1
	m.results = []SearchResult{{ID: 9, Label: "ТЕСТ-101", Type: "group"}}
	m.cursor = 0

	next, _ := m.Update(specialKey(tea.KeyEnter))
	nm := next.(model)
	if nm.cfg == nil || nm.cfg.ID != 9 || nm.cfg.Label != "ТЕСТ-101" || nm.cfg.Type != "group" {
		t.Fatalf("cfg = %+v", nm.cfg)
	}
	if nm.st != stateLoading {
		t.Fatalf("st = %v, want loading", nm.st)
	}

	got, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if got == nil || got.ID != 9 {
		t.Fatalf("persisted config = %+v", got)
	}
}

func TestKeySearchUnhandledRune(t *testing.T) {
	// Unhandled keys must not change the model state.
	m := newModel(fakeAPI{}, nil)
	m.st = stateSearch
	next, _ := m.Update(runeKey('я'))
	if next.(model).st != stateSearch {
		t.Fatal("search state changed on a plain rune")
	}
}

// ---------- commands ----------

func TestLoadCmdGroup(t *testing.T) {
	var gotID int
	var gotStart, gotFinish time.Time
	f := fakeAPI{groupFn: func(ctx context.Context, id int, start, finish time.Time) ([]Lesson, error) {
		gotID = id
		gotStart, gotFinish = start, finish
		return []Lesson{{Discipline: "Физика"}}, nil
	}}

	week := testWeek()
	cmd := loadCmd(f, &Config{Type: "group", ID: 42, Label: "X"}, week, 3)
	msg, ok := cmd().(lessonsMsg)
	if !ok {
		t.Fatal("unexpected message type")
	}
	if msg.err != nil || len(msg.lessons) != 1 {
		t.Fatalf("msg = %+v", msg)
	}
	if msg.seq != 3 || !msg.week.Equal(week) {
		t.Fatalf("seq=%d week=%v", msg.seq, msg.week)
	}
	if gotID != 42 || !gotStart.Equal(week) || !gotFinish.Equal(week.AddDate(0, 0, 6)) {
		t.Fatalf("range = id=%d %v..%v", gotID, gotStart, gotFinish)
	}
}

func TestLoadCmdLecturer(t *testing.T) {
	called := false
	f := fakeAPI{
		groupFn: func(ctx context.Context, id int, start, finish time.Time) ([]Lesson, error) {
			t.Fatal("GroupSchedule must not be called for a lecturer")
			return nil, nil
		},
		lectFn: func(ctx context.Context, id int, start, finish time.Time) ([]Lesson, error) {
			called = true
			return nil, nil
		},
	}

	cmd := loadCmd(f, &Config{Type: "lecturer", ID: 7, Label: "X"}, testWeek(), 1)
	cmd()
	if !called {
		t.Fatal("LecturerSchedule was not called")
	}
}

func TestLoadCmdError(t *testing.T) {
	f := fakeAPI{groupFn: func(ctx context.Context, id int, start, finish time.Time) ([]Lesson, error) {
		return nil, errors.New("boom")
	}}
	for _, typ := range []string{"group", "lecturer"} {
		fa := fakeAPI{
			groupFn: f.groupFn,
			lectFn:  f.groupFn,
		}
		cmd := loadCmd(fa, &Config{Type: typ, ID: 1, Label: "X"}, testWeek(), 1)
		msg := cmd().(lessonsMsg)
		if msg.err == nil {
			t.Fatalf("%s: expected an error", typ)
		}
	}
}

func TestSearchCmd(t *testing.T) {
	var gotTerm, gotType string
	f := fakeAPI{searchFn: func(ctx context.Context, term, typ string) ([]SearchResult, error) {
		gotTerm, gotType = term, typ
		return []SearchResult{{ID: 1, Label: "ТЕСТ-101", Type: "group"}}, nil
	}}

	cmd := searchCmd(f, "ТЕСТ", "group", 9)
	msg, ok := cmd().(searchMsg)
	if !ok {
		t.Fatal("unexpected message type")
	}
	if gotTerm != "ТЕСТ" || gotType != "group" {
		t.Fatalf("query = %q/%q", gotTerm, gotType)
	}
	if msg.seq != 9 || msg.typ != "group" || len(msg.results) != 1 {
		t.Fatalf("msg = %+v", msg)
	}
}

// isQuit reports whether cmd is the Bubble Tea quit command.
func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}
