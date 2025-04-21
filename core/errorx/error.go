package errorx

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/errorx/agcodes"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/errorx/agerrors"
	"fmt"
	"regexp"
)

const (
	publicPreCoder = "Basic.Public."
)

var errorCodeMap = make(map[string]ErrorCodeInfo)

type errorCode map[string]ErrorCodeInfo

type Module struct {
	preCode      string
	errorCodeMap errorCode
}

func New(preCode string) *Module {
	return &Module{preCode: preCode, errorCodeMap: errorCodeMap}
}

// Solution 该方法还必须在Module方法之后
func (m *Module) Solution(code, desc, cause, solution string) *ErrorCodeInfo {
	e := &ErrorCodeInfo{}
	if m.preCode == "" {
		m.preCode = publicPreCoder
		m.errorCodeMap = errorCodeMap
	}
	e.code = m.preCode + code
	e.description = desc
	e.cause = cause
	e.solution = solution
	//append
	if _, ok := m.errorCodeMap[code]; ok {
		panic(fmt.Sprintf("error code is not allowed to repeat, code: %s", e.code))
	}
	m.errorCodeMap[code] = *e
	return e
}

// Cause 该方法还必须在Module方法之后
func (m *Module) Cause(code, desc, cause string) *ErrorCodeInfo {
	return m.Solution(code, desc, cause, "")
}

// Description 该方法还必须在Module方法之后
func (m *Module) Description(code, desc string) *ErrorCodeInfo {
	return m.Solution(code, desc, "", "")
}

type ErrorCodeInfo struct {
	code        string
	description string
	cause       string
	solution    string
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
	desc := e.description
	if len(args) > 0 {
		desc = FormatDescription(desc, args...)
	}
	if err == nil {
		err = struct{}{}
	}

	coder := agcodes.New(errCode, desc, e.cause, e.solution, err, "")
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
