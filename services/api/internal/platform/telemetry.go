package platform

import (
	"context"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

var tracer trace.Tracer

// InitTelemetry initializes OpenTelemetry tracing
func InitTelemetry(serviceName, environment string, logger *zap.Logger) (func(context.Context) error, error) {
	// Create stdout exporter for development
	exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		return nil, err
	}

	// Create resource with service information
	res, err := resource.New(
		context.Background(),
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName),
			semconv.ServiceVersionKey.String("0.1.0"),
			semconv.DeploymentEnvironmentKey.String(environment),
		),
	)
	if err != nil {
		return nil, err
	}

	// Create trace provider
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)

	// Register global trace provider
	otel.SetTracerProvider(tp)

	// Get tracer
	tracer = tp.Tracer(serviceName)

	logger.Info("OpenTelemetry initialized",
		zap.String("service", serviceName),
		zap.String("environment", environment),
	)

	// Return shutdown function
	return tp.Shutdown, nil
}

// StartSpan starts a new span and returns context with span
func StartSpan(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	if tracer == nil {
		return ctx, trace.SpanFromContext(ctx)
	}
	return tracer.Start(ctx, name, trace.WithAttributes(attrs...))
}

// AddEvent adds an event to the current span
func AddEvent(ctx context.Context, name string, attrs ...attribute.KeyValue) {
	span := trace.SpanFromContext(ctx)
	if span != nil {
		span.AddEvent(name, trace.WithAttributes(attrs...))
	}
}

// RecordError records an error in the current span
func RecordError(ctx context.Context, err error) {
	span := trace.SpanFromContext(ctx)
	if span != nil {
		span.SetStatus(codes.Error, err.Error())
		span.RecordError(err)
	}
}

// HTTPMiddleware adds tracing to HTTP requests
func (a *App) HTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if tracer == nil {
			next.ServeHTTP(w, r)
			return
		}

		ctx, span := StartSpan(r.Context(), "HTTP "+r.Method+" "+r.URL.Path,
			attribute.String("http.method", r.Method),
			attribute.String("http.url", r.URL.String()),
			attribute.String("http.scheme", r.URL.Scheme),
			attribute.String("http.host", r.Host),
			attribute.String("http.target", r.URL.RequestURI()),
			attribute.String("http.user_agent", r.UserAgent()),
			attribute.String("net.host.name", r.Host),
		)
		defer span.End()

		// Wrap response writer to capture status code
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		// Call next handler
		next.ServeHTTP(recorder, r.WithContext(ctx))

		// Add response attributes
		span.SetAttributes(
			attribute.Int("http.status_code", recorder.status),
			attribute.Bool("http.error", recorder.status >= 400),
		)

		// Set span status based on HTTP status code
		if recorder.status >= 400 {
			span.SetStatus(codes.Error, http.StatusText(recorder.status))
		} else {
			span.SetStatus(codes.Ok, "")
		}
	})
}

// DBMiddleware adds tracing to database operations
func (a *App) DBMiddleware(ctx context.Context, query string, args ...any) context.Context {
	if tracer == nil {
		return ctx
	}

	ctx, span := StartSpan(ctx, "db.query",
		attribute.String("db.system", "postgresql"),
		attribute.String("db.name", "nexusgrc"),
		attribute.String("db.statement", query),
		attribute.Int("db.args_count", len(args)),
	)
	// We'll end the span in the caller
	go func() {
		<-ctx.Done()
		span.End()
	}()

	return ctx
}

// TraceOperation wraps a function with tracing
func TraceOperation(ctx context.Context, name string, fn func(context.Context) error) error {
	ctx, span := StartSpan(ctx, name)
	defer span.End()

	err := fn(ctx)
	if err != nil {
		RecordError(ctx, err)
	}

	return err
}

// TimedOperation traces and measures the duration of an operation
func TimedOperation(ctx context.Context, name string, fn func(context.Context) error) error {
	start := time.Now()
	ctx, span := StartSpan(ctx, name)
	defer span.End()

	err := fn(ctx)
	duration := time.Since(start)

	span.SetAttributes(
		attribute.Int("duration_ms", int(duration.Milliseconds())),
	)

	if err != nil {
		RecordError(ctx, err)
	}

	return err
}