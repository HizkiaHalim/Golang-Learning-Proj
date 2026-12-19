package postgres

import (
	"fmt"
	"rent_a_bike/app/features/catalog/utils/dto"
	dtoCommon "rent_a_bike/common/dto"
	handler_pagination "rent_a_bike/common/handler/pagination"
	"rent_a_bike/internal/model/postgres"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *RepositoryItemStruct) FindAllItem(datatable dtoCommon.Datatable) (data dto.ItemPaginatedResponse, err error) {
	var table []postgres.Items
	var totalData int64

	dbExec := r.DBUsers.Model(&table)

	if datatable.Trash > 0 {
		switch datatable.Trash {
		case 1:
			dbExec = dbExec.Unscoped().Where("deleted_at is not null")
		case 2:
			dbExec = dbExec.Unscoped()
		}
	}

	if len(datatable.Search) > 0 {
		src := strings.ToLower(datatable.Search)
		dbExec = dbExec.Where(
			fmt.Sprintf(`LOWER(name) LIKE '%%%s%%'`, src))
	}

	dbExec = dbExec.Count(&totalData)

	if datatable.Limit > 0 {
		offset := (datatable.Page - 1) * datatable.Limit
		dbExec = dbExec.Limit(int(datatable.Limit)).Offset(int(offset))
	}

	if datatable.Order != "" {
		dbExec = dbExec.Order(fmt.Sprintf(`%v %v`, datatable.Order, datatable.Sort))
	}

	err = dbExec.Preload("VehicleDetail").Find(&table).Error
	if err != nil {
		return
	}

	data.Pagination = handler_pagination.Pagination{}.Exec(int64(datatable.Limit), int64(datatable.Page), totalData)

	for _, ls := range table {
		data.List = append(data.List, dto.ItemResponse{
			Id:            ls.Id,
			Name:          ls.Name,
			Price:         ls.Price,
			VehicleNumber: ls.VehicleNumber,
			Description:   ls.Description,
			VehicleDetail: dto.VehicleDetail(ls.VehicleDetail),
		})
	}

	return data, nil
}

func (r *RepositoryItemStruct) FindItem(where clause.Expr) (data dto.ItemResponse, err error) {
	var table postgres.Items
	selectData := []string{"id", "name", "description", "price", "vehicle_number"}

	dbExec := r.DBUsers.Model(table).Select(selectData).Preload("VehicleDetail").Where(where).First(&table)

	if dbExec.Error != nil {
		err = dbExec.Error
		return
	}

	data.Id = table.Id
	data.VehicleNumber = table.VehicleNumber
	data.Price = table.Price
	data.Name = table.Name
	data.Description = table.Description
	data.VehicleDetail = dto.VehicleDetail(table.VehicleDetail)

	return
}

func (r *RepositoryItemStruct) AddItem(reqData dto.AddItem) (data dto.ItemResponse, err error) {
	param := postgres.Items{
		Name:          reqData.Name,
		VehicleNumber: reqData.VehicleNumber,
		Description:   reqData.Description,
		Price:         reqData.Price,
		VehicleDetail: postgres.VehicleDetail{
			BodyNumber:    reqData.VehicleDetail.BodyNumber,
			MachineNumber: reqData.VehicleDetail.MachineNumber,
			Color:         reqData.VehicleDetail.Color,
			CC:            reqData.VehicleDetail.CC,
		},
	}

	dbExec := r.DBUsers.Create(&param)

	if dbExec.Error != nil {
		err = dbExec.Error
		return
	}

	data.Id = param.Id
	data.VehicleNumber = param.VehicleNumber
	data.Price = param.Price
	data.Name = param.Name
	data.Description = param.Description
	data.VehicleDetail = dto.VehicleDetail(param.VehicleDetail)

	return
}

func (r *RepositoryItemStruct) UpdateItem(reqData dto.UpdateItem) (data dto.ItemResponse, err error) {
	err = r.DBUsers.Transaction(func(tx *gorm.DB) error {
		dbExec := tx.Model(&postgres.Items{}).Where("id = ?", reqData.Id).Updates(map[string]any{
			"name":           reqData.Name,
			"vehicle_number": reqData.VehicleNumber,
			"description":    reqData.Description,
			"price":          reqData.Price,
		})
		if dbExec.Error != nil {
			return dbExec.Error
		}
		if dbExec.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		var detail postgres.VehicleDetail
		dbExec = tx.Where(postgres.VehicleDetail{VehicleId: reqData.Id}).Assign(map[string]any{
			"body_number":    reqData.VehicleDetail.BodyNumber,
			"machine_number": reqData.VehicleDetail.MachineNumber,
			"color":          reqData.VehicleDetail.Color,
			"cc":             reqData.VehicleDetail.CC,
		}).FirstOrCreate(&detail)
		if dbExec.Error != nil {
			return dbExec.Error
		}
		data, err = (&RepositoryItemStruct{DBUsers: tx}).FindItem(clause.Expr{SQL: "id = ?", Vars: []any{reqData.Id}})
		return err
	})

	return
}

func (r *RepositoryItemStruct) DeleteItem(ItemId int) (err error) {
	var table postgres.Items

	dbExec := r.DBUsers.Model(&table).Where("id = ?", ItemId).Delete(&table)

	if dbExec.Error != nil {
		err = dbExec.Error
		return
	}

	return
}
