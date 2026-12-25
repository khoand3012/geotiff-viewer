// Package store keeps the image records in an SQLite database.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite" // the "sqlite" driver; needs no cgo
)

// Image is the record of one uploaded image.
type Image struct {
	ID           string      `json:"id"`
	OriginalName string      `json:"original_name"`
	UploadedAt   time.Time   `json:"uploaded_at"` // UTC
	FileSize     int64       `json:"file_size"`
	Width        int         `json:"width"`
	Height       int         `json:"height"`
	BandCount    int         `json:"band_count"`
	BandNames    []string    `json:"band_names"` // empty slice when no band has a name
	DataType     string      `json:"data_type"`
	NoData       *string     `json:"nodata"`
	CRS          *string     `json:"crs"`
	PixelSize    *[2]float64 `json:"pixel_size"`
	BandsAssumed bool        `json:"bands_assumed"`
}

// ErrNotFound means that there is no image with the given ID.
var ErrNotFound = errors.New("image not found")

// Store is the database of image records. It is safe for use by several
// goroutines at the same time.
type Store struct {
	db *sql.DB
}

const createTable = `CREATE TABLE IF NOT EXISTS images (
	id            TEXT PRIMARY KEY,
	original_name TEXT NOT NULL,
	uploaded_at   INTEGER NOT NULL, -- microseconds since 1970, UTC
	file_size     INTEGER NOT NULL,
	width         INTEGER NOT NULL,
	height        INTEGER NOT NULL,
	band_count    INTEGER NOT NULL,
	band_names    TEXT NOT NULL,    -- JSON
	data_type     TEXT NOT NULL,
	nodata        TEXT,
	crs           TEXT,
	pixel_size    TEXT,             -- JSON
	bands_assumed INTEGER NOT NULL,
	hidden        INTEGER NOT NULL DEFAULT 0
)`

// columns is in the order that scanImage reads.
const columns = `id, original_name, uploaded_at, file_size, width, height,
	band_count, band_names, data_type, nodata, crs, pixel_size, bands_assumed`

// Open opens the database file at path and creates the table when it is
// missing. The folder of the file must exist.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// SQLite allows one writer at a time. With one connection, calls wait for
	// each other instead of failing with "database is locked".
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(createTable); err != nil {
		db.Close()
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	return &Store{db: db}, nil
}

// Insert saves a new record. The time is kept in whole microseconds.
func (s *Store) Insert(ctx context.Context, img Image) error {
	bandNames, err := json.Marshal(img.BandNames)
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
		`INSERT INTO images (`+columns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		img.ID, img.OriginalName, img.UploadedAt.UnixMicro(), img.FileSize, img.Width, img.Height,
		img.BandCount, string(bandNames), img.DataType, img.NoData, img.CRS, pixelSize, img.BandsAssumed)
	if err != nil {
		return fmt.Errorf("insert image: %w", err)
	}
	return nil
}

// List returns the records that are not hidden, newest first. It never returns a nil slice.
func (s *Store) List(ctx context.Context) ([]Image, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+columns+` FROM images WHERE hidden = 0 ORDER BY uploaded_at DESC, id`)
	if err != nil {
		return nil, fmt.Errorf("list images: %w", err)
	}
	defer rows.Close()

	images := []Image{}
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
func (s *Store) Get(ctx context.Context, id string) (Image, error) {
	img, err := scanImage(s.db.QueryRowContext(ctx, `SELECT `+columns+` FROM images WHERE id = ? AND hidden = 0`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Image{}, ErrNotFound
	}
	if err != nil {
		return Image{}, fmt.Errorf("get image: %w", err)
	}
	return img, nil
}

// Hide keeps the record but removes it from List and Get.
// It returns ErrNotFound when the id is unknown or already hidden.
func (s *Store) Hide(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE images SET hidden = 1 WHERE id = ? AND hidden = 0`, id)
	if err != nil {
		return fmt.Errorf("hide image: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("hide image: %w", err)
	}
	if changed == 0 {
		return ErrNotFound
	}
	return nil
}

// AllIDs returns the id of every record, hidden ones included.
func (s *Store) AllIDs(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM images`)
	if err != nil {
		return nil, fmt.Errorf("list image ids: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("list image ids: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list image ids: %w", err)
	}
	return ids, nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// scanImage reads one row. Both *sql.Row and *sql.Rows can be passed.
func scanImage(row interface{ Scan(...any) error }) (Image, error) {
	var (
		img        Image
		uploadedAt int64
		bandNames  string
		pixelSize  *string
	)
	err := row.Scan(&img.ID, &img.OriginalName, &uploadedAt, &img.FileSize, &img.Width, &img.Height,
		&img.BandCount, &bandNames, &img.DataType, &img.NoData, &img.CRS, &pixelSize, &img.BandsAssumed)
	if err != nil {
		return Image{}, err
	}

	img.UploadedAt = time.UnixMicro(uploadedAt).UTC()
	if err := json.Unmarshal([]byte(bandNames), &img.BandNames); err != nil {
		return Image{}, fmt.Errorf("band names: %w", err)
	}
	if img.BandNames == nil { // inserted as nil: keep the JSON a list
		img.BandNames = []string{}
	}
	if pixelSize != nil {
		if err := json.Unmarshal([]byte(*pixelSize), &img.PixelSize); err != nil {
			return Image{}, fmt.Errorf("pixel size: %w", err)
		}
	}
	return img, nil
}
