package users

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"rate_books/internal/models"
	"rate_books/internal/repos/db"
)

func (r *userRepo) conn(ctx context.Context) db.Querier {
	return db.Conn(ctx, r.pool)
}

func (r *userBookRepo) conn(ctx context.Context) db.Querier {
	return db.Conn(ctx, r.pool)
}

func (r *userRepo) Create(ctx context.Context, u *models.User) error {
	const q = `
		INSERT INTO users (id, username, email, password_hash, birth_date, is_admin)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at, updated_at`
	return r.conn(ctx).QueryRow(ctx, q,
		u.ID, u.Username, u.Email, u.PasswordHash, u.BirthDate, u.IsAdmin,
	).Scan(&u.CreatedAt, &u.UpdatedAt)
}

func (r *userRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	const q = `SELECT id, username, email, password_hash, birth_date, is_admin, created_at, updated_at
	           FROM users WHERE id = $1`
	return db.ScanUser(r.conn(ctx).QueryRow(ctx, q, id))
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	const q = `SELECT id, username, email, password_hash, birth_date, is_admin, created_at, updated_at
	           FROM users WHERE email = $1`
	return db.ScanUser(r.conn(ctx).QueryRow(ctx, q, email))
}

func (r *userRepo) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	const q = `SELECT id, username, email, password_hash, birth_date, is_admin, created_at, updated_at
	           FROM users WHERE username = $1`
	return db.ScanUser(r.conn(ctx).QueryRow(ctx, q, username))
}

func (r *userRepo) Update(ctx context.Context, u *models.User) error {
	const q = `UPDATE users
	           SET username = $2, email = $3, birth_date = $4
	           WHERE id = $1
	           RETURNING updated_at`
	return r.conn(ctx).QueryRow(ctx, q, u.ID, u.Username, u.Email, u.BirthDate).Scan(&u.UpdatedAt)
}

func (r *userRepo) UpdatePasswordHash(ctx context.Context, id uuid.UUID, hash string) error {
	_, err := r.conn(ctx).Exec(ctx, `UPDATE users SET password_hash = $2 WHERE id = $1`, id, hash)
	return err
}

func (r *userRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.conn(ctx).Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	return err
}

func (r *userRepo) List(ctx context.Context, search string, page, limit int) ([]*models.User, int, error) {
	offset := (page - 1) * limit
	args := []any{}
	where := ""
	if search != "" {
		where = ` WHERE username ILIKE $1 OR email ILIKE $1`
		args = append(args, "%"+search+"%")
	}
	countQ := `SELECT COUNT(*) FROM users` + where
	var total int
	if err := r.conn(ctx).QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listQ := `SELECT id, username, email, password_hash, birth_date, is_admin, created_at, updated_at
	          FROM users` + where + ` ORDER BY created_at DESC LIMIT ` + db.ArgIdx(len(args)+1) + ` OFFSET ` + db.ArgIdx(len(args)+2)
	args = append(args, limit, offset)

	rows, err := r.conn(ctx).Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []*models.User
	for rows.Next() {
		u, err := db.ScanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, u)
	}
	return out, total, rows.Err()
}

func (r *userBookRepo) Create(ctx context.Context, ub *models.UserBook) error {
	const q = `
		INSERT INTO user_books (id, user_id, book_id, status, rating, read_date, read_date_precision, comment)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING created_at, updated_at`
	return r.conn(ctx).QueryRow(ctx, q,
		ub.ID, ub.UserID, ub.BookID, ub.Status,
		ub.Rating, ub.ReadDate, ub.ReadDatePrecision, ub.Comment,
	).Scan(&ub.CreatedAt, &ub.UpdatedAt)
}

func (r *userBookRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.UserBook, error) {
	const q = `
		SELECT ub.id, ub.user_id, ub.book_id, ub.status, ub.rating, ub.read_date, ub.read_date_precision,
		       ub.comment, ub.deleted_at, ub.created_at, ub.updated_at,
		       b.id, b.title, b.author_id, b.release_date, b.created_by,
		       b.deleted_at, b.created_at, b.updated_at,
		       a.id, a.first_name, a.last_name, a.middle_name,
		       c.file_path
		FROM user_books ub
		JOIN books b   ON b.id = ub.book_id
		JOIN authors a ON a.id = b.author_id
		LEFT JOIN covers c ON c.book_id = b.id
		WHERE ub.id = $1 AND ub.deleted_at IS NULL`
	return r.scanUserBookFull(ctx, q, id)
}

func (r *userBookRepo) Update(ctx context.Context, ub *models.UserBook) error {
	const q = `
		UPDATE user_books
		SET status = $2, rating = $3, read_date = $4, read_date_precision = $5, comment = $6, deleted_at = NULL
		WHERE id = $1
		RETURNING updated_at`
	return r.conn(ctx).QueryRow(ctx, q,
		ub.ID, ub.Status, ub.Rating, ub.ReadDate, ub.ReadDatePrecision, ub.Comment,
	).Scan(&ub.UpdatedAt)
}

func (r *userBookRepo) GetByUserAndBook(ctx context.Context, userID, bookID uuid.UUID) (*models.UserBook, error) {
	const q = `SELECT id, user_id, book_id, status, rating, read_date, read_date_precision,
	                  comment, deleted_at, created_at, updated_at
	           FROM user_books WHERE user_id = $1 AND book_id = $2`
	ub := &models.UserBook{}
	err := r.conn(ctx).QueryRow(ctx, q, userID, bookID).Scan(
		&ub.ID, &ub.UserID, &ub.BookID, &ub.Status, &ub.Rating, &ub.ReadDate, &ub.ReadDatePrecision,
		&ub.Comment, &ub.DeletedAt, &ub.CreatedAt, &ub.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, db.ErrNotFound
	}
	return ub, err
}

func (r *userBookRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	_, err := r.conn(ctx).Exec(ctx,
		`UPDATE user_books SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	return err
}

func (r *userBookRepo) List(ctx context.Context, f MyBooksFilter, page, limit int) ([]*models.UserBook, int, error) {
	var (
		conds []string
		args  []any
	)

	args = append(args, f.UserID)
	conds = append(conds, "ub.user_id = $1")
	conds = append(conds, "ub.deleted_at IS NULL")

	if f.Status != "" {
		args = append(args, f.Status)
		conds = append(conds, fmt.Sprintf("ub.status = $%d", len(args)))
	}
	if f.BookID != nil {
		args = append(args, *f.BookID)
		conds = append(conds, fmt.Sprintf("ub.book_id = $%d", len(args)))
	}
	if len(f.GenreIDs) > 0 {
		args = append(args, f.GenreIDs)
		conds = append(conds, fmt.Sprintf(
			"EXISTS (SELECT 1 FROM book_genres bg WHERE bg.book_id = ub.book_id AND bg.genre_id = ANY($%d))",
			len(args)))
	}
	if f.AuthorID != nil {
		args = append(args, *f.AuthorID)
		conds = append(conds, fmt.Sprintf("b.author_id = $%d", len(args)))
	}
	if f.ReadDateFrom != nil {
		args = append(args, *f.ReadDateFrom)
		conds = append(conds, fmt.Sprintf("ub.read_date >= $%d", len(args)))
	}
	if f.ReadDateTo != nil {
		args = append(args, *f.ReadDateTo)
		conds = append(conds, fmt.Sprintf("ub.read_date <= $%d", len(args)))
	}
	if f.ReleaseDateFrom != nil {
		args = append(args, *f.ReleaseDateFrom)
		conds = append(conds, fmt.Sprintf("b.release_date >= $%d", len(args)))
	}
	if f.ReleaseDateTo != nil {
		args = append(args, *f.ReleaseDateTo)
		conds = append(conds, fmt.Sprintf("b.release_date <= $%d", len(args)))
	}
	if f.RatingFrom != nil {
		args = append(args, *f.RatingFrom)
		conds = append(conds, fmt.Sprintf("ub.rating >= $%d", len(args)))
	}
	if f.RatingTo != nil {
		args = append(args, *f.RatingTo)
		conds = append(conds, fmt.Sprintf("ub.rating <= $%d", len(args)))
	}
	if f.Search != "" {
		args = append(args, "%"+f.Search+"%")
		conds = append(conds, fmt.Sprintf("b.title ILIKE $%d", len(args)))
	}

	where := " WHERE " + strings.Join(conds, " AND ")

	orderBy := " ORDER BY ub.rating DESC NULLS LAST"
	switch f.Sort {
	case "rating_asc":
		orderBy = " ORDER BY ub.rating ASC NULLS LAST"
	case "read_date_desc":
		orderBy = " ORDER BY ub.read_date DESC NULLS LAST"
	case "read_date_asc":
		orderBy = " ORDER BY ub.read_date ASC NULLS LAST"
	case "title_asc":
		orderBy = " ORDER BY b.title ASC"
	case "title_desc":
		orderBy = " ORDER BY b.title DESC"
	case "author_asc":
		orderBy = " ORDER BY a.last_name ASC, a.first_name ASC"
	case "author_desc":
		orderBy = " ORDER BY a.last_name DESC, a.first_name DESC"
	case "created_at_desc":
		orderBy = " ORDER BY ub.created_at DESC"
	}

	countQ := `
		SELECT COUNT(*)
		FROM user_books ub
		JOIN books b   ON b.id = ub.book_id
		JOIN authors a ON a.id = b.author_id` + where
	var total int
	if err := r.conn(ctx).QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listQ := `
		SELECT ub.id, ub.user_id, ub.book_id, ub.status, ub.rating, ub.read_date, ub.read_date_precision,
		       ub.comment, ub.deleted_at, ub.created_at, ub.updated_at,
		       b.id, b.title, b.author_id, b.release_date, b.created_by,
		       b.deleted_at, b.created_at, b.updated_at,
		       a.id, a.first_name, a.last_name, a.middle_name,
		       c.file_path
		FROM user_books ub
		JOIN books b   ON b.id = ub.book_id
		JOIN authors a ON a.id = b.author_id
		LEFT JOIN covers c ON c.book_id = b.id` + where + orderBy + fmt.Sprintf(
		` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)
	args = append(args, limit, (page-1)*limit)

	rows, err := r.conn(ctx).Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []*models.UserBook
	for rows.Next() {
		ub, err := r.scanUserBookRow(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, ub)
	}
	return out, total, rows.Err()
}

func (r *userBookRepo) SoftDeleteByBook(ctx context.Context, bookID uuid.UUID) error {
	_, err := r.conn(ctx).Exec(ctx,
		`UPDATE user_books SET deleted_at = NOW() WHERE book_id = $1 AND deleted_at IS NULL`, bookID)
	return err
}

func (r *userBookRepo) SoftDeleteByAuthor(ctx context.Context, authorID uuid.UUID) error {
	_, err := r.conn(ctx).Exec(ctx, `
		UPDATE user_books SET deleted_at = NOW()
		WHERE deleted_at IS NULL
		  AND book_id IN (SELECT id FROM books WHERE author_id = $1 AND deleted_at IS NULL)`,
		authorID)
	return err
}

// MoveWithConflictResolve — переносит все user_books с fromBookID на toBookID.
// При конфликте UNIQUE (user_id, book_id) оставляем запись с более поздним updated_at,
// старую помечаем deleted_at = NOW().
func (r *userBookRepo) MoveWithConflictResolve(ctx context.Context, fromBookID, toBookID uuid.UUID) error {
	q := r.conn(ctx)
	const findConflicts = `
		SELECT a.user_id
		FROM user_books a
		JOIN user_books b ON b.user_id = a.user_id AND b.book_id = $2
		WHERE a.book_id = $1 AND a.deleted_at IS NULL AND b.deleted_at IS NULL`
	rows, err := q.Query(ctx, findConflicts, fromBookID, toBookID)
	if err != nil {
		return err
	}
	var conflictUserIDs []uuid.UUID
	for rows.Next() {
		var uid uuid.UUID
		if err := rows.Scan(&uid); err != nil {
			rows.Close()
			return err
		}
		conflictUserIDs = append(conflictUserIDs, uid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, uid := range conflictUserIDs {
		const resolveQ = `
			WITH pair AS (
				SELECT id, book_id, updated_at
				FROM user_books
				WHERE user_id = $1
				  AND book_id IN ($2, $3)
				  AND deleted_at IS NULL
			), keep_row AS (
				SELECT id FROM pair ORDER BY updated_at DESC LIMIT 1
			), drop_row AS (
				SELECT id FROM pair WHERE id NOT IN (SELECT id FROM keep_row)
			)
			UPDATE user_books SET deleted_at = NOW()
			WHERE id IN (SELECT id FROM drop_row)`
		if _, err := q.Exec(ctx, resolveQ, uid, fromBookID, toBookID); err != nil {
			return err
		}
	}

	const moveQ = `
		UPDATE user_books SET book_id = $2
		WHERE book_id = $1 AND deleted_at IS NULL`
	_, err = q.Exec(ctx, moveQ, fromBookID, toBookID)
	return err
}

func (r *userBookRepo) scanUserBookFull(ctx context.Context, q string, args ...any) (*models.UserBook, error) {
	row := r.conn(ctx).QueryRow(ctx, q, args...)
	ub, err := r.scanUserBookRow(row)
	if err != nil {
		return nil, err
	}
	const gQ = `SELECT g.id, g.name FROM genres g
	            JOIN book_genres bg ON bg.genre_id = g.id
	            WHERE bg.book_id = $1 ORDER BY g.name`
	rows, err := r.conn(ctx).Query(ctx, gQ, ub.BookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var g models.Genre
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, err
		}
		ub.Book.Genres = append(ub.Book.Genres, g)
	}
	return ub, rows.Err()
}

func (r *userBookRepo) scanUserBookRow(row db.RowScanner) (*models.UserBook, error) {
	ub := &models.UserBook{Book: &models.Book{Author: &models.Author{}}}
	var (
		bDeletedAt *time.Time
		coverPath  *string
	)
	err := row.Scan(
		&ub.ID, &ub.UserID, &ub.BookID, &ub.Status, &ub.Rating, &ub.ReadDate, &ub.ReadDatePrecision,
		&ub.Comment, &ub.DeletedAt, &ub.CreatedAt, &ub.UpdatedAt,
		&ub.Book.ID, &ub.Book.Title, &ub.Book.AuthorID, &ub.Book.ReleaseDate, &ub.Book.CreatedBy,
		&bDeletedAt, &ub.Book.CreatedAt, &ub.Book.UpdatedAt,
		&ub.Book.Author.ID, &ub.Book.Author.FirstName, &ub.Book.Author.LastName, &ub.Book.Author.MiddleName,
		&coverPath,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, db.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	ub.Book.DeletedAt = bDeletedAt
	ub.Book.CoverPath = coverPath
	return ub, nil
}
