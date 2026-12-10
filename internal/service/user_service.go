package service

import (
	"context"
	"errors"
	"lesson5/internal/models"
	"lesson5/internal/repository"
	"lesson5/internal/utils"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	repo      repository.UserRepository
	publisher EventPublisher
}

func NewUserService(repo repository.UserRepository, publisher EventPublisher) UserService {
	return &userService{
		repo:      repo,
		publisher: publisher,
	}
}

func (us *userService) GetAllUsers(ctx context.Context) ([]models.User, error) {
	users, err := us.repo.FindAll(ctx)
	if err != nil {
		return nil, convertRepoError(err)
	}
	return users, nil
}

func (us *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.User, error) {
	// Không lưu mật khẩu gốc, chỉ lưu bản đã băm bằng bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, utils.WrapError(err, "failed to hash password", utils.ErrCodeInternal)
	}

	now := time.Now().UTC()
	user := models.User{
		UUID:      uuid.New().String(),
		Name:      strings.TrimSpace(req.Name),
		Email:     utils.NormalizeString(req.Email),
		Age:       req.Age,
		Password:  string(hashedPassword),
		Status:    req.Status,
		Level:     req.Level,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Repository trả về ErrEmailExists nếu email đã có người dùng
	if err := us.repo.Create(ctx, user); err != nil {
		return models.User{}, convertRepoError(err)
	}

	us.publishEvent(ctx, models.EventUserCreated, user)
	return user, nil
}

func (us *userService) GetUserByUUID(ctx context.Context, uuid string) (models.User, error) {
	user, err := us.repo.FindByUUID(ctx, uuid)
	if err != nil {
		return models.User{}, convertRepoError(err)
	}
	return user, nil
}

func (us *userService) UpdateUser(ctx context.Context, uuid string, req models.UpdateUserRequest) (models.User, error) {
	user, err := us.repo.FindByUUID(ctx, uuid)
	if err != nil {
		return models.User{}, convertRepoError(err)
	}

	user.Name = strings.TrimSpace(req.Name)
	user.Email = utils.NormalizeString(req.Email)
	user.Age = req.Age
	user.Status = req.Status
	user.Level = req.Level
	user.UpdatedAt = time.Now().UTC()

	// Chỉ đổi mật khẩu khi client gửi mật khẩu mới
	if req.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return models.User{}, utils.WrapError(err, "failed to hash password", utils.ErrCodeInternal)
		}
		user.Password = string(hashedPassword)
	}

	if err := us.repo.Update(ctx, user); err != nil {
		return models.User{}, convertRepoError(err)
	}

	us.publishEvent(ctx, models.EventUserUpdated, user)
	return user, nil
}

func (us *userService) DeleteUser(ctx context.Context, uuid string) error {
	// Lấy người dùng trước khi xóa để có email ghi vào sự kiện
	user, err := us.repo.FindByUUID(ctx, uuid)
	if err != nil {
		return convertRepoError(err)
	}

	if err := us.repo.Delete(ctx, uuid); err != nil {
		return convertRepoError(err)
	}

	us.publishEvent(ctx, models.EventUserDeleted, user)
	return nil
}

// publishEvent gửi sự kiện qua message broker.
// Nếu gửi lỗi thì chỉ ghi log, vì dữ liệu đã được lưu thành công rồi.
func (us *userService) publishEvent(ctx context.Context, eventType string, user models.User) {
	event := models.UserEvent{
		Type:     eventType,
		UserUUID: user.UUID,
		Email:    user.Email,
		Time:     time.Now().UTC(),
	}
	if err := us.publisher.Publish(ctx, event); err != nil {
		log.Printf("Gửi sự kiện %s thất bại: %v", eventType, err)
	}
}

// convertRepoError đổi lỗi của repository thành AppError có mã lỗi và HTTP status phù hợp.
func convertRepoError(err error) error {
	switch {
	case errors.Is(err, repository.ErrUserNotFound):
		return utils.NewError("user not found", utils.ErrCodeNotFound)
	case errors.Is(err, repository.ErrEmailExists):
		return utils.NewError("email already exists", utils.ErrCodeConflict)
	default:
		return utils.WrapError(err, "database error", utils.ErrCodeInternal)
	}
}
