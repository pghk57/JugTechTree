package main

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"log"
	"net/http"
	"os"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type Health struct {
	Res string `json:"res"`
}

func healthHandler(c *echo.Context) error {
	testHealth := Health{"ok"}
	return c.JSON(http.StatusOK, testHealth)
}

type PropData struct {
	Id        int    `json:"id"`
	Prop_name string `json:"prop_name"`
	Code      string `json:"code"`
}

func getPropHandler(db *sql.DB) echo.HandlerFunc {
	return func(c *echo.Context) error {
		rows, err := db.Query("SELECT * FROM props;")
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		defer rows.Close()

		var props []PropData
		for rows.Next() {
			var prop PropData
			err := rows.Scan(&prop.Id, &prop.Prop_name, &prop.Code)
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
			}
			props = append(props, prop)
		}
		if err := rows.Err(); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		return c.JSON(http.StatusOK, props)
	}
}

func insertPropHandler(db *sql.DB) echo.HandlerFunc {
	return func(c *echo.Context) error {
		propData := PropData{}
		if err := c.Bind(&propData); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("%+v", err))
		}

		prop_name, code := propData.Prop_name, propData.Code
		if prop_name == "" || code == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "Neither prop name nor code can be empty; prop_name: "+prop_name+" code: "+code)
		}

		if _, err := db.Exec("INSERT INTO props (prop_name, code) VALUES (?, ?)", prop_name, code); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		return c.NoContent(http.StatusCreated)
	}
}

type TrickData struct {
	Name   string `json:"name"`
	PropId int    `json:"prop_id"`
	Code   string `json:"code"`
}

func registerTrickHandler(db *sql.DB) echo.HandlerFunc {
	return func(c *echo.Context) error {
		var trick TrickData
		if err := c.Bind(&trick); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("%+v", err))
		}

		name, prop_id, code := trick.Name, trick.PropId, trick.Code
		if name == "" || prop_id == 0 || code == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "Every field must be filled")
		}

		if _, err := db.Exec("INSERT INTO tricks (trick_name, prop_id, code) VALUES (?, ?, ?)", name, prop_id, code); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		return c.NoContent(http.StatusCreated)
	}
}

func main() {
	e := echo.New()

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	db_user, db_user_pass := os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD")
	dsn := db_user + ":" + db_user_pass + "@tcp(db:3306)/jtt?parseTime=true&loc=Asia%2FTokyo&charset=utf8mb4"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}

	api := e.Group("/api")
	api.GET("/health", healthHandler)
	api.GET("/prop", getPropHandler(db))
	api.POST("/prop", insertPropHandler(db))
	api.POST("/trick", registerTrickHandler(db))

	if err := e.Start(":8080"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
