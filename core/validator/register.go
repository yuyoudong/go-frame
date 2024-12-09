package validator

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/validator/service"
	"github.com/gin-gonic/gin/binding"
)

var customValidatorObjects []service.CustomValidatorObject

func init() {
	registerCustomValidatorObjects()
}

func SetupValidator() error {
	customV := service.NewCustomValidator().(*service.CustomValidator)
	binding.Validator = customV

	if err := service.InitTrans(customV.Validate, customValidatorObjects); err != nil {
		panic(err.Error())
	}
	return nil
}

func RegisterCustomValidatorObject(objs ...service.CustomValidatorObject) {
	customValidatorObjects = append(customValidatorObjects, objs...)
}

func registerCustomValidatorObjects() {
	customValidatorObjects = []service.CustomValidatorObject{
		{
			Tag:           "verifyEnum",
			ValidatorFunc: VerifyEnum,
			Trans: map[string]string{
				"zh": "{0}的值必须是[{1}]其中之一",
				"en": "{0}的值必须是[{1}]其中之一",
			},
			TranslationFunc: EnumTranslation,
		},
	}
}
