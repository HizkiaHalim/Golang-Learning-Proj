package handler_validator

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"

	"learn_gin_n_gorm/common/dto"

	"github.com/go-playground/validator/v10"
)

func ResponseValidation(req validator.ValidationErrors, request any) []*dto.IError {
	var errors []*dto.IError
	for _, err := range req {
		var el dto.IError
		fieldName := err.Field()
		field, _ := reflect.TypeOf(request).Elem().FieldByName(fieldName)
		fieldJSONName, _ := field.Tag.Lookup("json")
		el.Field = strings.ToLower((strings.Split(fieldJSONName, ","))[0])
		el.Tag = err.Tag()
		el.Value = err.Param()
		errors = append(errors, &el)
	}

	return errors
}

func CekValidation(request any) error {
	validate := validator.New()
	err := validate.Struct(request)

	if err != nil {
		errValidator := ResponseValidation(err.(validator.ValidationErrors), request)

		b, _ := json.Marshal(errValidator)
		return errors.New(string(b))
	}

	return nil
}
