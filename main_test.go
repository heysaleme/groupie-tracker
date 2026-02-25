package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSplitLocation(t *testing.T) {
	tests := []struct {
		in          string
		wantCity    string
		wantCountry string
	}{
		{"los_angeles-usa", "Los Angeles", "Usa"},
		{"new_york-united_states", "New York", "United States"},
		{"paris", "Paris", ""},
		{"", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			city, country := splitLocation(tt.in)
			if city != tt.wantCity || country != tt.wantCountry {
				t.Fatalf("splitLocation(%q)=(%q,%q) want=(%q,%q)", tt.in, city, country, tt.wantCity, tt.wantCountry)
			}
		})
	}
}

func TestHandleArtistsJSON_OK(t *testing.T) {
	cacheMu.Lock()
	artists = []Artist{
		{ID: 1, Name: "A", CreationDate: 2000, FirstAlbum: "01-01-2001", Members: []string{"m1"}, Image: "img1"},
		{ID: 2, Name: "B", CreationDate: 1990, FirstAlbum: "01-01-1991", Members: []string{"m2"}, Image: "img2"},
	}
	cacheMu.Unlock()

	req := httptest.NewRequest(http.MethodGet, "/api/artists", nil)
	rr := httptest.NewRecorder()

	handleArtistsJSON(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", rr.Code, http.StatusOK, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("Content-Type=%q want application/json", ct)
	}

	var got []APIArtist
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("json unmarshal: %v body=%s", err, rr.Body.String())
	}
	if len(got) != 2 {
		t.Fatalf("len=%d want=2", len(got))
	}
	if got[0].Begin != 2000 || got[0].FirstAlbum != "01-01-2001" {
		t.Fatalf("unexpected mapping: %+v", got[0])
	}
}

func TestHandleEventsJSON_OK(t *testing.T) {
	cacheMu.Lock()
	artists = []Artist{
		{ID: 10, Name: "Muse", CreationDate: 1994, FirstAlbum: "01-01-1999", Members: []string{"x"}, Image: "img"},
	}
	relationsBy = map[int]Relation{
		10: {ID: 10, DatesLocations: map[string][]string{
			"mexico_city-mexico": {"03-10-2019", "15-10-2019"},
		}},
	}
	cacheMu.Unlock()

	req := httptest.NewRequest(http.MethodGet, "/api/events", nil)
	rr := httptest.NewRecorder()

	handleEventsJSON(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", rr.Code, http.StatusOK, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("Content-Type=%q want application/json", ct)
	}

	var evs []APIEvent
	if err := json.Unmarshal(rr.Body.Bytes(), &evs); err != nil {
		t.Fatalf("json unmarshal: %v body=%s", err, rr.Body.String())
	}
	if len(evs) != 2 {
		t.Fatalf("len=%d want=2", len(evs))
	}
	if evs[0].Artist.Name != "Muse" {
		t.Fatalf("unexpected artist: %+v", evs[0].Artist)
	}
	if evs[0].Location.City == "" {
		t.Fatalf("expected city to be filled, got: %+v", evs[0].Location)
	}
	if evs[0].Date.Date == "" {
		t.Fatalf("expected date to be filled, got: %+v", evs[0].Date)
	}
}

func TestHandleSearchJSON_OK(t *testing.T) {
	cacheMu.Lock()
	artists = []Artist{
		{ID: 1, Name: "Metallica", CreationDate: 1981, FirstAlbum: "01-01-1983", Members: []string{"a"}, Image: "img"},
		{ID: 2, Name: "ABBA", CreationDate: 1972, FirstAlbum: "01-01-1973", Members: []string{"b"}, Image: "img"},
	}
	cacheMu.Unlock()

	req := httptest.NewRequest(http.MethodGet, "/search?q=abba", nil)
	rr := httptest.NewRecorder()

	handleSearchJSON(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", rr.Code, http.StatusOK, rr.Body.String())
	}

	var got []APIArtist
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("json unmarshal: %v body=%s", err, rr.Body.String())
	}
	if len(got) != 1 || got[0].ID != 2 {
		t.Fatalf("unexpected result: %+v", got)
	}
}

func TestHandleArtist_NotFound(t *testing.T) {
	tmpl = template.Must(template.New("artist.html").Parse(`{{.Artist.Name}}`))

	cacheMu.Lock()
	artists = []Artist{{ID: 1, Name: "A"}}
	cacheMu.Unlock()

	req := httptest.NewRequest(http.MethodGet, "/artist/999", nil)
	rr := httptest.NewRecorder()

	handleArtist(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("status=%d want=%d body=%s", rr.Code, http.StatusNotFound, rr.Body.String())
	}
}

func TestHandleArtist_OK(t *testing.T) {
	tmpl = template.Must(template.New("artist.html").Parse(`OK {{.Artist.Name}}`))

	cacheMu.Lock()
	artists = []Artist{{ID: 7, Name: "Muse"}}
	relationsBy = map[int]Relation{}
	cacheMu.Unlock()

	req := httptest.NewRequest(http.MethodGet, "/artist/7", nil)
	rr := httptest.NewRecorder()

	handleArtist(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", rr.Code, http.StatusOK, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "OK Muse") {
		t.Fatalf("unexpected body: %q", rr.Body.String())
	}
}

func TestMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/artists", nil)
	rr := httptest.NewRecorder()
	handleArtistsJSON(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("artists POST status=%d want=%d", rr.Code, http.StatusMethodNotAllowed)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/events", nil)
	rr = httptest.NewRecorder()
	handleEventsJSON(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("events POST status=%d want=%d", rr.Code, http.StatusMethodNotAllowed)
	}

	req = httptest.NewRequest(http.MethodPost, "/search?q=a", nil)
	rr = httptest.NewRecorder()
	handleSearchJSON(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("search POST status=%d want=%d", rr.Code, http.StatusMethodNotAllowed)
	}
}
