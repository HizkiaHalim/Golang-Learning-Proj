package controller

import (
	"encoding/json"
	"net/http"
	"simple-crud/dto"
	"strconv"
)

var product = []dto.Product{
	{1, "Tas Sekolah", 300000},
	{2, "Kotak Pensil", 50000},
	{3, "Buku Catatan", 20000},
}

func GetProduct(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Content-Type", "application/json")

	page := r.URL.Query().Get("page")
	limit := r.URL.Query().Get("limit")

	if page != "" && limit != "" {
		dataResp := []dto.Product{}

		page, err := strconv.Atoi(page)
		if err != nil || page == 0 {
			w.WriteHeader(http.StatusBadRequest)

			res := dto.ResponseClient{
				Meta: dto.Meta{
					Message: "Invalid page",
					Error:   err,
				},
				Data: nil,
			}

			return json.NewEncoder(w).Encode(res)
		}

		limit, err := strconv.Atoi(limit)
		if err != nil || limit == 0 {
			w.WriteHeader(http.StatusBadRequest)

			res := dto.ResponseClient{
				Meta: dto.Meta{
					Message: "Invalid limit",
					Error:   err,
				},
				Data: nil,
			}

			return json.NewEncoder(w).Encode(res)
		}

		var startingPoint = (page - 1) * limit

		for idx, val := range product {
			if idx >= startingPoint && len(dataResp) < limit {
				dataResp = append(dataResp, val)
			}
		}

		if len(dataResp) > 0 {
			w.WriteHeader(http.StatusOK)

			res := dto.ResponseClient{
				Meta: dto.Meta{
					Message: "success",
					Error:   nil,
				},
				Data: dataResp,
			}

			return json.NewEncoder(w).Encode(res)
		} else {
			w.WriteHeader(http.StatusOK)

			res := dto.ResponseClient{
				Meta: dto.Meta{
					Message: "success",
					Error:   nil,
				},
				Data: "No data on this page",
			}

			return json.NewEncoder(w).Encode(res)

		}

	}

	w.WriteHeader(http.StatusOK)

	res := dto.ResponseClient{
		Meta: dto.Meta{
			Message: "success",
			Error:   nil,
		},
		Data: product,
	}

	return json.NewEncoder(w).Encode(res)
}

func AddProduct(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Content-Type", "application/json")

	var requestData dto.Product

	err := json.NewDecoder(r.Body).Decode(&requestData)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		res := dto.ResponseClient{
			Meta: dto.Meta{
				Message: "Invalid body request",
				Error:   err,
			},
			Data: nil,
		}

		return json.NewEncoder(w).Encode(res)
	} else {
		if requestData.Name == "" {
			res := dto.ResponseClient{
				Meta: dto.Meta{
					Message: "Invalid body request! Field 'name' harus diisi!",
					Error:   err,
				},
				Data: nil,
			}
			return json.NewEncoder(w).Encode(res)
		}

		if requestData.Price == 0 {
			res := dto.ResponseClient{
				Meta: dto.Meta{
					Message: "Invalid body request! Field 'price' harus diisi dan tidak boleh 0!",
					Error:   err,
				},
				Data: nil,
			}
			return json.NewEncoder(w).Encode(res)
		}
	}

	requestData.ID = product[len(product)-1].ID + 1

	product = append(product, requestData)

	res := dto.ResponseClient{
		Meta: dto.Meta{
			Message: "Data added",
			Error:   err,
		},
		Data: product,
	}
	return json.NewEncoder(w).Encode(res)
}

func GetProductWithId(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Content-Type", "application/json")

	id := r.PathValue("idProduct")

	productId, err := strconv.Atoi(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		res := dto.ResponseClient{
			Meta: dto.Meta{
				Message: "Invalid product Id",
				Error:   err,
			},
			Data: nil,
		}

		return json.NewEncoder(w).Encode(res)

	}

	var dataResp = []dto.Product{}

	for _, val := range product {
		if val.ID == productId {
			dataResp = append(dataResp, val)
		}
	}

	w.WriteHeader(http.StatusOK)

	if len(dataResp) < 1 {
		res := dto.ResponseClient{
			Meta: dto.Meta{
				Message: "success",
				Error:   nil,
			},
			Data: "No data found",
		}
		return json.NewEncoder(w).Encode(res)

	} else {

		res := dto.ResponseClient{
			Meta: dto.Meta{
				Message: "success",
				Error:   nil,
			},
			Data: dataResp,
		}
		return json.NewEncoder(w).Encode(res)
	}

}

func PutProduct(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Content-Type", "application/json")

	id := r.PathValue("idProduct")

	productId, err := strconv.Atoi(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		res := dto.ResponseClient{
			Meta: dto.Meta{
				Message: "Invalid product Id",
				Error:   err,
			},
			Data: nil,
		}

		return json.NewEncoder(w).Encode(res)

	}

	var requestData dto.Product

	err = json.NewDecoder(r.Body).Decode(&requestData)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		res := dto.ResponseClient{
			Meta: dto.Meta{
				Message: "Invalid body request",
				Error:   err,
			},
			Data: nil,
		}

		return json.NewEncoder(w).Encode(res)
	} else {
		if requestData.Name == "" {
			res := dto.ResponseClient{
				Meta: dto.Meta{
					Message: "Invalid body request! Field 'name' harus diisi!",
					Error:   err,
				},
				Data: nil,
			}
			return json.NewEncoder(w).Encode(res)
		}

		if requestData.Price == 0 {
			res := dto.ResponseClient{
				Meta: dto.Meta{
					Message: "Invalid body request! Field 'price' harus diisi dan tidak boleh 0!",
					Error:   err,
				},
				Data: nil,
			}
			return json.NewEncoder(w).Encode(res)
		}
	}

	for i := range product {
		if product[i].ID == productId {
			product[i].Name = requestData.Name
			product[i].Price = requestData.Price

			res := dto.ResponseClient{
				Meta: dto.Meta{
					Message: "Data edited sucessfully",
					Error:   err,
				},
				Data: product[i],
			}
			return json.NewEncoder(w).Encode(res)

		}
	}

	res := dto.ResponseClient{
		Meta: dto.Meta{
			Message: "No data can be edited",
			Error:   err,
		},
		Data: nil,
	}
	return json.NewEncoder(w).Encode(res)

}

func DeleteProduct(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Content-Type", "application/json")

	id := r.PathValue("idProduct")

	productId, err := strconv.Atoi(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		res := dto.ResponseClient{
			Meta: dto.Meta{
				Message: "Invalid product Id",
				Error:   err,
			},
			Data: nil,
		}

		return json.NewEncoder(w).Encode(res)

	}

	for idx, val := range product {
		if val.ID == productId {
			product = append(product[:idx], product[idx+1:]...)

			res := dto.ResponseClient{
				Meta: dto.Meta{
					Message: "Data deleted sucessfully",
					Error:   err,
				},
				Data: product,
			}
			return json.NewEncoder(w).Encode(res)
		}
	}

	res := dto.ResponseClient{
		Meta: dto.Meta{
			Message: "No data can be deleted",
			Error:   err,
		},
		Data: nil,
	}
	return json.NewEncoder(w).Encode(res)

}
