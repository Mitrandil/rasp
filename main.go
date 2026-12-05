package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	dump := flag.Bool("dump", false, "напечатать расписание в stdout и выйти (без TUI)")
	weekFlag := flag.String("week", "", "неделя, содержащая дату YYYY.MM.DD")
	next := flag.Bool("next", false, "следующая неделя (для --dump)")
	prev := flag.Bool("prev", false, "предыдущая неделя (для --dump)")
	flag.Parse()

	week := mondayOf(time.Now())
	if *weekFlag != "" {
		t, err := time.Parse("2006.01.02", *weekFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "неверная дата %q, ожидается YYYY.MM.DD\n", *weekFlag)
			os.Exit(2)
		}
		week = mondayOf(t)
	}
	if *next {
		week = week.AddDate(0, 0, 7)
	}
	if *prev {
		week = week.AddDate(0, 0, -7)
	}

	client := NewClient()

	cfg, err := LoadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "не удалось прочитать конфиг:", err)
		os.Exit(1)
	}

	if *dump {
		if cfg == nil {
			fmt.Fprintln(os.Stderr, "группа не выбрана; запустите программу без --dump, чтобы выбрать её")
			os.Exit(1)
		}
		if err := dumpSchedule(client, cfg, week); err != nil {
			fmt.Fprintln(os.Stderr, "ошибка:", err)
			os.Exit(1)
		}
		return
	}

	m := newModel(client, cfg)
	m.weekStart = week
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "ошибка:", err)
		os.Exit(1)
	}
}

func dumpSchedule(c *Client, cfg *Config, week time.Time) error {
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
	if err != nil {
		return err
	}

	m := newModel(c, cfg)
	m.width = 110
	m.lessons = lessons
	m.weekStart = week

	fmt.Println(m.titleBar())
	fmt.Println(m.weekBar())
	fmt.Println(m.columnHeader())
	fmt.Println()
	for _, line := range m.scheduleLines() {
		fmt.Println(line)
	}
	return nil
}
