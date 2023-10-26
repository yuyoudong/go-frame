package common

type TelemetryConf struct {
	LogLevel      string `json:"logLevel"` //日志级别，从0~7，0代表全部输出，7代表关闭输出。all,trace,debug,info,warn,error,fatal,off
	TraceUrl      string `json:"traceUrl"`
	LogUrl        string `json:"logUrl"`
	ServerName    string `json:"serverName"`
	ServerVersion string `json:"serverVersion"`
	TraceEnabled  bool   `json:"traceEnabled,string"`
}

const (
	ALL   = "all"
	TRACE = "trace"
	DEBUG = "debug"
	INFO  = "info"
	WARN  = "warn"
	ERROR = "error"
	FATAL = "fatal"
	OFF   = "off"
)
