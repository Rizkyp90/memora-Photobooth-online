package repositories

import (
	"database/sql"
	"errors"

	"github.com/go-sql-driver/mysql"

	"memora/backend/internal/apperr"
)

type rowScanner interface{ Scan(dest ...any) error }

// ListFilter is shared by the catalog list queries.
type ListFilter struct {
	ActiveOnly bool
	Category   string
	Query      string
}

// mapErr converts driver errors into application errors.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.ErrNotFound
	}
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		switch me.Number {
		case 1062:
			return apperr.ErrConflict
		case 1451:
			return apperr.ErrInUse
		case 1452:
			return apperr.Invalid("A selected category, frame, backdrop, font or sticker does not exist.")
		}
	}
	return err
}

func affected(res sql.Result, err error) error {
	if err != nil {
		return mapErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperr.ErrNotFound
	}
	return nil
}
