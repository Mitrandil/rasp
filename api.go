package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const apiBase = "https://rasp.omgtu.ru/api"

// ScheduleAPI is the subset of the Omsk State Technical University schedule
// API used by the TUI. It lets tests substitute a fake implementation.
type ScheduleAPI interface {
	Search(ctx context.Context, term, typ string) ([]SearchResult, error)
	GroupSchedule(ctx context.Context, id int, start, finish time.Time) ([]Lesson, error)
	LecturerSchedule(ctx context.Context, id int, start, finish time.Time) ([]Lesson, error)
}

// Client is a thin HTTP client for the Omsk State Technical University
// schedule API.
type Client struct {
	http    *http.Client
	baseURL string
}

var _ ScheduleAPI = (*Client)(nil)

func NewClient() *Client {
	return &Client{
		http:    &http.Client{Timeout: 10 * time.Second},
		baseURL: apiBase,
	}
}

// SearchResult is a single entry returned by the /api/search endpoint.
type SearchResult struct {
	ID          int    `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Type        string `json:"type"`
}

// Lesson is a single class from the schedule.
type Lesson struct {
	Date             string `json:"date"`
	DayOfWeek        int    `json:"dayOfWeek"`
	DayOfWeekString  string `json:"dayOfWeekString"`
	BeginLesson      string `json:"beginLesson"`
	EndLesson        string `json:"endLesson"`
	Discipline       string `json:"discipline"`
	KindOfWork       string `json:"kindOfWork"`
	Auditorium       string `json:"auditorium"`
	Building         string `json:"building"`
	LecturerTitle    string `json:"lecturer_title"`
	SubGroup         string `json:"subGroup"`
	Group            string `json:"group"`
	Stream           string `json:"stream"`
	TypeOfContingent int    `json:"typeOfContingent"`
}

// Search looks up groups or lecturers by name. typ must be "group" or
// "lecturer".
func (c *Client) Search(ctx context.Context, term, typ string) ([]SearchResult, error) {
	q := url.Values{}
	q.Set("term", term)
	q.Set("type", typ)
	u := c.baseURL + "/search?" + q.Encode()

	var out []SearchResult
	if err := c.getJSON(ctx, u, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GroupSchedule fetches the schedule for a group within [start, finish].
func (c *Client) GroupSchedule(ctx context.Context, id int, start, finish time.Time) ([]Lesson, error) {
	u := fmt.Sprintf("%s/schedule/group/%d?start=%s&finish=%s&lng=1",
		c.baseURL, id, start.Format("2006.01.02"), finish.Format("2006.01.02"))
	return c.schedule(ctx, u)
}

// LecturerSchedule fetches the schedule for a lecturer within [start, finish].
func (c *Client) LecturerSchedule(ctx context.Context, id int, start, finish time.Time) ([]Lesson, error) {
	u := fmt.Sprintf("%s/schedule/lecturer/%d?start=%s&finish=%s&lng=1",
		c.baseURL, id, start.Format("2006.01.02"), finish.Format("2006.01.02"))
	return c.schedule(ctx, u)
}

func (c *Client) schedule(ctx context.Context, u string) ([]Lesson, error) {
	// The API returns null (or an empty body) when there are no classes.
	// Decode into a slice via a raw buffer so we can treat those as empty.
	var out []Lesson
	if err := c.getJSON(ctx, u, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) getJSON(ctx context.Context, u string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "rasp-cli/1.0")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("нет соединения с API: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("не удалось прочитать ответ: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API вернул статус %d", resp.StatusCode)
	}

	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("некорректный ответ API: %w", err)
	}
	return nil
}
