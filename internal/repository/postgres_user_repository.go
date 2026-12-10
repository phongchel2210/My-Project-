package repository

import (
	"context"
	"database/sql"
	"errors"
	"lesson5/internal/models"

	"github.com/jackc/pgx/v5/pgconn"
)

// Mã lỗi của PostgreSQL khi vi phạm ràng buộc UNIQUE (ở đây là trùng email)
const pgUniqueViolation = "23505"

// Danh sách cột dùng chung cho các câu SELECT
const userColumns = "uuid, name, email, age, password, status, level, created_at, updated_at"

// PostgresUserRepository lưu người dùng trong PostgreSQL thông qua thư viện chuẩn database/sql.
type PostgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) UserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) FindAll(ctx context.Context) ([]models.User, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+userColumns+" FROM users ORDER BY created_at")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (r *PostgresUserRepository) FindByUUID(ctx context.Context, uuid string) (models.User, error) {
	// $1 là tham số: giá trị được truyền riêng nên không bị lỗi SQL injection
	row := r.db.QueryRowContext(ctx, "SELECT "+userColumns+" FROM users WHERE uuid = $1", uuid)

	user, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrUserNotFound
	}
	return user, err
}

func (r *PostgresUserRepository) Create(ctx context.Context, user models.User) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO users (uuid, name, email, age, password, status, level, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		user.UUID, user.Name, user.Email, user.Age, user.Password,
		user.Status, user.Level, user.CreatedAt, user.UpdatedAt)
	return convertError(err)
}

func (r *PostgresUserRepository) Update(ctx context.Context, user models.User) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE users
		 SET name = $2, email = $3, age = $4, password = $5, status = $6, level = $7, updated_at = $8
		 WHERE uuid = $1`,
		user.UUID, user.Name, user.Email, user.Age, user.Password,
		user.Status, user.Level, user.UpdatedAt)
	if err != nil {
		return convertError(err)
	}
	return checkAffected(result)
}

func (r *PostgresUserRepository) Delete(ctx context.Context, uuid string) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM users WHERE uuid = $1", uuid)
	if err != nil {
		return err
	}
	return checkAffected(result)
}

// scanner là điểm chung của *sql.Row và *sql.Rows: cả hai đều có hàm Scan.
type scanner interface {
	Scan(dest ...any) error
}

// scanUser đọc một dòng kết quả vào struct User (thứ tự giống userColumns).
func scanUser(s scanner) (models.User, error) {
	var user models.User
	err := s.Scan(&user.UUID, &user.Name, &user.Email, &user.Age, &user.Password,
		&user.Status, &user.Level, &user.CreatedAt, &user.UpdatedAt)
	return user, err
}

// checkAffected trả về ErrUserNotFound nếu câu lệnh không tác động tới dòng nào.
func checkAffected(result sql.Result) error {
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrUserNotFound
	}
	return nil
}

// convertError đổi lỗi trùng email của PostgreSQL thành ErrEmailExists.
func convertError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		return ErrEmailExists
	}
	return err
}
