//go:build wireinject

package wiring

import (
	"time"

	"github.com/google/wire"

	"video_upload/internal/configs"
	"video_upload/internal/dataaccess/database"
	"video_upload/internal/handler"
	"video_upload/internal/logic"
)

func InitializeAccountHandler(
	dbConfig configs.Database,
	hashCost int,
	sessionExpiresIn time.Duration,
) (*handler.AccountHandler, func(), error) {
	wire.Build(
		database.WireSet,
		logic.WireSet,
		handler.WireSet,
	)
	return nil, nil, nil
}