package engine

import (
	"database/sql"
	"fmt"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type SQLiteStore struct {
	db *sql.DB
	mu sync.Mutex
}

func NewSQLiteStore(path string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite3", path+"?_busy_timeout=5000")
	if err != nil {
		return nil, err
	}

	return &SQLiteStore{
		db: db,
	}, nil
}

func (s *SQLiteStore) Init() error {
	query := `
	CREATE TABLE IF NOT EXISTS steps (
		workflow_id TEXT NOT NULL,
		step_key TEXT NOT NULL,
		status TEXT NOT NULL,
		output TEXT,
		updated_at INTEGER NOT NULL,
		PRIMARY KEY(workflow_id, step_key)
	);`

	_, err := s.db.Exec(query)
	return err
}

func (s *SQLiteStore) GetStep(workflowID string, stepKey string) (*StepRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	row := s.db.QueryRow(
		"SELECT workflow_id, step_key, status, COALESCE(output,'') FROM steps WHERE workflow_id=? AND step_key=?",
		workflowID, stepKey,
	)

	var rec StepRecord
	err := row.Scan(&rec.WorkflowID, &rec.StepKey, &rec.Status, &rec.Output)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &rec, nil
}

func (s *SQLiteStore) SaveRunning(workflowID string, stepKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().Unix()

	_, err := s.db.Exec(`
	INSERT INTO steps(workflow_id, step_key, status, output, updated_at)
	VALUES(?, ?, 'RUNNING', '', ?)
	ON CONFLICT(workflow_id, step_key)
	DO UPDATE SET status='RUNNING', updated_at=?;
	`, workflowID, stepKey, now, now)

	return err
}

func (s *SQLiteStore) SaveCompleted(workflowID string, stepKey string, output string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().Unix()

	res, err := s.db.Exec(`
	UPDATE steps
	SET status='COMPLETED', output=?, updated_at=?
	WHERE workflow_id=? AND step_key=?;
	`, output, now, workflowID, stepKey)

	if err != nil {
		return err
	}

	count, _ := res.RowsAffected()
	if count == 0 {
		return fmt.Errorf("step not found for completion: %s", stepKey)
	}

	return nil
}
