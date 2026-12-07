package web

import (
	"html/template"
	"io/fs"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
)

func RegisterRoutes(app *fiber.App) {
	// Landing page
	tmpl, err := template.ParseFS(TemplateFiles, "templates/landing.html")
	if err != nil {
		panic("failed to parse landing template: " + err.Error())
	}

	app.Get("/", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/html; charset=utf-8")
		return tmpl.Execute(c.Response().BodyWriter(), nil)
	})

	// The stylesheet shared by the two server-rendered pages. It replaced a Tailwind CDN
	// script, which left both pages unstyled on an offline instance and made every visitor's
	// browser request a third party just to view them.
	app.Get("/static/server.css", func(c *fiber.Ctx) error {
		css, err := StaticFiles.ReadFile("static/server.css")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("stylesheet not embedded")
		}
		c.Set("Content-Type", "text/css; charset=utf-8")
		c.Set("Cache-Control", "max-age=86400")
		return c.Send(css)
	})

	// Public setup guide
	setupTmpl, err := template.ParseFS(TemplateFiles, "templates/setup-guide.html")
	if err != nil {
		panic("failed to parse setup-guide template: " + err.Error())
	}

	app.Get("/setup", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/html; charset=utf-8")
		return setupTmpl.Execute(c.Response().BodyWriter(), nil)
	})

	// SPA — serve from embedded filesystem
	spaFS, err := fs.Sub(SPAFiles, "static/spa")
	if err != nil {
		panic("failed to create SPA sub-filesystem: " + err.Error())
	}

	app.Use("/app", filesystem.New(filesystem.Config{
		Root:         http.FS(spaFS),
		Browse:       false,
		NotFoundFile: "index.html",
	}))
}
