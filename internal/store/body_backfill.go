package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// MissingBody identifies a stored message whose text was never captured.
type MissingBody struct {
	ID      int64
	GmailID string
}

// ListMessagesMissingBody returns non-ignored messages with an empty body.
func (s *Store) ListMessagesMissingBody(ctx context.Context) ([]MissingBody, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, gmail_id FROM messages WHERE body_excerpt = '' AND ignored = 0 ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list messages missing body: %w", err)
	}
	defer rows.Close()
	var out []MissingBody
	for rows.Next() {
		var m MissingBody
		if err := rows.Scan(&m.ID, &m.GmailID); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// SetMessageBody stores text recovered for a message.
func (s *Store) SetMessageBody(ctx context.Context, messageID int64, body string) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE messages SET body_excerpt = ? WHERE id = ?`, body, messageID)
	return err
}

// MarkMessageRejected flags a linked message and its timeline event as a rejection.
// It returns the application id, or 0 when nothing changed.
func (s *Store) MarkMessageRejected(ctx context.Context, messageID int64) (int64, error) {
	var appID int64
	err := s.DB.QueryRowContext(ctx, `
		SELECT COALESCE(application_id, 0) FROM messages
		WHERE id = ? AND direction = 'in' AND event_type <> 'rejected'`, messageID).Scan(&appID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && appID == 0) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if _, err := s.DB.ExecContext(ctx, `UPDATE messages SET event_type = 'rejected', classified_by = 'rule' WHERE id = ?`, messageID); err != nil {
		return 0, err
	}
	if _, err := s.DB.ExecContext(ctx, `UPDATE events SET type = 'rejected' WHERE message_id = ?`, messageID); err != nil {
		return 0, err
	}
	return appID, nil
}
