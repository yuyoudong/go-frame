package ginx

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/errorx/agcodes"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/errorx/agerrors"
	"github.com/gin-gonic/gin"
	"net/http"
)

const StatusCode = "StatusCode"

type HttpError struct {
	Code        string      `json:"code"`
	Description string      `json:"description"`
	Solution    string      `json:"solution,omitempty"`
	Cause       string      `json:"cause,omitempty"`
	Detail      interface{} `json:"detail,omitempty"`
	Data        interface{} `json:"data,omitempty"`
}

// success Json Response
func ResOKJson(c *gin.Context, data interface{}) {

	if data == nil {
		data = gin.H{}
	}
	c.JSON(http.StatusOK, data)
}

// list Response
func ResList(c *gin.Context, list interface{}, totalCount int) {

	c.JSON(http.StatusOK, gin.H{
		"entries":     list,
		"total_count": totalCount,
	})

}
func ResBadRequestJson(c *gin.Context, err error) {
	ResErrJsonWithCode(c, err, http.StatusBadRequest)
}
func ResErrJsonWithCode(c *gin.Context, err error, code int) {
	c.Writer.WriteHeader(code)
	ResErrJson(c, err)
}

// failed Json Response
func ResErrJson(c *gin.Context, err error) {
	if value, exists := c.Get(StatusCode); exists {
		if code, ok := value.(int); ok && code >= 100 && code < 600 {
			c.Writer.WriteHeader(code)
		}
	}

	var (
		code = agerrors.Code(err)
	)
	if err != nil {
		if code == agcodes.CodeNil {
			code = agcodes.CodeInternalError
		}
	} else if c.Writer.Status() > 0 && c.Writer.Status() != http.StatusOK {
		switch c.Writer.Status() {
		case http.StatusNotFound:
			code = agcodes.CodeNotFound
		case http.StatusForbidden:
			code = agcodes.CodeNotAuthorized
		default:
			code = agcodes.CodeInternalError
		}
	} else {
		code = agcodes.CodeOK
	}

	c.JSON(c.Writer.Status(), HttpError{
		Code:        code.GetErrorCode(),
		Description: code.GetDescription(),
		Solution:    code.GetSolution(),
		Cause:       code.GetCause(),
		Detail:      code.GetErrorDetails(),
	})
}

func AbortResponseWithCode(c *gin.Context, err error, code int) {
	c.Writer.WriteHeader(code)
	AbortResponse(c, err)
}
func AbortResponse(c *gin.Context, err error) {
	var code = agerrors.Code(err)
	if err == nil {
		code = agcodes.CodeNotAuthorized
	}
	c.AbortWithStatusJSON(c.Writer.Status(), HttpError{
		Code:        code.GetErrorCode(),
		Description: code.GetDescription(),
		Solution:    code.GetSolution(),
		Cause:       code.GetCause(),
		Detail:      code.GetErrorDetails(),
	})
}
