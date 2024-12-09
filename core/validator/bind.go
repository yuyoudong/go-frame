package validator

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/validator/service"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	universal_translator "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	"strings"
)

// BindAndValid bind data from form and  validate
func BindAndValid(c *gin.Context, v interface{}) (bool, error) {
	var err error
	b := service.GetCustomBindValidator(c)
	err = b.Bind(c.Request, v)
	if err != nil {
		validatorErrors, ok := err.(validator.ValidationErrors)
		if !ok {
			return false, err
		}

		return false, genStructError(validatorErrors.Translate(getTrans(c)))
	}

	return true, nil
}

// BindFormAndValid parse and validate parameters in form-data
func BindFormAndValid(c *gin.Context, v interface{}) (bool, error) {
	if err := c.ShouldBindWith(v, service.GetFormBinding()); err != nil {
		validatorErrors, ok := err.(validator.ValidationErrors)
		if !ok {
			return false, err
		}
		return false, genStructError(validatorErrors.Translate(getTrans(c)))
	}
	return true, nil
}

// BindQueryAndValid parse and validate parameters in query
func BindQueryAndValid(c *gin.Context, v interface{}) (bool, error) {
	if err := c.ShouldBindWith(v, service.GetQueryBinding()); err != nil {
		validatorErrors, ok := err.(validator.ValidationErrors)
		if !ok {
			return false, err
		}
		return false, genStructError(validatorErrors.Translate(getTrans(c)))
	}
	return true, nil
}

// BindUriAndValid parse and validate parameters in uri
func BindUriAndValid(c *gin.Context, v interface{}) (bool, error) {
	err := c.ShouldBindUri(v)
	if err != nil {
		validatorErrors, ok := err.(validator.ValidationErrors)
		if !ok {
			return false, err
		}
		return false, genStructError(validatorErrors.Translate(getTrans(c)))
	}
	return true, nil
}

func BindJsonAndValid(c *gin.Context, v interface{}) (bool, error) {
	err := c.ShouldBindJSON(v)
	if err != nil {
		if validatorErrors, ok := err.(validator.ValidationErrors); ok {
			return false, genStructError(validatorErrors.Translate(getTrans(c)))
		}
		if isBindError, err1 := service.IsBindError(c, err); isBindError {
			return false, err1
		}
		if jsonUnmarshalTypeError, ok := err.(*json.UnmarshalTypeError); ok {
			var validErrors service.ValidErrors
			validErrors = append(validErrors, &service.ValidError{
				Key:     jsonUnmarshalTypeError.Field,
				Message: "请输入符合要求的数据类型和数据范围",
			})
			return false, validErrors
		}

		if jsonUnsupportedTypeError, ok := err.(*json.UnsupportedTypeError); ok {
			var validErrors service.ValidErrors
			validErrors = append(validErrors, &service.ValidError{
				Key:     jsonUnsupportedTypeError.Type.Name(),
				Message: "不支持的json数据类型",
			})
			return false, validErrors
		}

		if jsonUnsupportedValueError, ok := err.(*json.UnsupportedValueError); ok {
			var validErrors service.ValidErrors
			validErrors = append(validErrors, &service.ValidError{
				Key:     jsonUnsupportedValueError.Str,
				Message: "不支持的json数据值",
			})
			return false, validErrors
		}

		return false, err
	}
	return true, nil
}

func ValidateStruct(v any) (bool, service.ValidErrors) {
	var errs service.ValidErrors
	err := binding.Validator.ValidateStruct(v)
	if err != nil {
		validatorErrors, ok := err.(validator.ValidationErrors)
		if !ok {
			return false, errs
		}
		zhTranslator, _ := service.GetUniTrans().GetTranslator("zh")
		return false, genStructError(validatorErrors.Translate(zhTranslator))
	}
	return true, nil
}

// genStructError remove struct name in validate error, then return ValidErrors
func genStructError(fields map[string]string) service.ValidErrors {
	var errs service.ValidErrors
	// removeTopStruct 去除字段名中的结构体名称标识
	// refer from:https://github.com/go-playground/validator/issues/633#issuecomment-654382345
	for field, err := range fields {
		errs = append(errs, &service.ValidError{
			//Key:     field[strings.LastIndex(field, ".")+1:],
			Key:     field[strings.Index(field, ".")+1:],
			Message: err,
		})
	}
	return errs
}

func getLocale(c *gin.Context) []string {
	acceptLanguage := c.GetHeader("Accept-Language")
	ret := make([]string, 0)
	for _, lang := range strings.Split(acceptLanguage, ",") {
		if len(lang) == 0 {
			continue
		}

		ret = append(ret, strings.SplitN(lang, ";", 2)[0])
	}

	return ret
}

func getTrans(c *gin.Context) universal_translator.Translator {
	locales := getLocale(c)

	trans, _ := service.GetUniTrans().FindTranslator(locales...)
	return trans
}
