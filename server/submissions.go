package main

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"

	"github.com/webdavao/site/server/internal/newsletter"
)

func registerSubmissions(app core.App, svc *newsletter.Service) {
	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		e.Router.POST("/api/submit", func(re *core.RequestEvent) error {
			var body newsletter.SubmitRequest
			if err := re.BindBody(&body); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{
					"error": "Invalid request body.",
				})
			}

			res, err := svc.Submit(re.Request.Context(), re.App, re.RealIP(), body)
			if err != nil {
				return writeNewsletterError(re, err)
			}
			return re.JSON(http.StatusCreated, res)
		})

		return e.Next()
	})
}
