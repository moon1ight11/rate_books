package usersService

import (
	"context"
	"fmt"
	"rate_books/internal/api/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// добавление базового пользователя в БД
func (u *UsersService) UserAdd(ctx context.Context, user models.UserRegister) (uuid.UUID, error) {
	user.Role = models.RoleBasic

	hashedPass, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return uuid.Nil, err
	}

	userId, err := u.usersRepo.CreateUser(ctx, user.Name, string(hashedPass), user.Email, string(user.Role))
	if err != nil {
		return uuid.Nil, fmt.Errorf("Error in UserAdd: %w", err)
	}

	return userId, nil
}

// добавление админа
func (u *UsersService) CreateAdmin(ctx context.Context, user models.UserRegister) (uuid.UUID, error) {
	user.Role = models.RoleAdmin

	hashedPass, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return uuid.Nil, err
	}

	adminId, err := u.usersRepo.CreateUser(
		ctx,
		user.Name,
		string(hashedPass),
		user.Email,
		string(user.Role),
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("Error in CreateAdmin: %w", err)
	}

	return adminId, nil
}

// проверка на существование имени пользователя и занятости почты
func (u *UsersService) UserCheck(ctx context.Context, email string, name string) (bool, error) {
	numberExist, err := u.usersRepo.CheckUserName(ctx, name)
	if err != nil {
		return true, fmt.Errorf("Error in UserCheck: %w", err)
	}

	emailExist, err := u.usersRepo.CheckUserEmail(ctx, email)
	if err != nil {
		return true, fmt.Errorf("Error in UserCheck: %w", err)
	}

	if numberExist {
		return true, nil
	}

	if emailExist {
		return true, nil
	}

	return false, nil
}

// верификация пользователя
func (u *UsersService) UserVerification(ctx context.Context, User models.UserAutorization) (models.UserGet, error) {
	foundUser, err := u.usersRepo.GetUserByEmail(ctx, User.Email)
	if err != nil {
		return models.UserGet{}, fmt.Errorf("Error in UserVerification: %w", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(foundUser.Password), []byte(User.Password))
	if err != nil {
		return models.UserGet{}, fmt.Errorf("Error in UserVerification: passwords not match")
	}

	var user models.UserGet
	user.Id = foundUser.Id
	user.Name = foundUser.Name
	user.Email = foundUser.Email
	user.Role = models.Role(foundUser.Role)

	return user, nil
}

// получение информации пользователя
func (u *UsersService) UserGet(ctx context.Context, userId uuid.UUID) (models.UserGet, error) {
	userRepo, err := u.usersRepo.GetUserById(ctx, userId)
	if err != nil {
		return models.UserGet{}, fmt.Errorf("Error in UserGet: %w", err)
	}

	var userApi models.UserGet
	userApi.Id = userRepo.Id
	userApi.Name = userRepo.Name
	userApi.Email = userRepo.Email
	userApi.Role = models.Role(userRepo.Role)

	return userApi, nil
}

// список пользователей
func (u *UsersService) UsersByRoleGet(ctx context.Context, role models.Role) ([]models.UserGet, error) {
	usersRepo, err := u.usersRepo.GetAllUsers(ctx, string(role))
	if err != nil {
		return nil, fmt.Errorf("Error in UsersByRoleGet: %w", err)
	}

	var usersApi []models.UserGet

	for i := range usersRepo {
		var userApi models.UserGet

		userApi.Id = usersRepo[i].Id
		userApi.Name = usersRepo[i].Name
		userApi.Email = usersRepo[i].Email
		userApi.Role = models.Role(usersRepo[i].Role)

		usersApi = append(usersApi, userApi)
	}

	return usersApi, nil
}

// обновление пользователя
func (u *UsersService) UserUpdate(
	ctx context.Context,
	name *string,
	password *string,
	email *string,
	ID uuid.UUID,
) error {
	// открываем транзакцию
	transaction, err := u.usersRepo.DataBase.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("Error in UserUpdate: %w", err)
	}

	// отложенно откатываем транзакцию
	defer transaction.Rollback()

	if name != nil {
		err = u.usersRepo.UpdateUserName(ctx, *name, ID, transaction)
		if err != nil {
			return fmt.Errorf("Error in UserUpdate: %w", err)
		}
	}

	if password != nil {
		hashedPass, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("Error in UserUpdate: %w", err)
		}
		err = u.usersRepo.UpdateUserPassword(ctx, string(hashedPass), ID, transaction)
		if err != nil {
			return fmt.Errorf("Error in UserUpdate: %w", err)
		}
	}

	if email != nil {
		err = u.usersRepo.UpdateUserEmail(ctx, *email, ID, transaction)
		if err != nil {
			return fmt.Errorf("Error in UserUpdate: %w", err)
		}
	}

	// если все ок - подтверждаем транзакцию
	err = transaction.Commit()
	if err != nil {
		return fmt.Errorf("Error in UserUpdate: %w", err)
	}
	return nil
}

// обновление роли
func (u *UsersService) UpdateRole(ctx context.Context, role models.Role, userId uuid.UUID) error {
	user, err := u.UserGet(ctx, userId)
	if err != nil {
		return fmt.Errorf("Error in UpdateRole: %w", err)
	}

	// проверяем, не совпадает ли роль с новой
	if user.Role == role {
		return fmt.Errorf("Error in UpdateRole: role already set")
	}

	// меняем роль в БД
	err = u.usersRepo.UpdateRole(ctx, string(role), userId)
	if err != nil {
		return fmt.Errorf("Error in UpdateRole: %w", err)
	}

	return nil
}

// удаление пользователя
func (u *UsersService) UserDelete(ctx context.Context, userID uuid.UUID) error {
	err := u.usersRepo.DeleteUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("Error in UserDelete: %w", err)
	}

	return nil
}
