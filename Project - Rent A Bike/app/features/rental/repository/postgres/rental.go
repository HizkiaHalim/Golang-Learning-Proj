package postgres

import (
	"fmt"
	dtoFeature "rent_a_bike/app/features/rental/utils/dto"
	dtoCommon "rent_a_bike/common/dto"
	handler_pagination "rent_a_bike/common/handler/pagination"
	"rent_a_bike/internal/model/postgres"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *RepositoryRentalStruct) GetRental(where clause.Expr) (data dtoFeature.RentalResponse, err error) {

	var table dtoFeature.RentalResponse
	selectData := []string{"r.id AS rental_id", "u.name AS name", "i.name AS item_name", "r.daily_price", "r.total_price", "(r.end_date::date - r.start_date::date) AS rental_days"}

	dbExec := r.DBUsers.Table("rentals AS r").Select(selectData).Joins("JOIN users AS u ON u.id = r.user_id").Joins("JOIN items AS i ON i.id = r.item_id AND i.deleted_at IS NULL").Where(where).Find(&table)
	if dbExec.Error != nil {
		err = dbExec.Error
		return
	}

	data.RentalId = table.RentalId
	data.Name = table.Name
	data.ItemName = table.ItemName
	data.DailyPrice = table.DailyPrice
	data.RentalDays = table.RentalDays
	data.TotalPrice = table.TotalPrice

	return
}

func (r *RepositoryRentalStruct) AddRental(req postgres.Rentals) (data dtoFeature.RentalResponse, err error) {
	var itemTable postgres.Items

	checkItem := r.DBUsers.Model(itemTable).Select("id").Where("id = ?", req.ItemId).First(&itemTable)

	if checkItem.Error != nil {
		return data, checkItem.Error
	}

	dbExec := r.DBUsers.Create(&req)

	if dbExec.Error != nil {
		err = dbExec.Error
		return
	}

	return r.GetRental(gorm.Expr("r.id = ?", req.Id))
}

func (r *RepositoryRentalStruct) RentalList(datatable dtoCommon.Datatable) (data dtoFeature.RentalPaginatedResponse, err error) {
	var table []dtoFeature.RentalResponse
	var totalData int64

	selectData := []string{"r.id AS rental_id", "u.name AS name", "i.name AS item_name", "r.daily_price", "r.total_price", "(r.end_date::date - r.start_date::date) AS rental_days"}

	dbExec := r.DBUsers.Table("rentals AS r").Select(selectData).Joins("JOIN users AS u ON u.id = r.user_id").Joins("JOIN items AS i ON i.id = r.item_id")

	if datatable.Trash > 0 {
		switch datatable.Trash {
		case 1:
			dbExec = dbExec.Unscoped().Where("deleted_at is not null")
		case 2:
			dbExec = dbExec.Unscoped()
		}
	}

	dbExec = dbExec.Count(&totalData)

	if datatable.Limit > 0 {
		offset := (datatable.Page - 1) * datatable.Limit
		dbExec = dbExec.Limit(int(datatable.Limit)).Offset(int(offset))
	}

	if datatable.Order != "" {
		dbExec = dbExec.Order(fmt.Sprintf(`%v %v`, datatable.Order, datatable.Sort))
	}

	err = dbExec.Find(&table).Error
	if err != nil {
		return
	}

	data.Pagination = handler_pagination.Pagination{}.Exec(int64(datatable.Limit), int64(datatable.Page), totalData)

	for _, ls := range table {
		data.List = append(data.List, dtoFeature.RentalResponse{
			RentalId:   ls.RentalId,
			Name:       ls.Name,
			ItemName:   ls.ItemName,
			DailyPrice: ls.DailyPrice,
			RentalDays: ls.RentalDays,
			TotalPrice: ls.TotalPrice,
		})
	}

	return data, nil
}
