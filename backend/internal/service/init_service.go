package service

import (
	"context"
	"log"

	"community-nexus/internal/model"
	"community-nexus/internal/repository"
	"community-nexus/pkg/utils"

	"github.com/google/uuid"
)

const (
	DefaultAdminPassword = "admin123"
)

func InitSuperAdmin(userRepo repository.UserRepository) error {
	log.Println("正在检查超级管理员账户...")

	adminID, err := uuid.Parse("00000000-0000-0000-0000-000000000001")
	if err != nil {
		return err
	}

	existingAdmin, err := userRepo.FindByID(context.Background(), adminID)
	if err != nil {
		log.Printf("查找超级管理员时出错: %v", err)
		return err
	}

	if existingAdmin != nil {
		log.Println("超级管理员账户已存在，正在验证密码...")

		if utils.CheckPassword(DefaultAdminPassword, existingAdmin.Password) {
			log.Println("超级管理员密码验证成功，无需重置")
			return nil
		}

		log.Println("超级管理员密码无效，正在重置密码...")
		hashedPassword, err := utils.HashPassword(DefaultAdminPassword)
		if err != nil {
			log.Printf("密码哈希生成失败: %v", err)
			return err
		}

		err = userRepo.UpdatePassword(context.Background(), adminID, hashedPassword)
		if err != nil {
			log.Printf("密码重置失败: %v", err)
			return err
		}

		log.Printf("超级管理员密码已重置为: %s", DefaultAdminPassword)
		return nil
	}

	log.Println("超级管理员账户不存在，正在创建...")

	hashedPassword, err := utils.HashPassword(DefaultAdminPassword)
	if err != nil {
		log.Printf("密码哈希生成失败: %v", err)
		return err
	}

	adminRole, err := userRepo.FindRoleByName(context.Background(), "admin")
	if err != nil {
		log.Printf("查找管理员角色失败: %v", err)
		return err
	}

	if adminRole == nil {
		log.Println("管理员角色不存在，初始化可能未完成")
		return nil
	}

	phone := "13800138000"
	email := "admin@community.com"
	newAdmin := &model.User{
		ID:           adminID,
		Username:     "admin",
		Password:     hashedPassword,
		Name:         "超级管理员",
		Phone:        &phone,
		Email:        &email,
		Status:       "active",
		IsSuperAdmin: true,
	}

	err = userRepo.Create(context.Background(), newAdmin)
	if err != nil {
		log.Printf("创建超级管理员失败: %v", err)
		return err
	}

	err = userRepo.AddUserRole(context.Background(), adminID, adminRole.ID)
	if err != nil {
		log.Printf("为超级管理员分配角色失败: %v", err)
		return err
	}

	log.Printf("超级管理员账户创建成功，用户名: admin, 密码: %s", DefaultAdminPassword)

	return nil
}
