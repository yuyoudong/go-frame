package trace

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.opentelemetry.io/otel/trace"

	log "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/common"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/exporter/ar_trace"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/exporter/public"
)

const (
	HTTP_METHOD    = "http.method"
	HTTP_ROUTE     = "http.route"
	HTTP_CLIENT_IP = "http.client_ip"
	FUNC_PATH      = "func.path"

	// HTTPRequestBodyContentKey is the attribute Key conforming to the
	// "http.request.body.content" semantic conventions. It represents the
	// content of the request payload body.
	HTTPRequestBodyContentKey = attribute.Key("http.request.body.content")

	// HTTPResponseBodyContentKey is the attribute Key conforming to the
	// "http.response.body.content" semantic conventions. It represents the
	// content of the response payload body.
	HTTPResponseBodyContentKey = attribute.Key("http.response.body.content")
)

// HTTPRequestBodyContent returns an attribute KeyValue conforming to the
// "http.request.body.content" semantic conventions. It represents the content
// of the request payload body.
func HTTPRequestBodyContent(val string) attribute.KeyValue {
	return HTTPRequestBodyContentKey.String(val)
}

// HTTPResponseBodyContent returns an attribute KeyValue conforming to the
// "http.response.body.content" semantic conventions. It represents the content
// of the response payload body.
func HTTPResponseBodyContent(val string) attribute.KeyValue {
	return HTTPResponseBodyContentKey.String(val)
}

// StartInternalSpan 内部方法调用
func StartInternalSpan(ctx context.Context) (context.Context, trace.Span) {
	if c, ok := ctx.(*gin.Context); ok {
		ctx = c.Request.Context()
	}
	pc, file, linkNo, ok := runtime.Caller(1)
	if !ok {
		log.Error("start span error")
		newCtx, span := ar_trace.Tracer.Start(ctx, "unknow", trace.WithSpanKind(trace.SpanKindInternal))
		return newCtx, span
	}
	funcPaths := strings.Split(runtime.FuncForPC(pc).Name(), "/")
	spanName := funcPaths[len(funcPaths)-1]
	newCtx, span := ar_trace.Tracer.Start(ctx, spanName, trace.WithSpanKind(trace.SpanKindInternal))
	span.SetAttributes(attribute.String(FUNC_PATH, fmt.Sprintf("%s:%v", file, linkNo)))
	return newCtx, span
}

// StartServerSpan 接口层调用时使用
func StartServerSpan(c *gin.Context) (ctx context.Context, span trace.Span) {
	newCtx := context.Background()
	for key, val := range c.Keys {
		newCtx = context.WithValue(newCtx, key, val)
	}
	ctx = otel.GetTextMapPropagator().Extract(newCtx, propagation.HeaderCarrier(c.Request.Header))
	ctx, span = ar_trace.Tracer.Start(ctx, c.FullPath(), trace.WithSpanKind(trace.SpanKindServer))
	span.SetAttributes(attribute.String(HTTP_METHOD, c.Request.Method))
	span.SetAttributes(attribute.String(HTTP_ROUTE, c.FullPath()))
	span.SetAttributes(attribute.String(HTTP_CLIENT_IP, c.ClientIP()))
	return ctx, span
}

// StartConsumerSpan 消费者消费消息时记录使用
func StartConsumerSpan(ctx context.Context) (context.Context, trace.Span) {
	pc, file, linkNo, ok := runtime.Caller(1)
	if !ok {
		log.Error("start span error")
		newCtx, span := ar_trace.Tracer.Start(ctx, "unknow", trace.WithSpanKind(trace.SpanKindConsumer))
		return newCtx, span
	}

	funcPaths := strings.Split(runtime.FuncForPC(pc).Name(), "/")
	spanName := funcPaths[len(funcPaths)-1]
	newCtx, span := ar_trace.Tracer.Start(ctx, spanName, trace.WithSpanKind(trace.SpanKindConsumer))
	span.SetAttributes(attribute.String(FUNC_PATH, fmt.Sprintf("%s:%v", file, linkNo)))

	return newCtx, span
}

// StartProducerSpan 生产者生产消息时记录使用
func StartProducerSpan(ctx context.Context) (context.Context, trace.Span) {
	pc, file, linkNo, ok := runtime.Caller(1)
	if !ok {
		log.Error("start span error")
		newCtx, span := ar_trace.Tracer.Start(ctx, "unknow", trace.WithSpanKind(trace.SpanKindProducer))
		return newCtx, span
	}

	funcPaths := strings.Split(runtime.FuncForPC(pc).Name(), "/")
	spanName := funcPaths[len(funcPaths)-1]
	newCtx, span := ar_trace.Tracer.Start(ctx, spanName, trace.WithSpanKind(trace.SpanKindProducer))
	span.SetAttributes(attribute.String(FUNC_PATH, fmt.Sprintf("%s:%v", file, linkNo)))

	return newCtx, span
}

// EndSpan 关闭span
func EndSpan(ctx context.Context, err error) {
	span := trace.SpanFromContext(ctx)
	TelemetrySpanEnd(span, err)
}

// TelemetrySpanEnd 关闭span
func TelemetrySpanEnd(span trace.Span, err error) {
	if span == nil {
		return
	}
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	} else {
		span.SetStatus(codes.Ok, "OK")
	}
	span.End()
}

func SetAttributes(ctx context.Context, kv ...attribute.KeyValue) {
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(kv...)
}

func Span(ctx context.Context) trace.Span {
	return trace.SpanFromContext(ctx)
}

func NewOtelHttpClient() *http.Client {
	return &http.Client{
		Transport: otelhttp.NewTransport(
			&http.Transport{
				TLSClientConfig:       &tls.Config{InsecureSkipVerify: true},
				MaxIdleConnsPerHost:   100,
				MaxIdleConns:          100,
				IdleConnTimeout:       90 * time.Second,
				TLSHandshakeTimeout:   10 * time.Second,
				ExpectContinueTimeout: 1 * time.Second,
			},
		),
		Timeout: 10 * time.Second,
	}
}

// InitTracer 初始化trace
func InitTracer(tc *common.TelemetryConf, instance string) *sdktrace.TracerProvider {
	if tc.TraceEnabled {
		public.SetServiceInfo(tc.ServerName, tc.ServerVersion, "")

		traceClient := public.NewHTTPClient(public.WithAnyRobotURL(tc.TraceUrl),
			public.WithCompression(1), public.WithTimeout(1*time.Second),
			public.WithRetry(true, 5*time.Second, 30*time.Second, 1*time.Minute))
		traceExporter := ar_trace.NewExporter(traceClient)
		tracerProvider := sdktrace.NewTracerProvider(sdktrace.WithBatcher(traceExporter,
			sdktrace.WithMaxQueueSize(50000), sdktrace.WithBlocking(),
			sdktrace.WithMaxExportBatchSize(500),
			sdktrace.WithExportTimeout(time.Hour)), sdktrace.WithResource(ar_trace.TraceResource()))
		otel.SetTracerProvider(tracerProvider)
		otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
		return tracerProvider
	} else {
		return nil
	}
}

// MiddlewareTrace 接口层链路追踪，设置span
func MiddlewareTrace() gin.HandlerFunc {

	return func(c *gin.Context) {

		newCtx, span := StartServerSpan(c)
		defer span.End()
		req := c.Request.WithContext(newCtx)
		c.Request = req

		rc, wc := newRecordReadCloser(c.Request.Response.Body), newRecordResponseWriter(c.Writer)
		c.Request.Body, c.Writer = rc, wc

		c.Next()

		status := c.Writer.Status()
		if status/100 >= 4 {
			span.SetStatus(codes.Error, "REQUEST FAILED")
		} else {
			span.SetStatus(codes.Ok, "OK")
		}
		if status > 0 {
			span.SetAttributes(semconv.HTTPStatusCode(status))
		}
		span.SetAttributes(HTTPRequestBodyContent(truncateRecord10Ki(rc.String())))
		span.SetAttributes(HTTPResponseBodyContent(truncateRecord10Ki(wc.String())))
	}
}
