package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// Only use known browser push gateways; never issue HTTP requests to arbitrary
// endpoints provided by a client. This prevents server-side request forgery.
func validPushEndpoint(raw string) bool {
	if len(raw) > 2048 {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || u.Hostname() == "" || u.Port() != "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, domain := range []string{"fcm.googleapis.com", "updates.push.services.mozilla.com", "push.services.mozilla.com", "web.push.apple.com", "push.apple.com", "notify.windows.com", "wns.windows.com"} {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}

func pushReady() bool {
	return os.Getenv("VAPID_PUBLIC_KEY") != "" && os.Getenv("VAPID_PRIVATE_KEY") != "" && os.Getenv("VAPID_SUBJECT") != ""
}

func (a *App) pushConfig(c *gin.Context) {
	if !pushReady() {
		c.JSON(http.StatusOK, gin.H{"enabled": false})
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": true, "public_key": os.Getenv("VAPID_PUBLIC_KEY")})
}

func (a *App) pushSubscribe(c *gin.Context) {
	u, _ := a.current(c)
	if !pushReady() {
		fail(c, http.StatusServiceUnavailable, "Push is not configured")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	var body struct {
		Endpoint string `json:"endpoint"`
		Keys     struct {
			P256dh string `json:"p256dh"`
			Auth   string `json:"auth"`
		} `json:"keys"`
	}
	if c.ShouldBindJSON(&body) != nil || !validPushEndpoint(body.Endpoint) || len(body.Keys.P256dh) < 40 || len(body.Keys.P256dh) > 256 || len(body.Keys.Auth) < 12 || len(body.Keys.Auth) > 128 {
		fail(c, http.StatusBadRequest, "Invalid push subscription")
		return
	}
	// Conflict with another account must not silently steal their subscription.
	_, err := a.DB.Exec(c.Request.Context(), `INSERT INTO push_subscriptions(id,user_id,endpoint,p256dh,auth_key)
        VALUES($1,$2,$3,$4,$5)
        ON CONFLICT (endpoint) DO UPDATE SET p256dh=EXCLUDED.p256dh,auth_key=EXCLUDED.auth_key
        WHERE push_subscriptions.user_id=EXCLUDED.user_id`, newID(), u.ID, body.Endpoint, body.Keys.P256dh, body.Keys.Auth)
	if err != nil {
		fail(c, 500, "Could not store push subscription")
		return
	}
	// PostgreSQL reports zero affected rows when the endpoint belongs to another user.
	var owner string
	if err := a.DB.QueryRow(c.Request.Context(), `SELECT user_id::text FROM push_subscriptions WHERE endpoint=$1`, body.Endpoint).Scan(&owner); err != nil || owner != u.ID {
		fail(c, http.StatusConflict, "Subscription belongs to another account")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (a *App) pushUnsubscribe(c *gin.Context) {
	u, _ := a.current(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var body struct {
		Endpoint string `json:"endpoint"`
	}
	if c.ShouldBindJSON(&body) != nil || !validPushEndpoint(body.Endpoint) {
		fail(c, 400, "Invalid endpoint")
		return
	}
	if _, err := a.DB.Exec(c.Request.Context(), `DELETE FROM push_subscriptions WHERE user_id=$1 AND endpoint=$2`, u.ID, body.Endpoint); err != nil {
		fail(c, 500, "Could not remove subscription")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (a *App) pushTest(c *gin.Context) {
	u, _ := a.current(c)
	if !pushReady() {
		fail(c, http.StatusServiceUnavailable, "Push is not configured")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var body struct {
		Endpoint string `json:"endpoint"`
	}
	if c.ShouldBindJSON(&body) != nil || !validPushEndpoint(body.Endpoint) {
		fail(c, 400, "Invalid endpoint")
		return
	}
	var sub webpush.Subscription
	// Atomic per-subscription throttle: max one test push per minute.
	err := a.DB.QueryRow(c.Request.Context(), `UPDATE push_subscriptions SET last_test_at=now()
        WHERE user_id=$1 AND endpoint=$2 AND (last_test_at IS NULL OR last_test_at < now() - interval '60 seconds')
        RETURNING endpoint,p256dh,auth_key`, u.ID, body.Endpoint).Scan(&sub.Endpoint, &sub.Keys.P256dh, &sub.Keys.Auth)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(c, 429, "Subscription not found or test sent recently (wait 60 seconds)")
		return
	}
	if err != nil {
		fail(c, 500, "Could not load subscription")
		return
	}

	payload, _ := json.Marshal(gin.H{"title": "Habiton 🐧", "body": "Notifications are working! Your penguin says hello.", "url": "/today"})
	ctx, cancel := context.WithTimeout(c.Request.Context(), 12*time.Second)
	defer cancel()
	resp, err := webpush.SendNotificationWithContext(ctx, payload, &sub, &webpush.Options{
		Subscriber:      os.Getenv("VAPID_SUBJECT"),
		VAPIDPublicKey:  os.Getenv("VAPID_PUBLIC_KEY"),
		VAPIDPrivateKey: os.Getenv("VAPID_PRIVATE_KEY"),
		TTL:             120,
		HTTPClient:      &http.Client{Timeout: 10 * time.Second},
	})
	if err != nil {
		fail(c, http.StatusBadGateway, "Push gateway unavailable")
		return
	}
	defer resp.Body.Close()

	responseBody, readErr := io.ReadAll(io.LimitReader(resp.Body, 2048))

	if readErr != nil {
		log.Printf("Web Push: failed to read response: %v", readErr)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var detail struct {
			Reason  string `json:"reason"`
			Error   string `json:"error"`
			Message string `json:"message"`
		}

		_ = json.Unmarshal(responseBody, &detail)

		reason := detail.Reason
		if reason == "" {
			reason = detail.Error
		}
		if reason == "" {
			reason = detail.Message
		}
		if len(reason) > 150 {
			reason = reason[:150]
		}

		log.Printf(
			"Web Push rejected: status=%d reason=%q",
			resp.StatusCode,
			reason,
		)
	}
	if resp.StatusCode == 404 || resp.StatusCode == 410 {
		_, _ = a.DB.Exec(c.Request.Context(), `DELETE FROM push_subscriptions WHERE user_id=$1 AND endpoint=$2`, u.ID, body.Endpoint)
		fail(c, 410, "Subscription expired. Enable notifications again")
		return
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		fail(c, 502, "Push service rejected the message")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "message": "Test push accepted by browser push service"})
}
