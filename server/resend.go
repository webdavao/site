package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/spf13/cobra"

	"github.com/webdavao/site/server/internal/newsletter"
)

func writeNewsletterError(re *core.RequestEvent, err error) error {
	var pfErr *newsletter.PreflightError
	if errors.As(err, &pfErr) {
		return re.JSON(http.StatusUnprocessableEntity, map[string]any{
			"error":     pfErr.Message,
			"preflight": pfErr.Report,
		})
	}
	var nlErr *newsletter.Error
	if errors.As(err, &nlErr) {
		return re.JSON(nlErr.Status, map[string]string{"error": nlErr.Message})
	}
	return err
}

func registerNewsletterEmail(app core.App, svc *newsletter.Service) {
	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		e.Router.POST("/api/subscribe", func(re *core.RequestEvent) error {
			var body newsletter.SubscribeRequest
			if err := re.BindBody(&body); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{
					"error": "Invalid request body.",
				})
			}

			res, err := svc.RequestSubscription(re.Request.Context(), re.App, re.RealIP(), body)
			if err != nil {
				return writeNewsletterError(re, err)
			}
			return re.JSON(http.StatusOK, res)
		})

		e.Router.POST("/api/subscribe/confirm", func(re *core.RequestEvent) error {
			var body newsletter.ConfirmRequest
			if err := re.BindBody(&body); err != nil {
				return re.JSON(http.StatusBadRequest, map[string]string{
					"error": "Invalid request body.",
				})
			}

			res, err := svc.ConfirmSubscription(re.Request.Context(), re.App, re.RealIP(), body.Token)
			if err != nil {
				return writeNewsletterError(re, err)
			}
			return re.JSON(http.StatusOK, res)
		})

		// Legacy /api/admin/newsletter/{slug}/... routes are registered in admin_newsletter.go
		// alongside /issues/{id} and /subscribers/... to avoid Go ServeMux wildcard conflicts.
		return e.Next()
	})
}

func registerSendIssueCommand(app *pocketbase.PocketBase, svc *newsletter.Service) {
	var testEmail string
	var dryRun bool
	sendCmd := &cobra.Command{
		Use:   "send-issue <slug>",
		Short: "Preview, test-send, or broadcast a newsletter issue via Resend",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.Bootstrap(); err != nil {
				return err
			}
			if svc == nil || svc.Renderer() == nil {
				return errors.New("email renderer is not configured")
			}

			slug := args[0]
			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}
			if err := svc.Renderer().ValidateTemplates(ctx); err != nil {
				return fmt.Errorf("validate required email templates: %w", err)
			}

			if dryRun {
				rendered, err := svc.PreviewIssue(ctx, app, slug)
				if err != nil {
					return err
				}
				out := cmd.OutOrStdout()
				fmt.Fprintf(out, "Subject: %s\n", rendered.Subject)
				fmt.Fprintf(out, "HTML bytes: %d\n", len(rendered.HTML))
				fmt.Fprintf(out, "--- Text Preview ---\n%s\n", rendered.Text)
				return nil
			}

			if strings.TrimSpace(testEmail) != "" {
				res, err := svc.SendTestIssue(ctx, app, slug, testEmail)
				if err != nil {
					return err
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Sent test email to %s (id=%s)\n", res.To, res.EmailID)
				return nil
			}

			res, err := svc.BroadcastIssue(ctx, app, slug)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Sent broadcast %s for issue %q at %s\n", res.BroadcastID, slug, res.SentAt)
			return nil
		},
	}
	sendCmd.Flags().StringVar(&testEmail, "test", "", "Send a single test email to this address without marking the issue as sent")
	sendCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Render the issue and print subject/size/text preview without sending")
	app.RootCmd.AddCommand(sendCmd)
}
