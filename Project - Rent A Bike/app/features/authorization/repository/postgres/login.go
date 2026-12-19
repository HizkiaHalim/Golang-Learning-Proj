package postgres

import (
	"rent_a_bike/app/features/authorization/utils/dto"
	dtoFeature "rent_a_bike/app/features/authorization/utils/dto"
	"rent_a_bike/internal/model/postgres"

	"gorm.io/gorm/clause"
)

func (r *RepositoryLoginStruct) Login(where clause.Expr) (data dto.UserResponse, err error) {
	var table postgres.Users
	selectData := []string{"id", "name", "username", "role", "password"}

	dbExec := r.DBUsers.Model(table).Select(selectData).Where(where).Find(&table)
	if dbExec.Error != nil {
		err = dbExec.Error
		return
	}

	data.Id = table.Id
	data.Name = table.Name
	data.Username = table.Username
	data.Password = table.Password
	data.Role = table.Role

	return
}

func (r *RepositoryLoginStruct) AddUser(req dtoFeature.RegisterRequest) (data dtoFeature.RegisterResponse, err error) {
	param := postgres.Users{
		Name:     req.Name,
		Role:     req.Role,
		Username: req.Username,
		Password: req.Password,
	}

	dbExec := r.DBUsers.Create(&param)

	if dbExec.Error != nil {
		err = dbExec.Error
		return
	}

	data.UserId = param.Id
	data.Name = param.Name
	data.Username = param.Username
	data.Role = param.Role

	return
}

func (r *RepositoryLoginStruct) UpdateUser(req dtoFeature.ChangeDetailRequest) (data dtoFeature.RegisterResponse, err error) {

	var table postgres.Users

	dbExec := r.DBUsers.Model(&table).Where("id = ?", req.Id).Updates(
		map[string]any{
			"Name":     req.Name,
			"Username": req.Username,
		})

	if dbExec.Error != nil {
		err = dbExec.Error
		return
	}

	data.UserId = req.Id
	data.Name = req.Name
	data.Username = req.Username

	return
}

func (r *RepositoryLoginStruct) UpdatePassword(req dtoFeature.ChangePasswordRequest) (data dtoFeature.RegisterResponse, err error) {

	var table postgres.Users

	dbExec := r.DBUsers.Model(&table).Where("id = ?", req.Id).Updates(
		map[string]any{
			"Password": req.New_Password,
		})

	if dbExec.Error != nil {
		err = dbExec.Error
		return
	}

	selectData := []string{"id", "name", "username", "role", "password"}

	dbExec = r.DBUsers.Model(table).Select(selectData).Where("id = ?", req.Id).Find(&table)

	data.UserId = table.Id
	data.Name = table.Name
	data.Username = table.Username

	return

}
