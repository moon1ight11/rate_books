package usersService

import (
	"fmt"
	"github.com/google/uuid"
	"rate_books/internal/api/models"
)

// добавление базового пользователя в БД
func (u *UsersService) UserAdd(user models.UserRegister) (uuid.UUID, error) {
	user.Role = models.RoleBasic

	userId, err := u.usersRepo.CreateUser(user.Name, user.Password, user.Email, string(user.Role))
	if err != nil {
		return uuid.Nil, err
	}

	return userId, nil
}

// добавление админа
func (u *UsersService) CreateAdmin(user models.UserRegister) (uuid.UUID, error) {
	user.Role = models.RoleAdmin

	adminId, err := u.usersRepo.CreateUser(
		user.Name,
		user.Password,
		user.Email,
		string(user.Role),
	)
	if err != nil {
		return uuid.Nil, err
	}

	return adminId, nil
}

// проверка на существование имени пользователя и занятости почты
func (u *UsersService) UserCheck(email string, name string) (bool, error) {
	numberExist, err := u.usersRepo.CheckUserName(name)
	if err != nil {
		return true, err
	}

	emailExist, err := u.usersRepo.CheckUserEmail(email)
	if err != nil {
		return true, err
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
func (u *UsersService) UserVerification(User models.UserAutorization) (models.UserGet, error) {
	foundUser, err := u.usersRepo.GetUserByEmail(User.Email)
	if err != nil {
		return models.UserGet{}, err
	}

	if foundUser.Password != User.Password {
		return models.UserGet{}, fmt.Errorf("passwords not match")
	}

	var user models.UserGet
	user.Id = foundUser.Id
	user.Name = foundUser.Name
	user.Email = foundUser.Email
	user.Role = models.Role(foundUser.Role)

	return user, nil
}

// получение информации пользователя
func (u *UsersService) UserGet(userId uuid.UUID) (models.UserGet, error) {
	userRepo, err := u.usersRepo.GetUserById(userId)
	if err != nil {
		return models.UserGet{}, err
	}

	var userApi models.UserGet
	userApi.Id = userRepo.Id
	userApi.Name = userRepo.Name
	userApi.Email = userRepo.Email
	userApi.Role = models.Role(userRepo.Role)

	return userApi, nil
}

// список пользователей
func (u *UsersService) UsersByRoleGet(role models.Role) ([]models.UserGet, error) {
	usersRepo, err := u.usersRepo.GetAllUsers(string(role))
	if err != nil {
		return nil, err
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
	name *string,
	password *string,
	email *string,
	ID uuid.UUID,
) error {
	// открываем транзакцию
	transaction, err := u.usersRepo.DataBase.DB.Begin()
	if err != nil {
		return err
	}

	// отложенно откатываем транзакцию
	defer transaction.Rollback()

	if name != nil {
		err = u.usersRepo.UpdateUserName(*name, ID, transaction)
		if err != nil {
			return err
		}
	}

	if password != nil {
		err = u.usersRepo.UpdateUserPassword(*password, ID, transaction)
		if err != nil {
			return err
		}
	}

	if email != nil {
		err = u.usersRepo.UpdateUserEmail(*email, ID, transaction)
		if err != nil {
			return err
		}
	}

	// если все ок - подтверждаем транзакцию
	transaction.Commit()
	return nil
}

// обновление роли
func (u *UsersService) UpdateRole(role models.Role, userId uuid.UUID) error {
	user, err := u.UserGet(userId)
	if err != nil {
		return nil
	}

	// проверяем, не совпадает ли роль с новой
	if user.Role == role {
		return fmt.Errorf("role already set")
	}

	// меняем роль в БД
	err = u.usersRepo.UpdateRole(string(role), userId)
	if err != nil {
		return err
	}

	return nil
}

// удаление пользователя
func (u *UsersService) UserDelete(userID uuid.UUID) error {
	err := u.usersRepo.DeleteUser(userID)
	if err != nil {
		return err
	}

	return nil
}
