// Package store keeps the image records in a PostgreSQL database.
package store

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"

	"geotiff-viewer/internal/domain"
)

// Store is the database of image records. It is safe for use by several
// goroutines at the same time.
type Store struct {
	db      *sql.DB
	timeout time.Duration // commandTimeout; a test makes it shorter
}

const (
	port           = 5432
	connectTimeout = 5 * time.Second
	maxConns       = 10
	// The time limit of one method, with the wait for a free connection. A server
	// that is stuck must not keep a request without an end.
	commandTimeout = 10 * time.Second
	// How long Open tries to reach a server that is not ready.
	startTimeout = 8 * time.Second
	retryPause   = 500 * time.Millisecond
)

// Config says how to reach the database.
type Config struct {
	Host, User, Password, Database string
	Schema                         string // only for tests; empty: the normal one
	Port                           uint16 // only for tests; 0 means 5432
}

// ErrPassword means that the database refused the password.
var ErrPassword = errors.New("the database refused the password")

const createTable = `CREATE TABLE IF NOT EXISTS images (
	id            uuid PRIMARY KEY,
	original_name text NOT NULL,
	uploaded_at   timestamptz NOT NULL,
	file_size     bigint NOT NULL,
	width         integer NOT NULL,
	height        integer NOT NULL,
	band_count    integer NOT NULL,
	band_names    jsonb NOT NULL,
	data_type     text NOT NULL,
	nodata        text,
	crs           text,
	pixel_size    jsonb,
	bands_assumed boolean NOT NULL,
	hidden        boolean NOT NULL DEFAULT false
)`

// columns is in the order that scanImage reads.
const columns = `id, original_name, uploaded_at, file_size, width, height,
	band_count, band_names, data_type, nodata, crs, pixel_size, bands_assumed`

// Open connects, and creates the table when it is missing. A server that is not
// ready has some seconds: after "docker compose restart", Docker does not wait
// for it before it starts the app.
func Open(ctx context.Context, c Config) (*Store, error) {
	// The password is set as a field, not in the text: an error could quote the
	// text. The network inside Docker has no TLS.
	cfg, err := pgx.ParseConfig("sslmode=disable")
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	cfg.Host, cfg.Port = c.Host, cmp.Or(c.Port, port)
	cfg.User, cfg.Password, cfg.Database = c.User, c.Password, c.Database
	cfg.ConnectTimeout = connectTimeout
	if c.Schema != "" {
		cfg.RuntimeParams["search_path"] = c.Schema
	}

	db := stdlib.OpenDB(*cfg)
	db.SetMaxOpenConns(maxConns)
	db.SetMaxIdleConns(maxConns) // the default keeps 2, too few for a burst of tiles
	ctx, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	for {
		// The first command connects, so it also checks the password.
		_, err := db.ExecContext(ctx, createTable)
		if err == nil {
			return &Store{db: db, timeout: commandTimeout}, nil
		}
		var pgErr *pgconn.PgError
		wrongPassword := errors.As(err, &pgErr) && pgErr.Code == "28P01" // invalid_password
		if wrongPassword {
			err = ErrPassword // another try does not help
		} else {
			select {
			case <-time.After(retryPause):
				continue
			case <-ctx.Done():
			}
		}
		db.Close()
		return nil, fmt.Errorf("open database %s on %s: %w", c.Database, c.Host, err)
	}
}

// Insert saves a new record. The time is kept in whole microseconds. In a text,
// each zero byte and each run of bytes that are not UTF-8 becomes "\uFFFD".
//
// A cancel after the start does not stop it: the caller deletes the files of an
// image after an error, so there must be no error when the record is saved. A
// lost connection or the time limit before the answer can still leave a record.
func (s *Store) Insert(ctx context.Context, img domain.Image) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("insert image: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.timeout)
	defer cancel()
	// A new slice: the one of the caller stays. PostgreSQL refuses a zero byte
	// also inside JSON.
	names := make([]string, len(img.BandNames))
	for i, name := range img.BandNames {
		names[i] = clean(name)
	}
	bandNames, err := json.Marshal(names)
	if err != nil {
		return fmt.Errorf("insert image: band names: %w", err)
	}
	var pixelSize *string // nil is saved as NULL
	if img.PixelSize != nil {
		b, err := json.Marshal(img.PixelSize)
		if err != nil {
			return fmt.Errorf("insert image: pixel size: %w", err)
		}
		text := string(b)
		pixelSize = &text
	}

	_, err = s.db.ExecContext(ctx,
		`INSERT INTO images (`+columns+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		img.ID, clean(img.OriginalName), img.UploadedAt, img.FileSize, img.Width, img.Height,
		img.BandCount, string(bandNames), clean(img.DataType), cleanOptional(img.NoData), cleanOptional(img.CRS),
		pixelSize, img.BandsAssumed)
	if err != nil {
		return fmt.Errorf("insert image: %w", err)
	}
	return nil
}

// List returns the records that are not hidden, newest first. It never returns a nil slice.
func (s *Store) List(ctx context.Context) ([]domain.Image, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	rows, err := s.db.QueryContext(ctx, `SELECT `+columns+` FROM images WHERE NOT hidden ORDER BY uploaded_at DESC, id`)
	if err != nil {
		return nil, fmt.Errorf("list images: %w", err)
	}
	defer rows.Close()

	images := []domain.Image{}
	for rows.Next() {
		img, err := scanImage(rows)
		if err != nil {
			return nil, fmt.Errorf("list images: %w", err)
		}
		images = append(images, img)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list images: %w", err)
	}
	return images, nil
}

// Get returns one record, or ErrNotFound when it is unknown or hidden.
func (s *Store) Get(ctx context.Context, id string) (domain.Image, error) {
	if !isID(id) {
		return domain.Image{}, domain.ErrNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	img, err := scanImage(s.db.QueryRowContext(ctx, `SELECT `+columns+` FROM images WHERE id = $1 AND NOT hidden`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Image{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Image{}, fmt.Errorf("get image: %w", err)
	}
	return img, nil
}

// Hide keeps the record but removes it from List and Get.
// It returns ErrNotFound when the id is unknown or already hidden.
func (s *Store) Hide(ctx context.Context, id string) error {
	if !isID(id) {
		return domain.ErrNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	result, err := s.db.ExecContext(ctx, `UPDATE images SET hidden = true WHERE id = $1 AND NOT hidden`, id)
	if err != nil {
		return fmt.Errorf("hide image: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("hide image: %w", err)
	}
	if changed == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// isID tells whether id is a UUID in its normal form. PostgreSQL gives an error
// for other text in a uuid column, and reads other forms as the same UUID.
func isID(id string) bool {
	parsed, err := uuid.Parse(id)
	return err == nil && parsed.String() == id
}

// clean replaces what PostgreSQL refuses in a text. A file name can have it.
func clean(text string) string {
	return strings.ReplaceAll(strings.ToValidUTF8(text, "\uFFFD"), "\x00", "\uFFFD")
}

// cleanOptional is clean for a text that can be missing.
func cleanOptional(text *string) *string {
	if text == nil {
		return nil
	}
	cleaned := clean(*text)
	return &cleaned
}

// scanImage reads one row. Both *sql.Row and *sql.Rows can be passed.
func scanImage(row interface{ Scan(...any) error }) (domain.Image, error) {
	var (
		img        domain.Image
		uploadedAt time.Time
		bandNames  string
		pixelSize  *string
	)
	err := row.Scan(&img.ID, &img.OriginalName, &uploadedAt, &img.FileSize, &img.Width, &img.Height,
		&img.BandCount, &bandNames, &img.DataType, &img.NoData, &img.CRS, &pixelSize, &img.BandsAssumed)
	if err != nil {
		return domain.Image{}, err
	}

	img.UploadedAt = uploadedAt.UTC()
	if err := json.Unmarshal([]byte(bandNames), &img.BandNames); err != nil {
		return domain.Image{}, fmt.Errorf("band names: %w", err)
	}
	if img.BandNames == nil { // inserted as nil: keep the JSON a list
		img.BandNames = []string{}
	}
	if pixelSize != nil {
		if err := json.Unmarshal([]byte(*pixelSize), &img.PixelSize); err != nil {
			return domain.Image{}, fmt.Errorf("pixel size: %w", err)
		}
	}
	return img, nil
}
