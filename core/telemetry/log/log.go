package log

import (
	"context"
	"fmt"
	"sync"
	"time"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/common"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/exporter/ar_log"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/exporter/public"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/exporter/resource"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/span/encoder"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/span/field"
	spanLog "devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/span/log"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/span/open_standard"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/span/runtime"
)

type logObject struct {
	logger    zapx.Logger
	arOnce    sync.Once
	zapxOnce  sync.Once
	ar_logger spanLog.Logger
}

var logObj *logObject = nil

type log interface {
	Debug(msg string, fields ...zapx.Field)
	Info(msg string, fields ...zapx.Field)
	Warn(msg string, fields ...zapx.Field)
	Error(msg string, fields ...zapx.Field)
	Fatal(msg string, fields ...zapx.Field)
	Trace(msg string, fields ...zapx.Field)

	Debugf(format string, v ...interface{})
	Infof(format string, v ...interface{})
	Warnf(format string, v ...interface{})
	Errorf(format string, v ...interface{})
	Fatalf(format string, v ...interface{})

	Debugw(msg string, keysAndValues ...interface{})
	Infow(msg string, keysAndValues ...interface{})
	Warnw(msg string, keysAndValues ...interface{})
	Errorw(msg string, keysAndValues ...interface{})
	Fatalw(msg string, keysAndValues ...interface{})
	NewZapWriter(name string) *zapx.ZapWriter
}

type spanLogger struct {
	ctx context.Context
}

func WithContext(ctx context.Context) log {
	return &spanLogger{ctx: ctx}
}

// InitLogger
func InitLogger(cs zapx.LogConfigs, tc *common.TelemetryConf) {
	if logObj != nil {
		return
	}
	logObj = new(logObject)
	if logObj.ar_logger == nil {
		logObj.arOnce.Do(func() {
			logObj.ar_logger = initARLog(tc)
		})
	}
	if logObj.logger == nil {
		logObj.zapxOnce.Do(func() {
			zapx.Loads(cs)
			//logObj.logger = zapx.GetLogger(cs.Logs[0].Name)
		})
	}

}

func initARLog(config *common.TelemetryConf) spanLog.Logger {
	// ARLogger 程序日志记录器，使用异步发送模式，无返回值。
	//spanLog.AllLevel
	var ARLogger = spanLog.NewSamplerLogger(spanLog.WithSample(1.0), spanLog.WithLevel(getLogLevel(config.LogLevel)))
	// 初始化ar_log
	public.SetServiceInfo(config.ServerName, config.ServerVersion, "")
	// 1.初始化系统日志器，系统日志在控制台输出，同时上报到AnyRobot。
	//systemLogClient := public.NewFileClient("")
	systemLogClient := public.NewHTTPClient(public.WithAnyRobotURL(config.LogUrl))
	systemLogExporter := ar_log.NewExporter(systemLogClient)
	systemLogWriter := open_standard.OpenTelemetryWriter(
		encoder.NewJsonEncoderWithExporters(systemLogExporter),
		resource.LogResource())
	systemLogRunner := runtime.NewRuntime(systemLogWriter, field.NewSpanFromPool)
	systemLogRunner.SetUploadInternalAndMaxLog(3*time.Second, 10)
	// 运行SystemLogger日志器。
	go systemLogRunner.Run()

	ARLogger.SetLevel(getLogLevel(config.LogLevel))
	ARLogger.SetRuntime(systemLogRunner)
	return ARLogger
}

// getLogLevel Log配置转换为spanlog配置，默认不填的日志级别为error
func getLogLevel(level string) int {
	switch level {
	case common.ALL:
		return spanLog.AllLevel
	case common.TRACE:
		return spanLog.TraceLevel
	case common.DEBUG:
		return spanLog.DebugLevel
	case common.ERROR:
		return spanLog.ErrorLevel
	case common.FATAL:
		return spanLog.FatalLevel
	case common.WARN:
		return spanLog.WarnLevel
	case common.INFO:
		return spanLog.InfoLevel
	case common.OFF:
		return spanLog.OffLevel
	default:
		return spanLog.ErrorLevel
	}
}

func (s *spanLogger) NewZapWriter(name string) *zapx.ZapWriter {
	return zapx.NewZapWriter(name)
}

func (s *spanLogger) Info(msg string, fields ...zapx.Field) {
	if s.ctx != nil {
		logObj.ar_logger.Info(msg, field.WithContext(s.ctx))
	}
	zapx.Info(msg, fields...)

}

func (s *spanLogger) Infof(format string, v ...interface{}) {
	if s.ctx != nil {
		logObj.ar_logger.Info(fmt.Sprintf(format, v...), field.WithContext(s.ctx))
	}
	zapx.Infof(format, v...)
}

func (s *spanLogger) Infow(msg string, keysAndValues ...interface{}) {
	if s.ctx != nil {
		attr := field.NewAttribute("keysAndValues", field.MallocJsonField(keysAndValues))
		logObj.ar_logger.Info(msg, field.WithAttribute(attr), field.WithContext(s.ctx))
	}
	zapx.Infow(msg, keysAndValues...)
}

func (s *spanLogger) Debug(msg string, fields ...zapx.Field) {
	if s.ctx != nil {
		logObj.ar_logger.Debug(msg, field.WithContext(s.ctx))
	}
	zapx.Debug(msg, fields...)
}

func (s *spanLogger) Debugf(format string, v ...interface{}) {
	if s.ctx != nil {
		logObj.ar_logger.Debug(fmt.Sprintf(format, v...), field.WithContext(s.ctx))
	}
	zapx.Debugf(format, v...)
}

func (s *spanLogger) Debugw(msg string, keysAndValues ...interface{}) {
	if s.ctx != nil {
		attr := field.NewAttribute("keysAndValues", field.MallocJsonField(keysAndValues))
		logObj.ar_logger.Debug(msg, field.WithAttribute(attr), field.WithContext(s.ctx))
	}
	zapx.Debugw(msg, keysAndValues)
}
func (s *spanLogger) Warn(msg string, fields ...zapx.Field) {
	if s.ctx != nil {
		logObj.ar_logger.Warn(msg, field.WithContext(s.ctx))
	}
	zapx.Warn(msg, fields...)
}

func (s *spanLogger) Warnf(format string, v ...interface{}) {
	if s.ctx != nil {
		logObj.ar_logger.Warn(fmt.Sprintf(format, v...), field.WithContext(s.ctx))
	}
	zapx.Warnf(format, v...)
}

func (s *spanLogger) Warnw(msg string, keysAndValues ...interface{}) {
	if s.ctx != nil {
		attr := field.NewAttribute("keysAndValues", field.MallocJsonField(keysAndValues))
		logObj.ar_logger.Warn(msg, field.WithAttribute(attr), field.WithContext(s.ctx))
	}
	zapx.Warnw(msg, keysAndValues...)
}

func (s *spanLogger) Error(msg string, fields ...zapx.Field) {
	if s.ctx != nil {
		logObj.ar_logger.Error(msg, field.WithContext(s.ctx))
	}
	zapx.Error(msg, fields...)
}

func (s *spanLogger) Errorf(format string, v ...interface{}) {
	if s.ctx != nil {
		logObj.ar_logger.Error(fmt.Sprintf(format, v...), field.WithContext(s.ctx))
	}
	zapx.Errorf(format, v...)
}

func (s *spanLogger) Errorw(msg string, keysAndValues ...interface{}) {
	if s.ctx != nil {
		attr := field.NewAttribute("keysAndValues", field.MallocJsonField(keysAndValues))
		logObj.ar_logger.Error(msg, field.WithAttribute(attr), field.WithContext(s.ctx))
	}
	zapx.Errorw(msg, keysAndValues...)
}

func (s *spanLogger) Panic(msg string, fields ...zapx.Field) {
	if s.ctx != nil {
		logObj.ar_logger.Error(msg, field.WithContext(s.ctx))
	}
	zapx.Panic(msg, fields...)
}
func (s *spanLogger) Panicf(format string, v ...interface{}) {
	if s.ctx != nil {
		logObj.ar_logger.Error(fmt.Sprintf(format, v...), field.WithContext(s.ctx))
	}
	zapx.Panicf(format, v...)
}
func (s *spanLogger) Panicw(msg string, keysAndValues ...interface{}) {
	if s.ctx != nil {
		attr := field.NewAttribute("keysAndValues", field.MallocJsonField(keysAndValues))
		logObj.ar_logger.Error(msg, field.WithAttribute(attr), field.WithContext(s.ctx))
	}
	zapx.Panicw(msg, keysAndValues...)
}
func (s *spanLogger) Fatal(msg string, fields ...zapx.Field) {
	if s.ctx != nil {
		logObj.ar_logger.Fatal(msg, field.WithContext(s.ctx))
	}
	zapx.Fatal(msg, fields...)
}
func (s *spanLogger) Fatalf(format string, v ...interface{}) {
	if s.ctx != nil {
		logObj.ar_logger.Fatal(fmt.Sprintf(format, v...), field.WithContext(s.ctx))
	}
	zapx.Fatalf(format, v...)
}

func (s *spanLogger) Fatalw(msg string, keysAndValues ...interface{}) {
	if s.ctx != nil {
		attr := field.NewAttribute("keysAndValues", field.MallocJsonField(keysAndValues))
		logObj.ar_logger.Fatal(msg, field.WithAttribute(attr), field.WithContext(s.ctx))
	}
	zapx.Fatalw(msg, keysAndValues...)
}

func (s *spanLogger) Trace(msg string, fields ...zapx.Field) {
	if s.ctx != nil {
		logObj.ar_logger.Trace(msg, field.WithContext(s.ctx))
	}
	zapx.Info(msg, fields...)
}

func (s *spanLogger) Flush() {
	if logObj.ar_logger != nil {
		logObj.ar_logger.Close()
	}
	if logObj.logger != nil {
		logObj.logger.Flush()
	}
}

func Info(msg string, fields ...zapx.Field) {
	logObj.logger.Info(msg, fields...)
}

func Infof(format string, v ...interface{}) {
	logObj.logger.Infof(format, v...)
}

func Infow(msg string, keysAndValues ...interface{}) {
	logObj.logger.Infow(msg, keysAndValues...)
}

func Debug(msg string, fields ...zapx.Field) {
	logObj.logger.Debug(msg, fields...)
}

func Debugf(format string, v ...interface{}) {
	logObj.logger.Debugf(format, v...)
}

func Debugw(msg string, keysAndValues ...interface{}) {
	logObj.logger.Debugw(msg, keysAndValues)
}
func Warn(msg string, fields ...zapx.Field) {
	logObj.logger.Warn(msg, fields...)
}

func Warnf(format string, v ...interface{}) {
	logObj.logger.Warnf(format, v...)
}

func Warnw(msg string, keysAndValues ...interface{}) {
	logObj.logger.Warnw(msg, keysAndValues...)
}

func Error(msg string, fields ...zapx.Field) {
	logObj.logger.Error(msg, fields...)
}

func Errorf(format string, v ...interface{}) {
	logObj.logger.Errorf(format, v...)
}

func Errorw(msg string, keysAndValues ...interface{}) {
	logObj.logger.Errorw(msg, keysAndValues...)
}

func Panic(msg string, fields ...zapx.Field) {
	logObj.logger.Panic(msg, fields...)
}
func Panicf(format string, v ...interface{}) {
	logObj.logger.Panicf(format, v...)
}
func Panicw(msg string, keysAndValues ...interface{}) {
	logObj.logger.Panicw(msg, keysAndValues...)
}
func Fatal(msg string, fields ...zapx.Field) {
	logObj.logger.Fatal(msg, fields...)
}
func Fatalf(format string, v ...interface{}) {
	logObj.logger.Fatalf(format, v...)
}
func Fatalw(msg string, keysAndValues ...interface{}) {
	logObj.logger.Fatalw(msg, keysAndValues...)
}

func Flush() {
	if logObj.logger != nil {
		logObj.logger.Flush()
	}
}
