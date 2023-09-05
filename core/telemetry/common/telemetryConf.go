package common

type TelemetryConf struct {
	LogLevel      int    `json:"logLevel"`
	TraceUrl      string `json:"traceUrl"`
	LogUrl        string `json:"logUrl"`
	ServerName    string `json:"serverName"`
	ServerVersion string `json:"serverVersion"`
}
