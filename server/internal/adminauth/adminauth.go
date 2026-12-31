package adminauth

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/hook"

	"github.com/webdavao/site/server/internal/siteconfig"
)

const (
	// CookieName is the HttpOnly session cookie storing the superuser auth JWT.
	CookieName = "webdavao_admin_session"

	// CSRFHeader is required on cookie-authenticated mutating requests.
	CSRFHeader = "X-WebDavao-Admin"

	// CSRFHeaderValue is the expected value of CSRFHeader.
	CSRFHeaderValue = "1"

	// SessionMaxAgeSeconds sets the cookie lifetime (7 days).
	SessionMaxAgeSeconds = 7 * 24 * 60 * 60
)

const (
	AuthMethodCookie = "cookie"
	AuthMethodBearer = "bearer"
)

// ErrInvalidCredentials indicates failed superuser email/password authentication.
var ErrInvalidCredentials = errors.New("invalid email or password")

// ErrUnauthorized indicates missing or invalid superuser authentication.
var ErrUnauthorized = errors.New("authentication required")

// SuperuserInfo summarizes the authenticated superuser account.
type SuperuserInfo struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// SecureCookieForOrigin reports whether cookies should carry the Secure flag for origin.
func SecureCookieForOrigin(origin string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(origin)), "https://")
}

// Login authenticates a PocketBase _superusers record and returns an HttpOnly session cookie.
func Login(app core.App, email, password string, secureCookie bool) (http.Cookie, SuperuserInfo, error) {
	normalizedEmail := strings.TrimSpace(strings.ToLower(email))
	if normalizedEmail == "" || password == "" {
		return http.Cookie{}, SuperuserInfo{}, ErrInvalidCredentials
	}

	record, err := app.FindAuthRecordByEmail(core.CollectionNameSuperusers, normalizedEmail)
	if err != nil || record == nil {
		// Fall back to case-insensitive match when created with mixed-case email.
		var matches []*core.Record
		qErr := app.RecordQuery(core.CollectionNameSuperusers).
			AndWhere(dbx.NewExp("LOWER(email) = {:email}", dbx.Params{"email": normalizedEmail})).
			Limit(1).
			All(&matches)
		if qErr == nil && len(matches) > 0 {
			record = matches[0]
			err = nil
		}
	}
	if err != nil || record == nil || !record.ValidatePassword(password) {
		return http.Cookie{}, SuperuserInfo{}, ErrInvalidCredentials
	}

	token, err := record.NewAuthToken()
	if err != nil {
		return http.Cookie{}, SuperuserInfo{}, err
	}

	cookie := http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secureCookie,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   SessionMaxAgeSeconds,
		Expires:  time.Now().UTC().Add(SessionMaxAgeSeconds * time.Second),
	}

	info := SuperuserInfo{
		ID:    record.Id,
		Email: record.Email(),
	}
	return cookie, info, nil
}

// Logout returns an expired cookie that clears the superuser session in the browser.
func Logout(secureCookie bool) http.Cookie {
	return http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secureCookie,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0).UTC(),
	}
}

// AuthenticateRequest resolves a superuser record from Authorization header or HttpOnly session cookie.
// It returns the authenticated record, the auth method ("bearer" or "cookie"), or ErrUnauthorized.
func AuthenticateRequest(re *core.RequestEvent) (*core.Record, string, error) {
	if re == nil || re.Request == nil || re.App == nil {
		return nil, "", ErrUnauthorized
	}

	if authHeader := strings.TrimSpace(re.Request.Header.Get("Authorization")); authHeader != "" {
		token := extractBearerToken(authHeader)
		if token == "" {
			return nil, "", ErrUnauthorized
		}
		rec, err := findSuperuserByToken(re.App, token)
		if err != nil {
			return nil, "", ErrUnauthorized
		}
		return rec, AuthMethodBearer, nil
	}

	cookie, err := re.Request.Cookie(CookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		return nil, "", ErrUnauthorized
	}
	rec, err := findSuperuserByToken(re.App, strings.TrimSpace(cookie.Value))
	if err != nil {
		return nil, "", ErrUnauthorized
	}
	return rec, AuthMethodCookie, nil
}

// IsSuperuserRequest reports whether re carries a valid superuser bearer token or session cookie.
func IsSuperuserRequest(re *core.RequestEvent) bool {
	rec, _, err := AuthenticateRequest(re)
	return err == nil && rec != nil
}

func extractBearerToken(header string) string {
	trimmed := strings.TrimSpace(header)
	if len(trimmed) >= 7 && strings.EqualFold(trimmed[:7], "Bearer ") {
		return strings.TrimSpace(trimmed[7:])
	}
	// Preserve compatibility with PocketBase clients/tests sending a raw JWT.
	if strings.ContainsAny(trimmed, " \t") {
		return ""
	}
	return trimmed
}

func findSuperuserByToken(app core.App, token string) (*core.Record, error) {
	rec, err := app.FindAuthRecordByToken(token, core.TokenTypeAuth)
	if err != nil || rec == nil {
		return nil, ErrUnauthorized
	}
	if rec.Collection() == nil || rec.Collection().Name != core.CollectionNameSuperusers {
		return nil, ErrUnauthorized
	}
	return rec, nil
}

func isMutatingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func parseOriginString(raw string) (scheme string, host string, ok bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "", false
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return "", "", false
	}
	scheme = strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", "", false
	}
	host = strings.ToLower(u.Host)
	if (scheme == "https" && strings.HasSuffix(host, ":443")) || (scheme == "http" && strings.HasSuffix(host, ":80")) {
		if h, p, err := net.SplitHostPort(host); err == nil && ((scheme == "https" && p == "443") || (scheme == "http" && p == "80")) {
			host = h
		}
	}
	return scheme, host, true
}

func isLocalHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.Trim(strings.ToLower(strings.TrimSpace(host)), "[]")
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

// ValidateCSRF checks custom header and Origin/Referer on cookie-authenticated mutating requests.
func ValidateCSRF(re *core.RequestEvent) error {
	if re == nil || re.Request == nil {
		return errors.New("invalid request")
	}
	if !isMutatingMethod(re.Request.Method) {
		return nil
	}

	if re.Request.Header.Get(CSRFHeader) != CSRFHeaderValue {
		return errors.New("missing or invalid X-WebDavao-Admin header")
	}

	rawSource := strings.TrimSpace(re.Request.Header.Get("Origin"))
	if rawSource == "" {
		rawSource = strings.TrimSpace(re.Request.Header.Get("Referer"))
	}
	if rawSource == "" {
		return nil
	}

	srcScheme, srcHost, ok := parseOriginString(rawSource)
	if !ok {
		return errors.New("invalid request origin")
	}

	canonicalOrigin := siteconfig.CanonicalOrigin(re.App)
	canonScheme, canonHost, canonOK := parseOriginString(canonicalOrigin)
	if canonOK && srcScheme == canonScheme && srcHost == canonHost {
		return nil
	}

	reqHost := strings.ToLower(strings.TrimSpace(re.Request.Host))
	if reqHost != "" && isLocalHost(reqHost) && srcHost == reqHost {
		return nil
	}

	return errors.New("cross-origin admin request blocked")
}

// RequireSuperuser returns a PocketBase route middleware accepting either a valid HttpOnly
// superuser session cookie or Authorization bearer/JWT token. Cookie-authenticated mutating
// requests must also pass CSRF header and Origin/Referer validation.
func RequireSuperuser() *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Id: "webdavaoRequireSuperuser",
		Func: func(re *core.RequestEvent) error {
			record, method, err := AuthenticateRequest(re)
			if err != nil {
				return re.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Authentication required.",
				})
			}

			if method == AuthMethodCookie {
				if csrfErr := ValidateCSRF(re); csrfErr != nil {
					return re.JSON(http.StatusForbidden, map[string]string{
						"error": csrfErr.Error(),
					})
				}
			}

			re.Auth = record
			return re.Next()
		},
	}
}
