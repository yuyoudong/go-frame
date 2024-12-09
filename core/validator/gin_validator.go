package validator

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/errorx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/validator/service"
	"errors"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"reflect"
	"strings"

	log "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport/rest/ginx"
	"github.com/gin-gonic/gin"
)

const (
	ParamTypeStructTag = "param_type"

	ParamTypeUri   = "path"
	ParamTypeQuery = "query"
	ParamTypeBody  = "body"

	ParamTypeBodyContentTypeJson = "json"
	ParamTypeBodyContentTypeForm = "form"
)

func Valid[T any](c *gin.Context) *T {
	t := new(T)
	value := reflect.ValueOf(t)

	for value.Kind() == reflect.Pointer {
		if value.IsNil() {
			value = reflect.New(value.Elem().Type())
		}
		value = value.Elem()
	}

	if value.Kind() != reflect.Struct {
		panic("req param T must struct")
	}

	typ := value.Type()
	for i := 0; i < typ.NumField(); i++ {
		fieldType := typ.Field(i)
		fieldValue := value.Field(i)

		if !fieldType.Anonymous {
			continue
		}

		if fieldValue.Kind() != reflect.Struct {
			panic("struct field must struct")
		}

		paramType := fieldType.Tag.Get(ParamTypeStructTag)
		if len(paramType) < 1 {
			continue
		}

		idx := strings.Index(paramType, "=")
		var p string
		if idx > 0 {
			p = paramType[idx+1:]
			paramType = paramType[:idx]
		}

		var validatorFunc func(c *gin.Context, v interface{}) (bool, error)
		switch paramType {
		case ParamTypeUri:
			validatorFunc = service.BindUriAndValid

		case ParamTypeQuery:
			validatorFunc = service.BindQueryAndValid

		case ParamTypeBody:
			if len(p) < 1 {
				p = ParamTypeBodyContentTypeJson
			}
			switch p {
			case ParamTypeBodyContentTypeJson:
				validatorFunc = service.BindJsonAndValidV2

			case ParamTypeBodyContentTypeForm:
				validatorFunc = service.BindFormAndValid

			default:
				panic("not support param type")
			}
		default:
			panic("not support param type")
		}

		if _, err := validatorFunc(c, fieldValue.Addr().Interface()); err != nil {
			log.Errorf("failed to binding req param, err: %v", err)
			if errors.As(err, &service.ValidErrors{}) {
				ginx.ResBadRequestJson(c, errorx.PublicInvalidParameter.Detail(err))
				return nil
			}
			ginx.ResBadRequestJson(c, errorx.PublicInvalidParameterJson.Detail(err))
			return nil
		}
	}
	return value.Addr().Interface().(*T)
}

// BindStructAndValid parse and validate parameters in uri
func BindStructAndValid(v interface{}) (bool, error) {
	err := binding.Validator.ValidateStruct(v)
	if err != nil {
		validatorErrors, ok := err.(validator.ValidationErrors)
		if !ok {
			return false, err
		}
		trans, _ := uniTrans.FindTranslator("zh")
		return false, genStructError(validatorErrors.Translate(trans))
	}

	return true, nil
}
