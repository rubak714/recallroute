// Package store keeps notes, cards and routing attempts in PostgreSQL. Every
// query takes the user, so nobody can reach another student's rows by guessing
// an id.
package store

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/open-spaced-repetition/go-fsrs/v4"

	"github.com/rubak714/recallroute/backend/internal/study"
)

//go:embed schema.sql
var schema string

var (
	ErrNotFound = errors.New("not found")
	ErrNotDue   = errors.New("this card is not due yet")
)

type Store struct{ db *pgxpool.Pool }

func Open(ctx context.Context, url string) (*Store, error) {
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(ctx, schema); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}

func (s *Store) Close()                         { s.db.Close() }
func (s *Store) Ping(ctx context.Context) error { return s.db.Ping(ctx) }

// Tokens are long and random, so a plain hash is enough to make a stolen
// database useless for logging in.
func hash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (s *Store) CreateUser(ctx context.Context, token string) error {
	_, err := s.db.Exec(ctx, `insert into users (token_hash) values ($1)`, hash(token))
	return err
}

func (s *Store) UserID(ctx context.Context, token string) (int64, error) {
	var id int64
	err := s.db.QueryRow(ctx, `select id from users where token_hash = $1`, hash(token)).Scan(&id)
	return id, notFound(err)
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	Cards     int       `json:"cards"`
	Due       int       `json:"due"`
}

const selectNotes = `
	select n.id, n.title, n.body, n.created_at,
	       count(c.id) as cards, count(c.id) filter (where c.due <= $2) as due
	from notes n left join cards c on c.note_id = n.id
	where n.user_id = $1`

func (s *Store) Notes(ctx context.Context, user int64, now time.Time) ([]Note, error) {
	rows, _ := s.db.Query(ctx, selectNotes+` group by n.id order by n.id desc`, user, now)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Note])
}

func (s *Store) Note(ctx context.Context, user, id int64, now time.Time) (Note, error) {
	rows, _ := s.db.Query(ctx, selectNotes+` and n.id = $3 group by n.id`, user, now, id)
	n, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Note])
	return n, notFound(err)
}

func (s *Store) CreateNote(ctx context.Context, user int64, title, body string) (int64, error) {
	var id int64
	err := s.db.QueryRow(ctx,
		`insert into notes (user_id, title, body) values ($1, $2, $3) returning id`, user, title, body).Scan(&id)
	return id, err
}

func (s *Store) DeleteNote(ctx context.Context, user, id int64) error {
	tag, err := s.db.Exec(ctx, `delete from notes where user_id = $1 and id = $2`, user, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

type Card struct {
	ID     int64 `json:"id"`
	NoteID int64 `json:"note_id"`
	study.Card
	Due time.Time `json:"due"`
	SRS fsrs.Card `json:"-"`
}

const selectCards = `
	select c.id, c.note_id, c.question, c.answer, c.wrong, c.quote, c.due, c.srs
	from cards c join notes n on n.id = c.note_id
	where n.user_id = $1`

func scanCard(row pgx.CollectableRow) (Card, error) {
	var c Card
	err := row.Scan(&c.ID, &c.NoteID, &c.Question, &c.Answer, &c.Wrong, &c.Quote, &c.Due, &c.SRS)
	return c, err
}

func (s *Store) NoteCards(ctx context.Context, user, note int64) ([]Card, error) {
	rows, _ := s.db.Query(ctx, selectCards+` and c.note_id = $2 order by c.id`, user, note)
	return pgx.CollectRows(rows, scanCard)
}

func (s *Store) DueCards(ctx context.Context, user int64, now time.Time) ([]Card, error) {
	rows, _ := s.db.Query(ctx, selectCards+` and c.due <= $2 order by c.due, c.id limit 50`, user, now)
	return pgx.CollectRows(rows, scanCard)
}

// AddCards leaves out questions the note already has, so asking for cards twice
// does not make copies or reset what was learned.
func (s *Store) AddCards(ctx context.Context, note int64, cards []study.Card, now time.Time) error {
	batch := &pgx.Batch{}
	for _, c := range cards {
		batch.Queue(`insert into cards (note_id, question, answer, wrong, quote, srs, due)
			values ($1, $2, $3, $4, $5, $6, $7) on conflict (note_id, question) do nothing`,
			note, c.Question, c.Answer, c.Wrong, c.Quote, fsrs.NewCard(now), now)
	}
	return s.db.SendBatch(ctx, batch).Close()
}
