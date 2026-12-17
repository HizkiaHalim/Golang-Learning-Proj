package handler_pagination

import "learn_gin_n_gorm/common/dto"

type Pagination struct{}

func (app Pagination) Exec(limit, page int64, totalData int64) dto.Pagination {
	if limit > 0 {
		totalPages := int(totalData) / int(limit)
		if int(totalData)%int(limit) != 0 {
			totalPages++
		}

		return dto.Pagination{
			TotalData:   totalData,
			Limit:       limit,
			TotalPage:   float64(totalPages),
			CurrentPage: page,
		}
	}

	if totalData == 0 {
		return dto.Pagination{}
	}

	return dto.Pagination{
		TotalData:   totalData,
		Limit:       1,
		TotalPage:   1,
		CurrentPage: 1,
	}
}
