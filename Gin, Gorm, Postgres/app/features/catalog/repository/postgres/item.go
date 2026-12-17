package postgres

import (
	"fmt"
	"learn_gin_n_gorm/app/features/catalog/utils/dto"
	dtoCommon "learn_gin_n_gorm/common/dto"
	handler_pagination "learn_gin_n_gorm/common/handler/pagination"
	"learn_gin_n_gorm/internal/model/postgres"
	"strings"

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

	err = dbExec.Find(&table).Error

	pagination := dtoCommon.Pagination{}
	if err == nil {
		pagination = handler_pagination.Pagination{}.Exec(int64(datatable.Limit), int64(datatable.Page), totalData)
	}

	data.Pagination = pagination

	for _, ls := range table {
		data.List = append(data.List, dto.ItemResponse{
			Id:          ls.Id,
			Name:        ls.Name,
			Price:       ls.Price,
			Sku:         ls.Sku,
			Description: ls.Description,
			Category:    ls.Category,
		})
	}

	return data, nil
}

func (r *RepositoryItemStruct) FindItem(where clause.Expr) (data dto.ItemResponse, err error) {
	var table postgres.Items
	selectData := []string{"id", "name", "description", "category", "price", "sku"}

	dbExec := r.DBUsers.Model(table).Select(selectData).Where(where).First(&table)

	if dbExec.Error != nil {
		err = dbExec.Error
		return
	}

	data.Id = table.Id
	data.Sku = table.Sku
	data.Price = table.Price
	data.Name = table.Name
	data.Description = table.Description
	data.Category = table.Category

	return
}

func (r *RepositoryItemStruct) AddItem(reqData dto.AddItem) (data dto.ItemResponse, err error) {
	param := postgres.Items{
		Name:        reqData.Name,
		Sku:         reqData.Sku,
		Description: reqData.Description,
		Price:       reqData.Price,
		Category:    reqData.Category,
	}

	dbExec := r.DBUsers.Create(&param)

	if dbExec.Error != nil {
		err = dbExec.Error
		return
	}

	data.Id = param.Id
	data.Sku = param.Sku
	data.Price = param.Price
	data.Name = param.Name
	data.Description = param.Description
	data.Category = param.Category

	return
}

func (r *RepositoryItemStruct) UpdateItem(reqData dto.UpdateItem) (data dto.ItemResponse, err error) {
	var table postgres.Items

	dbExec := r.DBUsers.Model(&table).Where("id = ?", reqData.Id).Updates(
		map[string]any{
			"name":        reqData.Name,
			"sku":         reqData.Sku,
			"description": reqData.Description,
			"price":       reqData.Price,
			"category":    reqData.Category,
		})

	if dbExec.Error != nil {
		err = dbExec.Error
		return
	}

	data.Id = reqData.Id
	data.Sku = reqData.Sku
	data.Price = reqData.Price
	data.Name = reqData.Name
	data.Description = reqData.Description
	data.Category = reqData.Category

	return
}

func (r *RepositoryItemStruct) DeleteItem(ItemId int) (err error) {
	var table postgres.Items

	dbExec := r.DBUsers.Model(&table).Where("id = ?", ItemId).Delete(&ItemId)

	if dbExec.Error != nil {
		err = dbExec.Error
		return
	}

	return
}
