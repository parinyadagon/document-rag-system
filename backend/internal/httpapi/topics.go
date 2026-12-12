package httpapi

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v5"
)

type Topic struct {
	ID        string    `db:"id" json:"id"`
	Name      string    `db:"name" json:"name"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

func RegisterTopicRoutes(app *echo.Echo, db *sqlx.DB) {
	app.GET("/api/topics", func(c *echo.Context) error {
		topics := []Topic{}
		err := db.SelectContext(c.Request().Context(), &topics, `
			SELECT id::text AS id, name, created_at
			FROM topics
			ORDER BY created_at DESC, id DESC
		`)
		if err != nil {
			return fmt.Errorf("list topics: %w", err)
		}

		return c.JSON(http.StatusOK, topics)
	})

	app.POST("/api/topics", func(c *echo.Context) error {
		var input struct {
			Name string `json:"name"`
		}
		if err := c.Bind(&input); err != nil {
			return err
		}

		name := strings.TrimSpace(input.Name)
		if name == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "name is required")
		}

		var topic Topic
		err := db.GetContext(c.Request().Context(), &topic, `
			INSERT INTO topics (name)
			VALUES ($1)
			RETURNING id::text AS id, name, created_at
		`, name)
		if err != nil {
			return fmt.Errorf("create topic: %w", err)
		}

		return c.JSON(http.StatusCreated, topic)
	})
}
