package validator

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/enum"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	"fmt"
	"github.com/go-playground/validator/v10"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

func TrimSpace(fl validator.FieldLevel) bool {
	value := fl.Field()
	if value.Kind() == reflect.Ptr {
		if value.IsNil() {
			// is nil, no validate
			return true
		}

		value = value.Elem()
	}

	if value.Kind() != reflect.String {
		log.Warnf("field type not is string, kind: [%v]", value.Kind())
		return true
	}

	if !value.CanSet() {
		log.Warnf("field not can set, struct name: [%v], field name: [%v]", fl.Top().Type().Name(), fl.StructFieldName())
		return false
	}

	value.SetString(strings.TrimSpace(value.String()))

	return true
}

func VerifyEnum(fl validator.FieldLevel) bool {
	params := fl.Param()
	value := fl.Field().String()
	if params == "" {
		panic("empty validator parameter")
	}
	ps := strings.Split(params, " ")
	if len(ps) > 2 {
		panic("invalid validator parameter number")
	}
	//获取是否可以为空参数
	canEmpty := ""
	if len(ps) == 2 {
		canEmpty = ps[1]
	}
	//可以为空，返回正确
	if canEmpty == "noChar" && value == "" {
		return true
	}
	if canEmpty != "noChar" && value == "" {
		return false
	}
	//正式判断是否是正确的枚举
	objectName := ps[0]
	all := enum.Values(objectName)
	if len(all) <= 0 {
		panic(fmt.Sprintf("valid validator enum type:%v", objectName))
	}
	for _, obj := range all {
		if value == obj {
			return true
		}
	}
	return false
}

func verifyModelID(fl validator.FieldLevel) bool {
	value := fl.Field()
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return true
		}

		value = value.Elem()
	}

	if value.Kind() != reflect.String {
		log.Warnf("field type not is string, kind: [%v]", value.Kind())
		return false
	}

	omit := fl.Param() == "omit"

	idStr := strings.TrimSpace(value.String())
	if len(idStr) == 0 {
		if omit {
			return true
		}

		log.Errorf("id string show is empty")
		return false
	}

	ui64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		log.Errorf("id real type is not uint64, err: %v", err)
		return false
	}

	if !omit && ui64 < 1 {
		log.Error("id lt 1")
		return false
	}

	value.SetString(idStr)

	return true
}

func VerifyDateString(fl validator.FieldLevel) bool {
	//日期格式必须符合2021-01-01
	f := fl.Field().String()
	compile := regexp.MustCompile("^\\d{4}-\\d{2}-\\d{2}$")
	return compile.Match([]byte(f))
}

func VerifyTimeString(fl validator.FieldLevel) bool {
	//时间格式必须符合13:12
	f := fl.Field().String()
	compile := regexp.MustCompile("^\\d{2}:\\d{2}$")
	return compile.Match([]byte(f))
}
