package errorx

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/errorx/agcodes"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/errorx/agerrors"
	"fmt"
	"regexp"
)

var errorCodeMap = make(map[string]ErrorCodeInfo)

type errorCode map[string]ErrorCodeInfo

type ErrorCodeInfo struct {
	code         string
	description  string
	cause        string
	solution     string
	preCode      string
	errorCodeMap errorCode
}

func Module(preCode string) *ErrorCodeInfo {
	return &ErrorCodeInfo{preCode: preCode, errorCodeMap: errorCodeMap}
}

// Solution 该方法还必须在Module方法之后
func (e *ErrorCodeInfo) Solution(code, desc, cause, solution string) *ErrorCodeInfo {
	if e.preCode == "" {
		e.preCode = publicPreCoder
		e.errorCodeMap = errorCodeMap
	}
	e.code = e.preCode + code
	e.description = desc
	e.cause = cause
	e.solution = solution
	//append
	if _, ok := e.errorCodeMap[code]; ok {
		panic(fmt.Sprintf("error code is not allowed to repeat, code: %s", e.code))
	}
	e.errorCodeMap[code] = *e
	return e
}

// Cause 该方法还必须在Module方法之后
func (e *ErrorCodeInfo) Cause(code, desc, cause string) *ErrorCodeInfo {
	return e.Solution(code, desc, cause, "")
}

// Description 该方法还必须在Module方法之后
func (e *ErrorCodeInfo) Description(code, desc string) *ErrorCodeInfo {
	return e.Solution(code, desc, "", "")
}

func (e *ErrorCodeInfo) Error() string {
	return e.Desc().Error()
}

func (e *ErrorCodeInfo) Desc(args ...any) error {
	return e.newCoder(e.code, nil, args...)
}

func (e *ErrorCodeInfo) Detail(err any, args ...any) error {
	return e.newCoder(e.code, err, args...)
}

func (e *ErrorCodeInfo) newCoder(errCode string, err any, args ...any) error {
	errInfo, ok := e.errorCodeMap[errCode]
	if !ok {
		errInfo = e.errorCodeMap[PublicInternalError.code]
		errCode = PublicInternalError.code
	}

	desc := errInfo.description
	if len(args) > 0 {
		desc = FormatDescription(desc, args...)
	}
	if err == nil {
		err = struct{}{}
	}

	coder := agcodes.New(errCode, desc, errInfo.cause, errInfo.solution, err, "")
	return agerrors.NewCode(coder)
}

// FormatDescription replace the placeholder in coder.Description
// Example:
// Description: call service [service_name] api [api_name] error,
// args:  basic-service, create
// =>
// Description: call service [basic-service] api [create] error,
func FormatDescription(s string, args ...interface{}) string {
	if len(args) <= 0 {
		return s
	}
	re, _ := regexp.Compile("\\[\\w+\\]")
	result := re.ReplaceAll([]byte(s), []byte("[%v]"))
	return fmt.Sprintf(string(result), args...)
}

func FormatInvalidParamterDetailDescription(s string, args ...interface{}) string {
	if len(args) <= 0 {
		return s
	}
	re, _ := regexp.Compile("\\[\\w+\\]")
	result := re.ReplaceAll([]byte(s), []byte("%v"))
	return fmt.Sprintf(string(result), args...)
}

func FormatStringDescription(s string, args ...interface{}) string {
	if len(args) <= 0 {
		return s
	}
	re, _ := regexp.Compile("\\[\\w+\\]")
	result := re.ReplaceAll([]byte(s), []byte("%v"))
	return fmt.Sprintf(string(result), args...)
}
