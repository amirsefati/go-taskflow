package logger

import (
    "log/slog"
    "os"
)

func Init(environment string) *slog.Logger {
    options := &slog.HandlerOptions{
        Level: slog.LevelInfo,
    }

    var handler slog.Handler

    if environment == "development" {
        options.Level = slog.LevelDebug

        handler = slog.NewTextHandler(
            os.Stdout,
            options,
        )
    } else {
        handler = slog.NewJSONHandler(
            os.Stdout,
            options,
        )
    }

    logger := slog.New(handler).With(
        "service", "taskflow-api",
        "environment", environment,
    )

    slog.SetDefault(logger)

    return logger
}