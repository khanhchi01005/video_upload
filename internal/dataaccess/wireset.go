package dataaccess

import(
	"github.com/google/wire"
	"video_upload/internal/dataaccess/database"
)

var WireSet = wire.NewSet(
	database.WireSet,
)