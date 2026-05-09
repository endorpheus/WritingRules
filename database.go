package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

type SessionRecord struct {
	ID          int64
	CreatedAt   time.Time
	Mode        string // "practice" | "exam"
	Category    string // "" = mixed
	Total       int
	Correct     int
	DurationSec int
}

type CategoryStat struct {
	Category string
	Total    int
	Correct  int
	Pct      float64
}

type StatsData struct {
	TotalSessions   int
	TotalAnswered   int
	TotalCorrect    int
	OverallPct      float64
	Streak          int
	CategoryStats   []CategoryStat
	RecentSessions  []SessionRecord
}

func OpenDB() (*DB, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	path := filepath.Join(home, ".writerules.db")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, err
	}
	return db, nil
}

func (db *DB) migrate() error {
	_, err := db.conn.Exec(`
		CREATE TABLE IF NOT EXISTS sessions (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			created_at   TEXT NOT NULL DEFAULT (datetime('now')),
			mode         TEXT NOT NULL,
			category     TEXT NOT NULL DEFAULT '',
			total        INTEGER NOT NULL,
			correct      INTEGER NOT NULL,
			duration_sec INTEGER NOT NULL
		);
		CREATE TABLE IF NOT EXISTS answers (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id  INTEGER NOT NULL REFERENCES sessions(id),
			question_id TEXT NOT NULL,
			category    TEXT NOT NULL,
			correct     INTEGER NOT NULL,
			selected    INTEGER NOT NULL,
			answer      INTEGER NOT NULL
		);
	`)
	return err
}

func (db *DB) SaveSession(mode, category string, total, correct, durationSec int, answers []AnswerRecord) (int64, error) {
	tx, err := db.conn.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		`INSERT INTO sessions (mode, category, total, correct, duration_sec) VALUES (?, ?, ?, ?, ?)`,
		mode, category, total, correct, durationSec,
	)
	if err != nil {
		return 0, err
	}
	sid, _ := res.LastInsertId()

	for _, a := range answers {
		_, err = tx.Exec(
			`INSERT INTO answers (session_id, question_id, category, correct, selected, answer) VALUES (?, ?, ?, ?, ?, ?)`,
			sid, a.QuestionID, a.Category, boolInt(a.Correct), a.Selected, a.Answer,
		)
		if err != nil {
			return 0, err
		}
	}
	return sid, tx.Commit()
}

type AnswerRecord struct {
	QuestionID string
	Category   string
	Correct    bool
	Selected   int
	Answer     int
}

func (db *DB) LoadStats() (StatsData, error) {
	var s StatsData

	// overall
	row := db.conn.QueryRow(`SELECT COUNT(*), COALESCE(SUM(total),0), COALESCE(SUM(correct),0) FROM sessions`)
	row.Scan(&s.TotalSessions, &s.TotalAnswered, &s.TotalCorrect)
	if s.TotalAnswered > 0 {
		s.OverallPct = float64(s.TotalCorrect) / float64(s.TotalAnswered) * 100
	}

	// streak
	s.Streak = db.calcStreak()

	// per-category stats from answers table
	rows, err := db.conn.Query(`
		SELECT category, COUNT(*), SUM(correct)
		FROM answers
		GROUP BY category
		ORDER BY category
	`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var cs CategoryStat
			rows.Scan(&cs.Category, &cs.Total, &cs.Correct)
			if cs.Total > 0 {
				cs.Pct = float64(cs.Correct) / float64(cs.Total) * 100
			}
			s.CategoryStats = append(s.CategoryStats, cs)
		}
	}

	// recent sessions
	rows2, err := db.conn.Query(`
		SELECT id, created_at, mode, category, total, correct, duration_sec
		FROM sessions
		ORDER BY created_at DESC
		LIMIT 10
	`)
	if err == nil {
		defer rows2.Close()
		for rows2.Next() {
			var r SessionRecord
			var ts string
			rows2.Scan(&r.ID, &ts, &r.Mode, &r.Category, &r.Total, &r.Correct, &r.DurationSec)
			r.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", ts)
			s.RecentSessions = append(s.RecentSessions, r)
		}
	}

	return s, nil
}

func (db *DB) calcStreak() int {
	rows, err := db.conn.Query(`
		SELECT DISTINCT DATE(created_at) as d
		FROM sessions
		ORDER BY d DESC
	`)
	if err != nil {
		return 0
	}
	defer rows.Close()

	streak := 0
	expected := time.Now().Truncate(24 * time.Hour)
	for rows.Next() {
		var ds string
		rows.Scan(&ds)
		day, err := time.Parse("2006-01-02", ds)
		if err != nil {
			break
		}
		diff := expected.Sub(day)
		if diff < 0 {
			diff = -diff
		}
		if diff > 24*time.Hour {
			break
		}
		streak++
		expected = day.Add(-24 * time.Hour)
	}
	return streak
}

func (db *DB) Close() {
	db.conn.Close()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func fmtDuration(secs int) string {
	if secs < 60 {
		return fmt.Sprintf("%ds", secs)
	}
	return fmt.Sprintf("%dm %ds", secs/60, secs%60)
}
