package main

import (
	"context"
	"embed"
	"encoding/json"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	artistsURL  = "https://groupietrackers.herokuapp.com/api/artists"
	relationURL = "https://groupietrackers.herokuapp.com/api/relation"
	serverAddr  = ":8080"
	httpTimeout = 8 * time.Second
)

//go:embed templates/*.html
var templatesFS embed.FS

//go:embed static/*
var staticFS embed.FS

var (
	client      = &http.Client{Timeout: httpTimeout}
	tmpl        *template.Template
	cacheMu     sync.RWMutex
	artists     []Artist
	relationsBy = map[int]Relation{}
)

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
}

type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

type APIArtist struct {
	ID         int      `json:"id"`
	Image      string   `json:"image"`
	Name       string   `json:"name"`
	Members    []string `json:"members"`
	Begin      int      `json:"begin"`
	FirstAlbum string   `json:"firstAlbum"`
}

type APIEvent struct {
	Artist   APIArtist `json:"artist"`
	Location struct {
		City    string `json:"city"`
		Country string `json:"country"`
	} `json:"location"`
	Date struct {
		Date string `json:"date"`
	} `json:"date"`
}

type ArtistPage struct {
	Artist Artist
	Events []Event
}

type Event struct {
	Location string
	Date     string
}

func main() {
	var err error
	tmpl, err = template.ParseFS(templatesFS, "templates/*.html")
	if err != nil {
		log.Fatal(err)
	}

	if err := refreshCache(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	staticSub, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))

	mux.HandleFunc("/api/artists", handleArtistsJSON)
	mux.HandleFunc("/api/events", handleEventsJSON)
	mux.HandleFunc("/artist/", handleArtist)
	mux.HandleFunc("/search", handleSearchJSON)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			render(w, "index.html", nil)
			return
		}
		http.NotFound(w, r)
	})

	log.Println("listening on", serverAddr)
	log.Fatal(http.ListenAndServe(serverAddr, mux))
}

func handleArtistsJSON(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cacheMu.RLock()
	defer cacheMu.RUnlock()

	out := make([]APIArtist, 0, len(artists))
	for _, a := range artists {
		out = append(out, APIArtist{
			ID:         a.ID,
			Image:      a.Image,
			Name:       a.Name,
			Members:    a.Members,
			Begin:      a.CreationDate,
			FirstAlbum: a.FirstAlbum,
		})
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}

func handleEventsJSON(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cacheMu.RLock()
	defer cacheMu.RUnlock()

	artistByID := map[int]APIArtist{}
	for _, a := range artists {
		artistByID[a.ID] = APIArtist{
			ID:         a.ID,
			Image:      a.Image,
			Name:       a.Name,
			Members:    a.Members,
			Begin:      a.CreationDate,
			FirstAlbum: a.FirstAlbum,
		}
	}

	events := make([]APIEvent, 0, 512)
	for id, rel := range relationsBy {
		artist, ok := artistByID[id]
		if !ok {
			continue
		}
		for loc, dates := range rel.DatesLocations {
			city, country := splitLocation(loc)
			for _, d := range dates {
				var e APIEvent
				e.Artist = artist
				e.Location.City = city
				e.Location.Country = country
				e.Date.Date = d
				events = append(events, e)
			}
		}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(events)
}

func handleArtist(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := path.Base(r.URL.Path)
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	cacheMu.RLock()
	defer cacheMu.RUnlock()

	var a Artist
	for _, ar := range artists {
		if ar.ID == id {
			a = ar
			break
		}
	}
	if a.ID == 0 {
		http.NotFound(w, r)
		return
	}

	var evs []Event
	if rel, ok := relationsBy[id]; ok {
		for loc, dates := range rel.DatesLocations {
			for _, d := range dates {
				evs = append(evs, Event{Location: prettifyLocation(loc), Date: d})
			}
		}
	}

	render(w, "artist.html", ArtistPage{Artist: a, Events: evs})
}

func handleSearchJSON(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))

	cacheMu.RLock()
	defer cacheMu.RUnlock()

	var res []APIArtist
	for _, a := range artists {
		if q == "" || strings.Contains(strings.ToLower(a.Name), q) {
			res = append(res, APIArtist{
				ID:         a.ID,
				Image:      a.Image,
				Name:       a.Name,
				Members:    a.Members,
				Begin:      a.CreationDate,
				FirstAlbum: a.FirstAlbum,
			})
		}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(res)
}

func refreshCache() error {
	ctx, cancel := context.WithTimeout(context.Background(), httpTimeout)
	defer cancel()

	if err := fetchJSON(ctx, artistsURL, &artists); err != nil {
		return err
	}

	var rr struct {
		Index []Relation `json:"index"`
	}
	if err := fetchJSON(ctx, relationURL, &rr); err != nil {
		return err
	}

	tmp := make(map[int]Relation, len(rr.Index))
	for _, r := range rr.Index {
		tmp[r.ID] = r
	}

	cacheMu.Lock()
	relationsBy = tmp
	cacheMu.Unlock()

	return nil
}

func fetchJSON(ctx context.Context, url string, v any) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(v)
}

func splitLocation(s string) (string, string) {
	p := strings.Split(s, "-")
	city := strings.Title(strings.ReplaceAll(p[0], "_", " "))
	country := ""
	if len(p) > 1 {
		country = strings.Title(strings.ReplaceAll(p[1], "_", " "))
	}
	return city, country
}

func prettifyLocation(slug string) string {
	city, country := splitLocation(slug)
	if country == "" {
		return city
	}
	return city + ", " + country
}

func render(w http.ResponseWriter, name string, data any) {
	if err := tmpl.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}
