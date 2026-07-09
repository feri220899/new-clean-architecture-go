package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/newapp/backend/internal/domain/user"
	"github.com/newapp/backend/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

type UserUsecaseConfig struct {
	JWTSecret string
	AccessTTL time.Duration
}

type UserUsecase struct {
	userRepo user.Repository
	cfg      UserUsecaseConfig
}

func NewUserUsecase(userRepo user.Repository, cfg UserUsecaseConfig) *UserUsecase {
	return &UserUsecase{userRepo: userRepo, cfg: cfg}
}

type RegisterInput struct {
	FullName string
	Email    string
	Password string
}

// Register membuat akun baru dengan password ter-hash bcrypt.
func (u *UserUsecase) Register(ctx context.Context, in RegisterInput) (*user.User, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if existing, _ := u.userRepo.FindByEmail(ctx, in.Email); existing != nil {
		return nil, errors.New("email sudah terdaftar")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	newUser := &user.User{
		ID:           uuid.NewString(),
		FullName:     in.FullName,
		Email:        in.Email,
		PasswordHash: string(hash),
		Role:         user.RoleUser,
	}
	if err := u.userRepo.Create(ctx, newUser); err != nil {
		return nil, err
	}
	return newUser, nil
}

// Login memverifikasi kredensial dan mengembalikan access token.
func (u *UserUsecase) Login(ctx context.Context, email, password string) (string, *user.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	found, err := u.userRepo.FindByEmail(ctx, email)
	if err != nil || found == nil {
		return "", nil, errors.New("email atau password salah")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(found.PasswordHash), []byte(password)); err != nil {
		return "", nil, errors.New("email atau password salah")
	}

	token, _, err := jwt.GenerateToken(u.cfg.JWTSecret, jwt.TokenInput{
		UserID: found.ID,
		Role:   string(found.Role),
		Type:   jwt.TypeAccess,
		TTL:    u.cfg.AccessTTL,
	})
	if err != nil {
		return "", nil, err
	}
	return token, found, nil
}

// Profile mengambil data user berdasarkan ID (dipakai endpoint /me).
func (u *UserUsecase) Profile(ctx context.Context, id string) (*user.User, error) {
	return u.userRepo.FindByID(ctx, id)
}
