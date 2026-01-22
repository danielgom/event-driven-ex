package orders

import (
	"os"
	"remove_sagas/common"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

func Initialize(e *echo.Echo) {
	db, err := sqlx.Open("postgres", os.Getenv("POSTGRES_URL"))
	if err != nil {
		panic(err)
	}

	common.InitializeDatabaseSchema(db)

	mountHttpHandlers(e, db)
}
