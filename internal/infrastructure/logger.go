// internal/infrastructure/logger.go
package infrastructure

import "go.uber.org/zap"

var Log, _ = zap.NewProduction()