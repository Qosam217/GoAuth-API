package service

import (
	"errors"
	"goAuth/internal/domain/model"
	"goAuth/internal/domain/repository"
	"goAuth/internal/infrastructure/cache"
	"goAuth/internal/infrastructure/security"
)

type AuthService struct {
	userRepo       repository.UserRepository
	authRepo       repository.AuthRepository
	roleRepo       repository.RoleRepository
	permissionRepo repository.PermissionRepository
}

func NewAuthService(
	userRepo repository.UserRepository,
	authRepo repository.AuthRepository,
	roleRepo repository.RoleRepository,
	permissionRepo repository.PermissionRepository,
) *AuthService {
	return &AuthService{
		userRepo:       userRepo,
		authRepo:       authRepo,
		roleRepo:       roleRepo,
		permissionRepo: permissionRepo,
	}
}

func (s *AuthService) Register(username, name, email, password string) error {
	existingUser, _ := s.userRepo.FindByEmail(email)
	if existingUser.ID != 0 {
		return errors.New("Email Already Exists!")
	}

	hashedPassword, err := security.HashPassword(password)
	if err != nil {
		return errors.New("Error occurred while hashing password")
	}

	user := model.User{
		Username: username,
		Name:     name,
		Email:    email,
		Password: hashedPassword,
	}

	return s.userRepo.Create(&user)
}

func (s *AuthService) Login(email, password string) (string, string, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", "", errors.New("Invalid Email or Password")
	}

	if !security.CheckPassword(password, user.Password) {
		return "", "", errors.New("Invalid Email or Password")
	}

	accessToken, err := security.GenerateAccessToken(user.ID, user.Username, user.Email)
	if err != nil {
		return "", "", errors.New("Error occurred while generating access token")
	}

	refreshToken, err := security.GenerateRefreshToken(user.ID)
	if err != nil {
		return "", "", errors.New("Error occurred while generating refresh token")
	}

	hashedRefreshToken := security.HashToken(refreshToken)

	// save refresh token
	err = s.userRepo.UpdateRefreshToken(user.Username, hashedRefreshToken)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *AuthService) RefreshToken(oldToken string) (string, string, error) {
	claims, err := security.ValidateToken(oldToken)
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}

	// ambil user_id dari claims
	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		return "", "", errors.New("invalid token claims")
	}
	userID := uint(userIDFloat)

	hashedToken := security.HashToken(oldToken)
	user, err := s.userRepo.FindByRefreshToken(hashedToken)
	if err != nil || user.ID != userID {
		return "", "", errors.New("invalid refresh token!")
	}

	// generate new access token
	newAccessToken, err := security.GenerateAccessToken(user.ID, user.Username, user.Email)
	if err != nil {
		return "", "", err
	}

	// generate new refresh token
	newRefreshToken, err := security.GenerateRefreshToken(user.ID)
	if err != nil {
		return "", "", err
	}

	// rotate refresh token
	newHashed := security.HashToken(newRefreshToken)
	err = s.userRepo.UpdateRefreshToken(user.Username, newHashed)
	if err != nil {
		return "", "", err
	}

	return newAccessToken, newRefreshToken, nil
}

func (s *AuthService) Logout(username string) error {
	return s.userRepo.DeleteRefreshToken(username)
}

func (s *AuthService) HasPermission(userID uint, resource, action string) (bool, error) {
	perms, err := s.authRepo.GetUserPermissions(userID)
	if err != nil {
		return false, err
	}

	target := resource + ":" + action

	for _, p := range perms {
		if p.Resource+":"+p.Action == target {
			return true, nil
		}
	}
	return false, nil
}

func (s *AuthService) AssignRole(actorID, targetUserID uint, roleName string) error {

	actorLevel, err := s.roleRepo.GetHighestRoleLevel(actorID)
	if err != nil {
		return err
	}

	role, err := s.roleRepo.FindByName(roleName)
	if err != nil {
		return errors.New("role not found")
	}

	// hanya boleh assign level dibawah dia
	if role.Level >= actorLevel {
		return errors.New("cannot assign equal or higher role")
	}

	return s.userRepo.AttachRole(targetUserID, role.ID)
}

func (s *AuthService) GetHighestRoleLevel(userID uint) (int, error) {
	var user model.User

	_, err := s.userRepo.FindByID(int64(userID))
	if err != nil {
		return 0, err
	}

	max := 0
	for _, role := range user.Roles {
		if role.Level > max {
			max = role.Level
		}
	}

	return max, nil
}

func (s *AuthService) AssignPermissionToRole(
	actorID uint,
	roleName string,
	resource string,
	action string,
) error {

	actorLevel, err := s.roleRepo.GetHighestRoleLevel(actorID)
	if err != nil {
		return err
	}

	role, err := s.roleRepo.FindByName(roleName)
	if err != nil {
		return err
	}

	// hanya boleh manage role bawah
	if role.Level >= actorLevel {
		return errors.New("cannot manage equal or higher role")
	}

	perm, err := s.permissionRepo.FindByResourceAndAction(resource, action)
	if err != nil {
		return errors.New("permission not found")
	}

	return s.roleRepo.AttachPermission(role.ID, perm.ID)
}

func (s *AuthService) AssignPermissionToUser(
	actorID uint,
	roleName string,
	resource string,
	action string,
) error {

	role, err := s.roleRepo.FindByName(roleName)
	if err != nil {
		return err
	}

	perm, err := s.permissionRepo.FindByResourceAndAction(resource, action)
	if err != nil {
		return errors.New("permission not found")
	}

	return s.roleRepo.AttachPermission(role.ID, perm.ID)
}

func (s *AuthService) LoadPermissionCache(pc *cache.PermissionCache) error {
	users, err := s.userRepo.FindAll()
	if err != nil {
		return err
	}

	result := map[uint][]string{}

	for _, user := range users {

		perms, err := s.authRepo.GetUserPermissions(user.ID)
		if err != nil {
			continue
		}

		var arr []string

		for _, p := range perms {
			arr = append(arr, p.Resource+":"+p.Action)
		}

		result[user.ID] = arr
	}

	pc.Replace(result)

	return nil
}
