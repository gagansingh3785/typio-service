package repository

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
)

type BaseRepository interface {
	NamedGetRow(ctx context.Context, tx *sqlx.Tx, query string, dest interface{}, arg interface{}) error
	NamedQueryRow(ctx context.Context, tx *sqlx.Tx, query string, dest interface{}, arg interface{}) error
	NamedExec(ctx context.Context, tx *sqlx.Tx, query string, arg interface{}) (int64, error)
}

type baseRepository struct {
	db *sqlx.DB
}

func NewBaseRepository(db *sqlx.DB) BaseRepository {
	return &baseRepository{
		db: db,
	}
}

func (r *baseRepository) NamedGetRow(ctx context.Context, tx *sqlx.Tx, query string, dest interface{}, arg interface{}) error {
	query, args, err := r.db.BindNamed(query, arg)
	if err != nil {
		return err
	}

	if tx != nil {
		return tx.GetContext(ctx, dest, query, args...)
	}

	return r.db.GetContext(ctx, dest, query, args...)
}

func (r *baseRepository) NamedQueryRow(ctx context.Context, tx *sqlx.Tx, query string, dest interface{}, arg interface{}) error {
	query, args, err := r.db.BindNamed(query, arg)
	if err != nil {
		return err
	}

	if tx != nil {
		row := tx.QueryRowxContext(ctx, query, args...)
		return row.StructScan(dest)
	}

	row := r.db.QueryRowxContext(ctx, query, args...)
	return row.StructScan(dest)
}

func (r *baseRepository) NamedExec(ctx context.Context, tx *sqlx.Tx, query string, arg interface{}) (int64, error) {
	query, args, err := r.db.BindNamed(query, arg)
	if err != nil {
		return 0, err
	}

	if tx != nil {
		result, err := tx.ExecContext(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		return r.getRowsAffected(result)
	}

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return r.getRowsAffected(result)
}

func (r *baseRepository) getRowsAffected(result sql.Result) (int64, error) {
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	return rowsAffected, nil
}
