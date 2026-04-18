package service

import (
	"context"
	"errors"

	"community-nexus/internal/config"
	"community-nexus/internal/model"
	"community-nexus/internal/repository"
	"community-nexus/pkg/jwt"
	"community-nexus/pkg/utils"

	"github.com/google/uuid"
)

type AuthService interface {
	Login(ctx context.Context, req *model.LoginRequest) (*model.LoginResponse, error)
	Register(ctx context.Context, req *model.RegisterRequest) (*model.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error)
}

type authService struct {
	userRepo repository.UserRepository
	config   *config.Config
}

func NewAuthService(userRepo repository.UserRepository, cfg *config.Config) AuthService {
	return &authService{
		userRepo: userRepo,
		config:   cfg,
	}
}

func (s *authService) Login(ctx context.Context, req *model.LoginRequest) (*model.LoginResponse, error) {
	user, err := s.userRepo.FindByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("用户名或密码错误")
	}

	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	if user.Status != "active" {
		return nil, errors.New("用户已被禁用")
	}

	roles, err := s.userRepo.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	user.Roles = roles

	token, err := jwt.GenerateToken(user.ID, roles, s.config.JWT.ExpireTime)
	if err != nil {
		return nil, err
	}

	return &model.LoginResponse{
		Token: token,
		User:  *user,
	}, nil
}

func (s *authService) Register(ctx context.Context, req *model.RegisterRequest) (*model.User, error) {
	existingUser, err := s.userRepo.FindByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}

	if existingUser != nil {
		return nil, errors.New("用户名已存在")
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		ID:       uuid.New(),
		Username: req.Username,
		Password: hashedPassword,
		Name:     req.Name,
		Status:   "active",
	}

	if req.Phone != "" {
		user.Phone = &req.Phone
	}
	if req.Email != "" {
		user.Email = &req.Email
	}

	err = s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	ownerRole, err := s.userRepo.FindRoleByName(ctx, "owner")
	if err == nil && ownerRole != nil {
		s.userRepo.AddUserRole(ctx, user.ID, ownerRole.ID)
	}

	return user, nil
}

func (s *authService) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("用户不存在")
	}

	roles, err := s.userRepo.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	user.Roles = roles
	return user, nil
}
