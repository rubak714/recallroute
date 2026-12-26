package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/open-spaced-repetition/go-fsrs/v4"
)

// Review applies one rating. The row is locked and has to be due, so a second
// tap or a repeated request cannot count twice.
func (s *Store) Review(ctx context.Context, user, card int64, rating fsrs.Rating, now time.Time) (time.Time, error) {
	var due time.Time
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var srs fsrs.Card
		err := tx.QueryRow(ctx, `select c.srs, c.due from cards c join notes n on n.id = c.note_id
			where n.user_id = $1 and c.id = $2 for update of c`, user, card).Scan(&srs, &due)
		if err != nil {
			return notFound(err)
		}
		if due.After(now) {
			return ErrNotDue
		}
		next, err := fsrs.NewFSRS(fsrs.DefaultParam()).Next(srs, now, rating)
		if err != nil {
			return err
		}
		due = next.Card.Due
		if _, err := tx.Exec(ctx, `update cards set srs = $2, due = $3 where id = $1`, card, next.Card, due); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `insert into reviews (card_id, rating, reviewed_at) values ($1, $2, $3)`, card, int(rating), now)
		return err
	})
	return due, err
}
