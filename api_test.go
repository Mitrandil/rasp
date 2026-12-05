package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// newTestClient points a Client at a local test server.
func newTestClient(srv *httptest.Server) *Client {
	hc := srv.Client()
	hc.Timeout = 5 * time.Second
	return &Client{http: hc, baseURL: srv.URL}
}

func TestSearch(t *testing.T) {
	var gotTerm, gotType, gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			t.Errorf("path = %q, want /search", r.URL.Path)
		}
		gotTerm = r.URL.Query().Get("term")
		gotType = r.URL.Query().Get("type")
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(`[{"id":1,"label":"ТЕСТ-101","description":"desc","type":"group"}]`))
	}))
	defer srv.Close()

	got, err := newTestClient(srv).Search(context.Background(), "ТЕСТ", "group")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if gotTerm != "ТЕСТ" || gotType != "group" {
		t.Fatalf("query = term=%q type=%q", gotTerm, gotType)
	}
	if !strings.HasPrefix(gotUA, "rasp-cli/") {
		t.Fatalf("user-agent = %q", gotUA)
	}
	if len(got) != 1 {
		t.Fatalf("results = %+v", got)
	}
	if r := got[0]; r.ID != 1 || r.Label != "ТЕСТ-101" || r.Description != "desc" || r.Type != "group" {
		t.Fatalf("result = %+v", r)
	}
}

func TestSearchEmptyResponses(t *testing.T) {
	cases := map[string]string{
		"empty body":  "",
		"whitespace":  "  \n\t ",
		"null":        "null",
		"empty array": "[]",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(body))
			}))
			defer srv.Close()

			got, err := newTestClient(srv).Search(context.Background(), "", "group")
			if err != nil {
				t.Fatalf("Search: %v", err)
			}
			if len(got) != 0 {
				t.Fatalf("results = %+v, want empty", got)
			}
		})
	}
}

func TestSearchHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	_, err := newTestClient(srv).Search(context.Background(), "x", "group")
	if err == nil || !strings.Contains(err.Error(), "статус 500") {
		t.Fatalf("err = %v, want status error", err)
	}
}

func TestSearchInvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{not json`))
	}))
	defer srv.Close()

	_, err := newTestClient(srv).Search(context.Background(), "x", "group")
	if err == nil || !strings.Contains(err.Error(), "некорректный ответ") {
		t.Fatalf("err = %v, want decode error", err)
	}
}

func TestNetworkError(t *testing.T) {
	c := &Client{http: &http.Client{}, baseURL: "http://127.0.0.1:0"}
	_, err := c.Search(context.Background(), "x", "group")
	if err == nil || !strings.Contains(err.Error(), "нет соединения") {
		t.Fatalf("err = %v, want connection error", err)
	}
}

func TestGroupSchedule(t *testing.T) {
	var gotPath, gotStart, gotFinish string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotStart = r.URL.Query().Get("start")
		gotFinish = r.URL.Query().Get("finish")
		_, _ = w.Write([]byte(`[{
			"date":"2026.12.07","dayOfWeek":1,"dayOfWeekString":"Пн",
			"beginLesson":"09:40","endLesson":"11:10","discipline":"Физика",
			"kindOfWork":"Лекция","auditorium":"6-429","building":"УЛК-6",
			"lecturer_title":"ПЕТРОВ П.П.","subGroup":"","group":"",
			"stream":"","typeOfContingent":2}]`))
	}))
	defer srv.Close()

	start := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	finish := time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
	got, err := newTestClient(srv).GroupSchedule(context.Background(), 42, start, finish)
	if err != nil {
		t.Fatalf("GroupSchedule: %v", err)
	}
	if gotPath != "/schedule/group/42" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotStart != "2026.12.07" || gotFinish != "2026.12.13" {
		t.Fatalf("range = %q..%q", gotStart, gotFinish)
	}
	if len(got) != 1 {
		t.Fatalf("lessons = %+v", got)
	}
	l := got[0]
	if l.Discipline != "Физика" || l.BeginLesson != "09:40" || l.LecturerTitle != "ПЕТРОВ П.П." || l.TypeOfContingent != 2 {
		t.Fatalf("lesson = %+v", l)
	}
}

func TestLecturerSchedule(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`null`))
	}))
	defer srv.Close()

	start := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	got, err := newTestClient(srv).LecturerSchedule(context.Background(), 7, start, start.AddDate(0, 0, 6))
	if err != nil {
		t.Fatalf("LecturerSchedule: %v", err)
	}
	if gotPath != "/schedule/lecturer/7" {
		t.Fatalf("path = %q", gotPath)
	}
	if len(got) != 0 {
		t.Fatalf("lessons = %+v, want empty", got)
	}
}

func TestScheduleNoClasses(t *testing.T) {
	cases := map[string]string{
		"null":        "null",
		"empty body":  "",
		"empty array": "[]",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(body))
			}))
			defer srv.Close()

			start := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
			got, err := newTestClient(srv).GroupSchedule(context.Background(), 1, start, start)
			if err != nil {
				t.Fatalf("GroupSchedule: %v", err)
			}
			if len(got) != 0 {
				t.Fatalf("lessons = %+v, want empty", got)
			}
		})
	}
}

func TestScheduleHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusNotFound)
	}))
	defer srv.Close()

	start := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	_, err := newTestClient(srv).GroupSchedule(context.Background(), 1, start, start)
	if err == nil || !strings.Contains(err.Error(), "статус 404") {
		t.Fatalf("err = %v, want status error", err)
	}
}
