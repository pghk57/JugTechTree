package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"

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

type Prop struct {
	Id       int    `json:"id"`
	PropName string `json:"prop_name"`
	Code     string `json:"code"`
}

func getPropsHandler(db *sql.DB) echo.HandlerFunc {
	return func(c *echo.Context) error {
		rows, err := db.Query("SELECT * FROM props;")
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		defer rows.Close()

		props := []Prop{}
		for rows.Next() {
			var prop Prop
			err := rows.Scan(&prop.Id, &prop.PropName, &prop.Code)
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
		propData := Prop{}
		if err := c.Bind(&propData); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("%+v", err))
		}

		prop_name, code := propData.PropName, propData.Code
		if prop_name == "" || code == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "Neither prop name nor code can be empty; prop_name: "+prop_name+" code: "+code)
		}

		if _, err := db.Exec("INSERT INTO props (prop_name, code) VALUES (?, ?)", prop_name, code); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		return c.NoContent(http.StatusCreated)
	}
}

type Trick struct {
	Id        int       `json:"id"`
	Name      string    `json:"name"`
	PropId    int       `json:"prop_id"`
	Code      string    `json:"code"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func getTricksHandler(db *sql.DB) echo.HandlerFunc {
	return func(c *echo.Context) error {
		propId, err := strconv.Atoi(c.QueryParam("prop_id"))
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("%+v", err))
		}

		rows, err := db.Query("SELECT * FROM tricks WHERE prop_id = ?;", propId)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		defer rows.Close()

		tricks := []Trick{}
		for rows.Next() {
			var trick Trick
			err := rows.Scan(&trick.Id, &trick.Code, &trick.PropId, &trick.Name, &trick.CreatedAt, &trick.UpdatedAt)
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
			}
			tricks = append(tricks, trick)
		}
		return c.JSON(http.StatusOK, tricks)
	}

}

func registerTrickHandler(db *sql.DB) echo.HandlerFunc {
	return func(c *echo.Context) error {
		var trick Trick
		if err := c.Bind(&trick); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("%+v", err))
		}

		name, propId, code := trick.Name, trick.PropId, trick.Code
		if name == "" || propId == 0 || code == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "Every field must be filled")
		}

		if _, err := db.Exec("INSERT INTO tricks (trick_name, prop_id, code) VALUES (?, ?, ?)", name, propId, code); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		return c.NoContent(http.StatusCreated)
	}
}

type RequiredRoute struct {
	Id          int `json:"id"`
	GoalTrickId int `json:"goal_trick_id"`
}

func getRequiredRoutesHandler(db *sql.DB) echo.HandlerFunc {
	return func(c *echo.Context) error {
		rows, err := db.Query("SELECT * FROM required_routes;")
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		defer rows.Close()

		requiredRoutes := []RequiredRoute{}
		for rows.Next() {
			var requiredRoute RequiredRoute
			err := rows.Scan(&requiredRoute.Id, &requiredRoute.GoalTrickId)
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
			}
			requiredRoutes = append(requiredRoutes, requiredRoute)
		}
		return c.JSON(http.StatusOK, requiredRoutes)
	}
}

func registerRequiredRouteHandler(db *sql.DB) echo.HandlerFunc {
	return func(c *echo.Context) error {
		var requiredRoute RequiredRoute
		if err := c.Bind(&requiredRoute); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("%+v", err))
		}

		if requiredRoute.GoalTrickId == 0 {
			return echo.NewHTTPError(http.StatusBadRequest, "trick id must be specified")
		}
		res, err := db.Exec("INSERT INTO required_routes (trick_id) VALUES (?)", requiredRoute.GoalTrickId)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		id, err := res.LastInsertId()
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		return c.JSON(http.StatusCreated, id)
	}
}

type RequiredRouteMember struct {
	RouteId         int `json:"route_id"`
	RequiredTrickId int `json:"required_trick_id"`
}

func getRequiredRouteMembersHandler(db *sql.DB) echo.HandlerFunc {
	return func(c *echo.Context) error {
		rows, err := db.Query("SELECT * FROM required_route_members;")
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		defer rows.Close()

		requiredRouteMembers := []RequiredRouteMember{}
		for rows.Next() {
			var requiredRouteMember RequiredRouteMember
			err := rows.Scan(&requiredRouteMember.RouteId, &requiredRouteMember.RequiredTrickId)
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
			}
			requiredRouteMembers = append(requiredRouteMembers, requiredRouteMember)
		}
		return c.JSON(http.StatusOK, requiredRouteMembers)
	}
}

func registerRequiredRouteMemberHandler(db *sql.DB) echo.HandlerFunc {
	return func(c *echo.Context) error {
		var requiredRouteMember RequiredRouteMember
		if err := c.Bind(&requiredRouteMember); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("%+v", err))
		}

		if requiredRouteMember.RequiredTrickId == 0 || requiredRouteMember.RouteId == 0 {
			return echo.NewHTTPError(http.StatusBadRequest, "Every field must be filled")
		}
		if _, err := db.Exec("INSERT INTO required_route_members (route_id, required_trick_id) VALUES (?, ?)", requiredRouteMember.RouteId, requiredRouteMember.RequiredTrickId); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		return c.NoContent(http.StatusCreated)
	}
}

type RecommendedEdge struct {
	Id            int `json:"id"`
	SourceTrickId int `json:"source_trick_id"`
	TargetTrickId int `json:"target_trick_id"`
}

func getRecommendedEdgesHandler(db *sql.DB) echo.HandlerFunc {
	return func(c *echo.Context) error {
		rows, err := db.Query("SELECT * FROM recommended_edges;")
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		defer rows.Close()

		recommendedEdges := []RecommendedEdge{}
		for rows.Next() {
			var recommendedEdge RecommendedEdge
			err := rows.Scan(&recommendedEdge.Id, &recommendedEdge.SourceTrickId, &recommendedEdge.TargetTrickId)
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
			}

			recommendedEdges = append(recommendedEdges, recommendedEdge)
		}
		return c.JSON(http.StatusOK, recommendedEdges)
	}
}

func registerRecommendedEdgeHandler(db *sql.DB) echo.HandlerFunc {
	return func(c *echo.Context) error {
		var recommendedEdge RecommendedEdge
		if err := c.Bind(&recommendedEdge); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("%+v", err))
		}
		sourceTrickId, targetTrickId := recommendedEdge.SourceTrickId, recommendedEdge.TargetTrickId
		if sourceTrickId == 0 || targetTrickId == 0 {
			return echo.NewHTTPError(http.StatusBadRequest, "Every field must be filled")
		}

		if _, err := db.Exec("INSERT INTO recommended_edges (source_trick_id, target_trick_id) VALUES (?, ?)", sourceTrickId, targetTrickId); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("%+v", err))
		}
		return c.NoContent(http.StatusCreated)
	}
}

func main() {
	e := echo.New()

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	dbUser, dbUserPass := os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD")
	dsn := dbUser + ":" + dbUserPass + "@tcp(db:3306)/jtt?parseTime=true&loc=UTC&charset=utf8mb4"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}

	api := e.Group("/api")
	api.GET("/health", healthHandler)
	api.GET("/props", getPropsHandler(db))
	api.GET("/tricks", getTricksHandler(db))
	api.GET("/required-routes", getRequiredRoutesHandler(db))
	api.GET("/required-route-members", getRequiredRouteMembersHandler(db))
	api.GET("/recommended-edges", getRecommendedEdgesHandler(db))

	api.POST("/prop", insertPropHandler(db))
	api.POST("/trick", registerTrickHandler(db))
	api.POST("/required-route", registerRequiredRouteHandler(db))
	api.POST("/required-route-member", registerRequiredRouteMemberHandler(db))
	api.POST("/recommended-edge", registerRecommendedEdgeHandler(db))

	if err := e.Start(":8080"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
