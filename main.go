package main

import (
	"gqlgen-clean-architecture/generated"
	"gqlgen-clean-architecture/resolver"

	"github.com/99designs/gqlgen/handler"
	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
	elog "github.com/labstack/gommon/log"
)

func main() {
	e := echo.New()

	e.Use(middleware.Recover())
	e.Use(middleware.Logger())

	e.POST("/graphql", func(c echo.Context) error {
		gqlconfig := generated.Config{}

		resolver := resolver.NewResolver()
		gqlconfig.Resolvers = resolver

		h := handler.GraphQL(generated.NewExecutableSchema(gqlconfig))
		h.ServeHTTP(c.Response(), c.Request())
		return nil
	})

	e.Logger.SetLevel(elog.INFO)
	e.HideBanner = true
	e.Logger.Fatal(e.Start(":3001"))
}
