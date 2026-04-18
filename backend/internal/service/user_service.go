package service

import (
	"context"
	"errors"

	"community-nexus/internal/model"
	"community-nexus/internal/repository"
	"community-nexus/pkg/utils"

	"github.com/google/uuid"
)

var (
	SuperAdminID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
)

type UserService interface {
	GetAllUsers(ctx context.Context) ([]model.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	CreateUser(ctx context.Context, req *CreateUserRequest, operatorID uuid.UUID) (*model.User, error)
	UpdateUser(ctx context.Context, id uuid.UUID, req *UpdateUserRequest, operatorID uuid.UUID) (*model.User, error)
	DeleteUser(ctx context.Context, id uuid.UUID, operatorID uuid.UUID) error
	UpdatePassword(ctx context.Context, userID uuid.UUID, oldPassword string, newPassword string, operatorID uuid.UUID) error
	ResetPassword(ctx context.Context, userID uuid.UUID, newPassword string, operatorID uuid.UUID) error
	GetAllRoles(ctx context.Context) ([]model.Role, error)
	IsSuperAdmin(ctx context.Context, userID uuid.UUID) (bool, error)
}

type CreateUserRequest struct {
	Username string   `json:"username" binding:"required"`
	Password string   `json:"password" binding:"required"`
	Name     string   `json:"name" binding:"required"`
	Phone    string   `json:"phone"`
	Email    string   `json:"email"`
	Status   string   `json:"status"`
	Roles    []string `json:"roles"`
}

type UpdateUserRequest struct {
	Username string   `json:"username"`
	Name     string   `json:"name"`
	Phone    string   `json:"phone"`
	Email    string   `json:"email"`
	Status   string   `json:"status"`
	Roles    []string `json:"roles"`
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

func (s *userService) IsSuperAdmin(ctx context.Context, userID uuid.UUID) (bool, error) {
	if userID == SuperAdminID {
		return true, nil
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return false, err
	}

	if user == nil {
		return false, errors.New("用户不存在")
	}

	return user.IsSuperAdmin, nil
}

func (s *userService) GetAllUsers(ctx context.Context) ([]model.User, error) {
	users, err := s.userRepo.FindAllUsers(ctx)
	if err != nil {
		return nil, err
	}

	for i := range users {
		roles, err := s.userRepo.GetUserRoles(ctx, users[i].ID)
		if err == nil {
			users[i].Roles = roles
		}
	}

	return users, nil
}

func (s *userService) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("用户不存在")
	}

	roles, err := s.userRepo.GetUserRoles(ctx, id)
	if err == nil {
		user.Roles = roles
	}

	return user, nil
}

func (s *userService) CreateUser(ctx context.Context, req *CreateUserRequest, operatorID uuid.UUID) (*model.User, error) {
	isSuperAdmin, err := s.IsSuperAdmin(ctx, operatorID)
	if err != nil {
		return nil, err
	}

	if !isSuperAdmin {
		return nil, errors.New("只有超级管理员才能创建用户")
	}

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

	status := req.Status
	if status == "" {
		status = "active"
	}

	user := &model.User{
		ID:           uuid.New(),
		Username:     req.Username,
		Password:     hashedPassword,
		Name:         req.Name,
		Status:       status,
		IsSuperAdmin: false,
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

	if len(req.Roles) > 0 {
		for _, roleName := range req.Roles {
			role, err := s.userRepo.FindRoleByName(ctx, roleName)
			if err == nil && role != nil {
				s.userRepo.AddUserRole(ctx, user.ID, role.ID)
			}
		}
	}

	roles, err := s.userRepo.GetUserRoles(ctx, user.ID)
	if err == nil {
		user.Roles = roles
	}

	return user, nil
}

func (s *userService) UpdateUser(ctx context.Context, id uuid.UUID, req *UpdateUserRequest, operatorID uuid.UUID) (*model.User, error) {
	isSuperAdmin, err := s.IsSuperAdmin(ctx, operatorID)
	if err != nil {
		return nil, err
	}

	if !isSuperAdmin {
		return nil, errors.New("只有超级管理员才能更新用户")
	}

	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("用户不存在")
	}

	if user.IsSuperAdmin && id != operatorID {
		return nil, errors.New("超级管理员只能由自己修改")
	}

	if req.Username != "" && req.Username != user.Username {
		existingUser, err := s.userRepo.FindByUsername(ctx, req.Username)
		if err != nil {
			return nil, err
		}
		if existingUser != nil && existingUser.ID != id {
			return nil, errors.New("用户名已存在")
		}
		user.Username = req.Username
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Phone != "" {
		user.Phone = &req.Phone
	}
	if req.Email != "" {
		user.Email = &req.Email
	}
	if req.Status != "" {
		user.Status = req.Status
	}

	err = s.userRepo.Update(ctx, user)
	if err != nil {
		return nil, err
	}

	if req.Roles != nil && !user.IsSuperAdmin {
		err = s.userRepo.RemoveAllUserRoles(ctx, id)
		if err != nil {
			return nil, err
		}

		for _, roleName := range req.Roles {
			role, err := s.userRepo.FindRoleByName(ctx, roleName)
			if err == nil && role != nil {
				s.userRepo.AddUserRole(ctx, id, role.ID)
			}
		}
	}

	roles, err := s.userRepo.GetUserRoles(ctx, id)
	if err == nil {
		user.Roles = roles
	}

	return user, nil
}

func (s *userService) DeleteUser(ctx context.Context, id uuid.UUID, operatorID uuid.UUID) error {
	isSuperAdmin, err := s.IsSuperAdmin(ctx, operatorID)
	if err != nil {
		return err
	}

	if !isSuperAdmin {
		return errors.New("只有超级管理员才能删除用户")
	}

	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if user == nil {
		return errors.New("用户不存在")
	}

	if user.IsSuperAdmin {
		return errors.New("超级管理员无法被删除")
	}

	err = s.userRepo.RemoveAllUserRoles(ctx, id)
	if err != nil {
		return err
	}

	return s.userRepo.Delete(ctx, id)
}

func (s *userService) UpdatePassword(ctx context.Context, userID uuid.UUID, oldPassword string, newPassword string, operatorID uuid.UUID) error {
	if userID != operatorID {
		return errors.New("只能修改自己的密码")
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	if user == nil {
		return errors.New("用户不存在")
	}

	if !utils.CheckPassword(oldPassword, user.Password) {
		return errors.New("原密码错误")
	}

	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	return s.userRepo.UpdatePassword(ctx, userID, hashedPassword)
}

func (s *userService) ResetPassword(ctx context.Context, userID uuid.UUID, newPassword string, operatorID uuid.UUID) error {
	isSuperAdmin, err := s.IsSuperAdmin(ctx, operatorID)
	if err != nil {
		return err
	}

	if !isSuperAdmin {
		return errors.New("只有超级管理员才能重置密码")
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	if user == nil {
		return errors.New("用户不存在")
	}

	if user.IsSuperAdmin && userID != operatorID {
		return errors.New("超级管理员的密码只能由自己修改")
	}

	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	return s.userRepo.UpdatePassword(ctx, userID, hashedPassword)
}

func (s *userService) GetAllRoles(ctx context.Context) ([]model.Role, error) {
	return s.userRepo.FindAllRoles(ctx)
}
