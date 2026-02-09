package pages

import "github.com/labstack/echo/v4"

func Render404(c echo.Context) error {
	return NotFoundPage().Render(c.Request().Context(), c.Response())
}

func Render500(c echo.Context) error {
	return Error500Page().Render(c.Request().Context(), c.Response())
}
