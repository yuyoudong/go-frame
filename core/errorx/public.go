package errorx

const (
	publicPreCoder = "Basic.Public."
)

var (
	PublicInternalError = Module(publicPreCoder).Description("InternalError", "内部错误")
)
