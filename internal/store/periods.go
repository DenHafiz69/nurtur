package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"nurtur/internal/period"
)

const periodColumns = `id, account_id, start_date, COALESCE(end_date, ''), COALESCE(notes, ''), created_at, deleted_at`

// CreatePeriod inserts a new period after validating dates and overlap.
func (s *Store) CreatePeriod(ctx context.Context, p period.Period, today string, now time.Time) (period.Period, error) {
	p.AccountID = AccountID(ctx)
	p.StartDate = strings.TrimSpace(p.StartDate)
	p.EndDate = strings.TrimSpace(p.EndDate)
	p.Notes = strings.TrimSpace(p.Notes)
	p.CreatedAt = normalizeTime(now)
	if err := p.Validate(today); err != nil {
		return period.Period{}, err
	}

	err := s.WithTx(ctx, func(tx *sql.Tx) error {
		if err := s.checkPeriodConflicts(ctx, tx, p, 0, today); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `
			INSERT INTO periods (account_id, start_date, end_date, notes, created_at)
			VALUES (?, ?, ?, ?, ?)`,
			p.AccountID,
			p.StartDate,
			nullableString(p.EndDate),
			nullableString(p.Notes),
			encodeTime(p.CreatedAt),
		)
		if err != nil {
			if isUniqueViolation(err) {
				return period.ErrAlreadyActive
			}
			return fmt.Errorf("store: create period: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("store: period id: %w", err)
		}
		p.ID = id
		return nil
	})
	if err != nil {
		return period.Period{}, err
	}
	return p, nil
}

// GetPeriod returns one live period in the current account.
func (s *Store) GetPeriod(ctx context.Context, id int64) (period.Period, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT `+periodColumns+` FROM periods
		WHERE id = ? AND account_id = ? AND deleted_at IS NULL`,
		id, AccountID(ctx),
	)
	p, err := scanPeriod(row)
	if errors.Is(err, sql.ErrNoRows) {
		return period.Period{}, period.ErrNotFound
	}
	if err != nil {
		return period.Period{}, fmt.Errorf("store: get period: %w", err)
	}
	return p, nil
}

// ActivePeriod returns the currently ongoing period (end_date IS NULL), if any.
func (s *Store) ActivePeriod(ctx context.Context) (*period.Period, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT `+periodColumns+` FROM periods
		WHERE account_id = ? AND end_date IS NULL AND deleted_at IS NULL
		ORDER BY start_date DESC, id DESC LIMIT 1`,
		AccountID(ctx),
	)
	p, err := scanPeriod(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store: active period: %w", err)
	}
	return &p, nil
}

// UpdatePeriod updates start_date, end_date, and notes on a live period.
func (s *Store) UpdatePeriod(ctx context.Context, id int64, startDate, endDate, notes, today string) (period.Period, error) {
	candidate := period.Period{
		ID:        id,
		AccountID: AccountID(ctx),
		StartDate: strings.TrimSpace(startDate),
		EndDate:   strings.TrimSpace(endDate),
		Notes:     strings.TrimSpace(notes),
	}
	if err := candidate.Validate(today); err != nil {
		return period.Period{}, err
	}

	var updated period.Period
	err := s.WithTx(ctx, func(tx *sql.Tx) error {
		if err := s.checkPeriodConflicts(ctx, tx, candidate, id, today); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `
			UPDATE periods
			SET start_date = ?, end_date = ?, notes = ?
			WHERE id = ? AND account_id = ? AND deleted_at IS NULL`,
			candidate.StartDate, nullableString(candidate.EndDate), nullableString(candidate.Notes),
			id, AccountID(ctx),
		)
		if err != nil {
			if isUniqueViolation(err) {
				return period.ErrAlreadyActive
			}
			return fmt.Errorf("store: update period: %w", err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("store: update period rows: %w", err)
		}
		if n == 0 {
			return period.ErrNotFound
		}
		row := tx.QueryRowContext(ctx, `
			SELECT `+periodColumns+` FROM periods
			WHERE id = ? AND account_id = ? AND deleted_at IS NULL`,
			id, AccountID(ctx),
		)
		var scanErr error
		updated, scanErr = scanPeriod(row)
		return scanErr
	})
	if err != nil {
		return period.Period{}, err
	}
	return updated, nil
}

// EndPeriod sets end_date on an existing live period.
func (s *Store) EndPeriod(ctx context.Context, id int64, endDate, today string) (period.Period, error) {
	existing, err := s.GetPeriod(ctx, id)
	if err != nil {
		return period.Period{}, err
	}
	return s.UpdatePeriod(ctx, id, existing.StartDate, endDate, existing.Notes, today)
}

// DeletePeriod soft-deletes a live period.
func (s *Store) DeletePeriod(ctx context.Context, id int64, deletedAt time.Time) (period.Period, error) {
	res, err := s.db.ExecContext(ctx, `
		UPDATE periods SET deleted_at = ?
		WHERE id = ? AND account_id = ? AND deleted_at IS NULL`,
		encodeTime(normalizeTime(deletedAt)), id, AccountID(ctx),
	)
	if err != nil {
		return period.Period{}, fmt.Errorf("store: delete period: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return period.Period{}, fmt.Errorf("store: delete period rows: %w", err)
	}
	if n == 0 {
		var exists int
		if err := s.db.QueryRowContext(ctx,
			`SELECT COUNT(1) FROM periods WHERE id = ? AND account_id = ?`,
			id, AccountID(ctx),
		).Scan(&exists); err != nil {
			return period.Period{}, fmt.Errorf("store: check period: %w", err)
		}
		if exists == 0 {
			return period.Period{}, period.ErrNotFound
		}
		return period.Period{}, period.ErrAlreadyDeleted
	}
	s.notifyChange()
	row := s.db.QueryRowContext(ctx,
		`SELECT `+periodColumns+` FROM periods WHERE id = ? AND account_id = ?`,
		id, AccountID(ctx),
	)
	return scanPeriod(row)
}

// RestorePeriod clears deleted_at for an undone delete if it does not conflict.
func (s *Store) RestorePeriod(ctx context.Context, id int64, today string) (period.Period, error) {
	var restored period.Period
	err := s.WithTx(ctx, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(ctx,
			`SELECT `+periodColumns+` FROM periods WHERE id = ? AND account_id = ?`,
			id, AccountID(ctx),
		)
		p, err := scanPeriod(row)
		if errors.Is(err, sql.ErrNoRows) {
			return period.ErrNotFound
		}
		if err != nil {
			return err
		}
		if p.DeletedAt == nil {
			restored = p
			return nil
		}
		if err := s.checkPeriodConflicts(ctx, tx, p, id, today); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE periods SET deleted_at = NULL WHERE id = ? AND account_id = ?`,
			id, AccountID(ctx),
		); err != nil {
			return fmt.Errorf("store: restore period: %w", err)
		}
		p.DeletedAt = nil
		restored = p
		return nil
	})
	if err != nil {
		return period.Period{}, err
	}
	return restored, nil
}

// LivePeriods returns all non-deleted periods for the current account, oldest first.
func (s *Store) LivePeriods(ctx context.Context) ([]period.Period, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+periodColumns+` FROM periods
		WHERE account_id = ? AND deleted_at IS NULL
		ORDER BY start_date ASC, id ASC`,
		AccountID(ctx),
	)
	if err != nil {
		return nil, fmt.Errorf("store: live periods: %w", err)
	}
	defer rows.Close()

	var out []period.Period
	for rows.Next() {
		p, err := scanPeriod(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// AllPeriods returns every period row (including soft-deleted) for export.
func (s *Store) AllPeriods(ctx context.Context) ([]period.Period, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+periodColumns+` FROM periods
		WHERE account_id = ?
		ORDER BY start_date ASC, id ASC`,
		AccountID(ctx),
	)
	if err != nil {
		return nil, fmt.Errorf("store: export periods: %w", err)
	}
	defer rows.Close()

	var out []period.Period
	for rows.Next() {
		p, err := scanPeriod(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) checkPeriodConflicts(ctx context.Context, q queryer, candidate period.Period, excludeID int64, today string) error {
	rows, err := q.QueryContext(ctx, `
		SELECT `+periodColumns+` FROM periods
		WHERE account_id = ? AND deleted_at IS NULL AND id != ?`,
		AccountID(ctx), excludeID,
	)
	if err != nil {
		return fmt.Errorf("store: check period conflicts: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		existing, err := scanPeriod(rows)
		if err != nil {
			return err
		}
		if candidate.EndDate == "" && existing.EndDate == "" {
			return period.ErrAlreadyActive
		}
		if period.Overlaps(candidate, existing, today) {
			return period.ErrOverlap
		}
	}
	return rows.Err()
}

func scanPeriod(sc scanner) (period.Period, error) {
	var (
		p       period.Period
		created string
		deleted sql.NullString
	)
	if err := sc.Scan(&p.ID, &p.AccountID, &p.StartDate, &p.EndDate, &p.Notes, &created, &deleted); err != nil {
		return period.Period{}, err
	}
	var err error
	if p.CreatedAt, err = decodeTime(created); err != nil {
		return period.Period{}, err
	}
	if p.DeletedAt, err = decodeNullTime(deleted); err != nil {
		return period.Period{}, err
	}
	return p, nil
}
