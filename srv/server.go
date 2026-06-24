package srv

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"srv.exe.dev/db"
	"srv.exe.dev/db/dbgen"
)

type Server struct {
	DB           *sql.DB
	Hostname     string
	TemplatesDir string
	StaticDir    string
}

// Book options for voting
var bookOptions = []string{
	"Project Hail Mary by Andy Weir",
	"The Midnight Library by Matt Haig",
	"Klara and the Sun by Kazuo Ishiguro",
	"The Seven Husbands of Evelyn Hugo by Taylor Jenkins Reid",
	"Piranesi by Susanna Clarke",
	"Anxious People by Fredrik Backman",
	"The Vanishing Half by Brit Bennett",
	"Mexican Gothic by Silvia Moreno-Garcia",
}

type votePageData struct {
	Books   []string
	Message string
	Name    string
}

type resultsPageData struct {
	Rounds      []Round
	Winner      string
	TotalVotes  int
	Books       []string
}

type Round struct {
	Number      int
	Candidates  []Candidate
	Eliminated  string
	Winner      string
}

type Candidate struct {
	Name       string
	Votes      int
	Percentage float64
	Eliminated bool
}

func New(dbPath, hostname string) (*Server, error) {
	_, thisFile, _, _ := runtime.Caller(0)
	baseDir := filepath.Dir(thisFile)
	srv := &Server{
		Hostname:     hostname,
		TemplatesDir: filepath.Join(baseDir, "templates"),
		StaticDir:    filepath.Join(baseDir, "static"),
	}
	if err := srv.setUpDatabase(dbPath); err != nil {
		return nil, err
	}
	return srv, nil
}

func (s *Server) HandleVote(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		s.handleVoteSubmit(w, r)
		return
	}

	data := votePageData{
		Books: bookOptions,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.renderTemplate(w, "vote.html", data); err != nil {
		slog.Warn("render template", "url", r.URL.Path, "error", err)
	}
}

func (s *Server) handleVoteSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	voterName := strings.TrimSpace(r.FormValue("name"))
	if voterName == "" {
		data := votePageData{
			Books:   bookOptions,
			Message: "Please enter your name",
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		s.renderTemplate(w, "vote.html", data)
		return
	}

	rankingsJSON := r.FormValue("rankings")
	if rankingsJSON == "" {
		data := votePageData{
			Books:   bookOptions,
			Message: "Please rank the books",
			Name:    voterName,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		s.renderTemplate(w, "vote.html", data)
		return
	}

	// Validate JSON
	var rankings []string
	if err := json.Unmarshal([]byte(rankingsJSON), &rankings); err != nil {
		http.Error(w, "Invalid rankings data", http.StatusBadRequest)
		return
	}

	if len(rankings) == 0 {
		data := votePageData{
			Books:   bookOptions,
			Message: "Please rank at least one book",
			Name:    voterName,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		s.renderTemplate(w, "vote.html", data)
		return
	}

	now := time.Now()
	q := dbgen.New(s.DB)
	err := q.UpsertVote(r.Context(), dbgen.UpsertVoteParams{
		VoterName: voterName,
		Rankings:  rankingsJSON,
		CreatedAt: &now,
		UpdatedAt: &now,
	})

	if err != nil {
		slog.Error("failed to save vote", "error", err)
		http.Error(w, "Failed to save vote", http.StatusInternalServerError)
		return
	}

	data := votePageData{
		Books:   bookOptions,
		Message: "Thank you! Your vote has been recorded.",
		Name:    voterName,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.renderTemplate(w, "vote.html", data)
}

func (s *Server) HandleResults(w http.ResponseWriter, r *http.Request) {
	q := dbgen.New(s.DB)
	votes, err := q.GetAllVotes(r.Context())
	if err != nil {
		slog.Error("failed to get votes", "error", err)
		http.Error(w, "Failed to load results", http.StatusInternalServerError)
		return
	}

	if len(votes) == 0 {
		data := resultsPageData{
			Books:      bookOptions,
			TotalVotes: 0,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		s.renderTemplate(w, "results.html", data)
		return
	}

	// Parse all ballots
	ballots := make([][]string, 0, len(votes))
	for _, vote := range votes {
		var rankings []string
		if err := json.Unmarshal([]byte(vote.Rankings), &rankings); err != nil {
			slog.Warn("invalid rankings JSON", "voter", vote.VoterName, "error", err)
			continue
		}
		if len(rankings) > 0 {
			ballots = append(ballots, rankings)
		}
	}

	// Run instant-runoff voting
	rounds, winner := runInstantRunoff(ballots, bookOptions)

	data := resultsPageData{
		Rounds:     rounds,
		Winner:     winner,
		TotalVotes: len(ballots),
		Books:      bookOptions,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.renderTemplate(w, "results.html", data)
}

func runInstantRunoff(ballots [][]string, allCandidates []string) ([]Round, string) {
	if len(ballots) == 0 {
		return nil, ""
	}

	// Create a set of active candidates
	active := make(map[string]bool)
	for _, c := range allCandidates {
		active[c] = true
	}

	// Copy ballots so we can modify them
	ballotsCopy := make([][]string, len(ballots))
	for i, b := range ballots {
		ballotsCopy[i] = make([]string, len(b))
		copy(ballotsCopy[i], b)
	}

	rounds := []Round{}
	roundNum := 1

	for len(active) > 1 {
		// Count first-choice votes for active candidates
		voteCounts := make(map[string]int)
		for candidate := range active {
			voteCounts[candidate] = 0
		}

		for _, ballot := range ballotsCopy {
			// Find first active candidate on ballot
			for _, choice := range ballot {
				if active[choice] {
					voteCounts[choice]++
					break
				}
			}
		}

		// Calculate percentages and create candidates list
		totalVotes := len(ballotsCopy)
		candidates := []Candidate{}
		for name, count := range voteCounts {
			pct := 0.0
			if totalVotes > 0 {
				pct = float64(count) / float64(totalVotes) * 100
			}
			candidates = append(candidates, Candidate{
				Name:       name,
				Votes:      count,
				Percentage: pct,
			})
		}

		// Sort by votes descending
		sort.Slice(candidates, func(i, j int) bool {
			if candidates[i].Votes == candidates[j].Votes {
				return candidates[i].Name < candidates[j].Name
			}
			return candidates[i].Votes > candidates[j].Votes
		})

		// Check for majority winner (>50%)
		if len(candidates) > 0 && candidates[0].Percentage > 50.0 {
			rounds = append(rounds, Round{
				Number:     roundNum,
				Candidates: candidates,
				Winner:     candidates[0].Name,
			})
			return rounds, candidates[0].Name
		}

		// Find candidate(s) with fewest votes to eliminate
		if len(candidates) == 0 {
			break
		}
		toEliminate := candidates[len(candidates)-1].Name

		// Mark as eliminated in candidate list
		for i := range candidates {
			if candidates[i].Name == toEliminate {
				candidates[i].Eliminated = true
			}
		}

		rounds = append(rounds, Round{
			Number:     roundNum,
			Candidates: candidates,
			Eliminated: toEliminate,
		})

		// Remove from active set
		delete(active, toEliminate)
		roundNum++
	}

	// Return the last remaining candidate
	for candidate := range active {
		return rounds, candidate
	}

	return rounds, ""
}

func (s *Server) renderTemplate(w http.ResponseWriter, name string, data any) error {
	path := filepath.Join(s.TemplatesDir, name)
	funcMap := template.FuncMap{
		"add": func(a, b int) int { return a + b },
	}
	tmpl, err := template.New(name).Funcs(funcMap).ParseFiles(path)
	if err != nil {
		return fmt.Errorf("parse template %q: %w", name, err)
	}
	if err := tmpl.Execute(w, data); err != nil {
		return fmt.Errorf("execute template %q: %w", name, err)
	}
	return nil
}

func (s *Server) setUpDatabase(dbPath string) error {
	wdb, err := db.Open(dbPath)
	if err != nil {
		return fmt.Errorf("failed to open db: %w", err)
	}
	s.DB = wdb
	if err := db.RunMigrations(wdb); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	return nil
}

func (s *Server) Serve(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.HandleVote)
	mux.HandleFunc("POST /{$}", s.HandleVote)
	mux.HandleFunc("GET /results", s.HandleResults)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(s.StaticDir))))
	slog.Info("starting server", "addr", addr)
	return http.ListenAndServe(addr, mux)
}
