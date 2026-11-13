// Package sqlite stores media metadata in the application database. The object
// bytes stay in the bucket; this table only records where the file lives.
package sqlite

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/platform/database"
	databasesqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/media"
)

type mediaRow struct {
	bun.BaseModel `bun:"table:media,alias:med"`

	ID         string    `bun:",pk,type:text"`
	OwnerType  string    `bun:",notnull,type:text"`
	OwnerID    string    `bun:",notnull,type:text"`
	Collection string    `bun:",notnull,type:text"`
	Disk       string    `bun:",notnull,type:text"`
	Path       string    `bun:",notnull,type:text"`
	FileName   string    `bun:",notnull,type:text"`
	MIMEType   string    `bun:",notnull,type:text"`
	Size       int64     `bun:",notnull"`
	Width      int       `bun:",notnull,default:0"`
	Height     int       `bun:",notnull,default:0"`
	CreatedAt  time.Time `bun:",notnull,type:timestamp"`
	UpdatedAt  time.Time `bun:",notnull,type:timestamp"`
}

// Store is the SQLite media library.
type Store struct {
	db *bun.DB
}

// New returns a store over db.
func New(db *bun.DB) *Store {
	return &Store{db: db}
}

// Put upserts one file by owner and collection.
func (s *Store) Put(ctx context.Context, item media.Media) (media.Media, error) {
	if err := item.Validate(); err != nil {
		return media.Media{}, err
	}
	now := time.Now().UTC()
	affected, err := s.updateResult(ctx, item, now)
	if err != nil {
		return media.Media{}, err
	}
	if affected == 0 {
		item.ID = uuid.NewString()
		item.CreatedAt = now
		item.UpdatedAt = now
		model := toRow(item)
		if _, err := s.db.NewInsert().Model(&model).Exec(ctx); err != nil {
			if !databasesqlite.IsConstraintViolation(err) {
				return media.Media{}, fmt.Errorf("media: insert: %w", err)
			}
			// A concurrent request inserted the same owner and collection.
			affected, updateErr := s.updateResult(ctx, item, now)
			if updateErr != nil {
				return media.Media{}, updateErr
			}
			if affected == 0 {
				return media.Media{}, fmt.Errorf("media: insert: %w", err)
			}
		}
	}
	return s.byOwnerCollection(ctx, item.OwnerType, item.OwnerID, item.Collection)
}

func (s *Store) updateResult(ctx context.Context, item media.Media, now time.Time) (int64, error) {
	result, err := s.db.NewUpdate().
		Model((*mediaRow)(nil)).
		Set("disk = ?", item.Disk).
		Set("path = ?", item.Path).
		Set("file_name = ?", item.FileName).
		Set("mime_type = ?", item.MIMEType).
		Set("size = ?", item.Size).
		Set("width = ?", item.Width).
		Set("height = ?", item.Height).
		Set("updated_at = ?", now).
		Where("med.owner_type = ? AND med.owner_id = ? AND med.collection = ?",
			string(item.OwnerType), item.OwnerID, string(item.Collection)).
		Exec(ctx)
	if err != nil {
		return 0, fmt.Errorf("media: update: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("media: update rows: %w", err)
	}
	return affected, nil
}

// ByOwner returns every file of the owner.
func (s *Store) ByOwner(ctx context.Context, ownerType media.OwnerType, ownerID string) ([]media.Media, error) {
	var rows []mediaRow
	if err := s.db.NewSelect().
		Model(&rows).
		Where("med.owner_type = ? AND med.owner_id = ?", string(ownerType), ownerID).
		OrderExpr("med.collection ASC, med.created_at ASC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("media: list owner: %w", err)
	}
	return toMedia(rows), nil
}

// ByOwners returns the files of several owners grouped by owner id.
func (s *Store) ByOwners(ctx context.Context, ownerType media.OwnerType, ownerIDs []string) (map[string][]media.Media, error) {
	grouped := make(map[string][]media.Media, len(ownerIDs))
	if len(ownerIDs) == 0 {
		return grouped, nil
	}
	var rows []mediaRow
	if err := s.db.NewSelect().
		Model(&rows).
		Where("med.owner_type = ? AND med.owner_id IN (?)", string(ownerType), bun.In(ownerIDs)).
		OrderExpr("med.collection ASC, med.created_at ASC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("media: list owners: %w", err)
	}
	for _, item := range toMedia(rows) {
		grouped[item.OwnerID] = append(grouped[item.OwnerID], item)
	}
	return grouped, nil
}

// Delete removes one file slot.
func (s *Store) Delete(ctx context.Context, ownerType media.OwnerType, ownerID string, collection media.Collection) error {
	result, err := s.db.NewDelete().
		Model((*mediaRow)(nil)).
		Where("med.owner_type = ? AND med.owner_id = ? AND med.collection = ?",
			string(ownerType), ownerID, string(collection)).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("media: delete: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("media: delete rows: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: %s/%s/%s", media.ErrNotFound, ownerType, ownerID, collection)
	}
	return nil
}

func (s *Store) byOwnerCollection(ctx context.Context, ownerType media.OwnerType, ownerID string, collection media.Collection) (media.Media, error) {
	var row mediaRow
	if err := s.db.NewSelect().
		Model(&row).
		Where("med.owner_type = ? AND med.owner_id = ? AND med.collection = ?",
			string(ownerType), ownerID, string(collection)).
		Scan(ctx); err != nil {
		if database.IsNotFound(err) {
			return media.Media{}, fmt.Errorf("%w: %s/%s/%s", media.ErrNotFound, ownerType, ownerID, collection)
		}
		return media.Media{}, fmt.Errorf("media: find owner collection: %w", err)
	}
	return toMediaRow(row), nil
}

func toRow(item media.Media) mediaRow {
	return mediaRow{
		ID:         item.ID,
		OwnerType:  string(item.OwnerType),
		OwnerID:    item.OwnerID,
		Collection: string(item.Collection),
		Disk:       item.Disk,
		Path:       item.Path,
		FileName:   item.FileName,
		MIMEType:   item.MIMEType,
		Size:       item.Size,
		Width:      item.Width,
		Height:     item.Height,
		CreatedAt:  item.CreatedAt.UTC(),
		UpdatedAt:  item.UpdatedAt.UTC(),
	}
}

func toMediaRow(row mediaRow) media.Media {
	return media.Media{
		ID:         row.ID,
		OwnerType:  media.OwnerType(row.OwnerType),
		OwnerID:    row.OwnerID,
		Collection: media.Collection(row.Collection),
		Disk:       row.Disk,
		Path:       row.Path,
		FileName:   row.FileName,
		MIMEType:   row.MIMEType,
		Size:       row.Size,
		Width:      row.Width,
		Height:     row.Height,
		CreatedAt:  row.CreatedAt.UTC(),
		UpdatedAt:  row.UpdatedAt.UTC(),
	}
}

func toMedia(rows []mediaRow) []media.Media {
	items := make([]media.Media, 0, len(rows))
	for _, row := range rows {
		items = append(items, toMediaRow(row))
	}
	return items
}
