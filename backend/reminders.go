package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// The app currently dates check-ins in Asia/Almaty. Keep reminders in the same
// timezone until date handling throughout the app supports user timezones.
const reminderTimezone = "Asia/Almaty"

type reminderSettings struct {
	MorningEnabled bool   `json:"morning_enabled"`
	EveningEnabled bool   `json:"evening_enabled"`
	MorningTime    string `json:"morning_time"`
	EveningTime    string `json:"evening_time"`
	Timezone       string `json:"timezone"`
}

func defaultReminderSettings() reminderSettings {
	return reminderSettings{MorningTime: "09:00", EveningTime: "20:30", Timezone: reminderTimezone}
}

func validReminderTime(s string) bool {
	if len(s) != 5 || s[2] != ':' {
		return false
	}
	h, errH := strconv.Atoi(s[:2])
	m, errM := strconv.Atoi(s[3:])
	return errH == nil && errM == nil && h >= 0 && h < 24 && m >= 0 && m < 60
}

func (a *App) getReminderSettings(c *gin.Context) {
	u, _ := a.current(c)
	v := defaultReminderSettings()
	err := a.DB.QueryRow(c.Request.Context(), `SELECT morning_enabled,evening_enabled,to_char(morning_time,'HH24:MI'),to_char(evening_time,'HH24:MI')
 FROM notification_preferences WHERE user_id=$1`, u.ID).Scan(&v.MorningEnabled, &v.EveningEnabled, &v.MorningTime, &v.EveningTime)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		fail(c, 500, "Could not load reminder preferences")
		return
	}
	c.JSON(200, v)
}

func (a *App) saveReminderSettings(c *gin.Context) {
	u, _ := a.current(c)
	var v reminderSettings
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2048)
	if c.ShouldBindJSON(&v) != nil || !validReminderTime(v.MorningTime) || !validReminderTime(v.EveningTime) || v.Timezone != reminderTimezone {
		fail(c, 400, "Invalid reminder settings")
		return
	}
	_, err := a.DB.Exec(c.Request.Context(), `INSERT INTO notification_preferences(user_id,morning_enabled,evening_enabled,morning_time,evening_time,timezone)
 VALUES($1,$2,$3,$4::time,$5::time,$6)
 ON CONFLICT(user_id) DO UPDATE SET morning_enabled=EXCLUDED.morning_enabled,evening_enabled=EXCLUDED.evening_enabled,
 morning_time=EXCLUDED.morning_time,evening_time=EXCLUDED.evening_time,timezone=EXCLUDED.timezone,updated_at=now()`, u.ID, v.MorningEnabled, v.EveningEnabled, v.MorningTime, v.EveningTime, v.Timezone)
	if err != nil {
		fail(c, 500, "Could not save reminder preferences")
		return
	}
	c.JSON(200, v)
}

// isReminderDue accepts a bounded lateness window (scheduled runners may be
// delayed). A database unique constraint handles overlap between runs.

func isReminderDue(now time.Time, clock string) bool {
	if !validReminderTime(clock) {
		return false
	}

	hour, _ := strconv.Atoi(clock[:2])
	minute, _ := strconv.Atoi(clock[3:])

	target := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		hour,
		minute,
		0,
		0,
		now.Location(),
	)

	delay := now.Sub(target)

	// Allow delayed GitHub Actions and sleeping Render instances
	// to catch up within 3 hours of the scheduled reminder.
	return delay >= 0 && delay < 3*time.Hour
}

type reminderRecipient struct {
	ID                       string
	Morning, Evening         bool
	MorningTime, EveningTime string
}

func (a *App) reminderCron(c *gin.Context) {
	secret := os.Getenv("PUSH_CRON_SECRET")
	provided := c.GetHeader("X-Cron-Secret")
	if len(secret) < 32 || len(provided) != len(secret) || subtle.ConstantTimeCompare([]byte(provided), []byte(secret)) != 1 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	if !pushReady() {
		fail(c, 503, "Push is not configured")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 180*time.Second)
	defer cancel()
	loc, err := time.LoadLocation(reminderTimezone)
	if err != nil {
		fail(c, 500, "Timezone unavailable")
		return
	}
	now := time.Now().In(loc)
	today := now.Format("2006-01-02")
	rows, err := a.DB.Query(ctx, `SELECT user_id::text,morning_enabled,evening_enabled,to_char(morning_time,'HH24:MI'),to_char(evening_time,'HH24:MI')
 FROM notification_preferences WHERE morning_enabled OR evening_enabled`)
	if err != nil {
		fail(c, 500, "Could not read reminder preferences")
		return
	}
	recipients := []reminderRecipient{}
	for rows.Next() {
		var r reminderRecipient
		if err = rows.Scan(&r.ID, &r.Morning, &r.Evening, &r.MorningTime, &r.EveningTime); err != nil {
			break
		}
		recipients = append(recipients, r)
	}
	if scanErr := rows.Err(); scanErr != nil {
		err = scanErr
	}
	rows.Close()
	if err != nil {
		fail(c, 500, "Could not scan reminder preferences")
		return
	}
	attempted, accepted, failed := 0, 0, 0
	for _, r := range recipients {
		if ctx.Err() != nil {
			break
		}
		kinds := []string{}
		if r.Morning && isReminderDue(now, r.MorningTime) {
			kinds = append(kinds, "morning")
		}
		if r.Evening && isReminderDue(now, r.EveningTime) {
			kinds = append(kinds, "evening")
		}
		if len(kinds) == 0 {
			continue
		}
		// Count only habits planned for today, using the date-effective schedule.
		var planned, remaining int
		err = a.DB.QueryRow(ctx, `SELECT count(*)::int, count(*) FILTER (WHERE
   NOT EXISTS(SELECT 1 FROM habit_logs l WHERE l.habit_id=h.id AND l.log_date=$2::date AND l.kind='full')
   AND NOT EXISTS(SELECT 1 FROM recovery_sessions r WHERE r.habit_id=h.id AND r.status IN ('offered','accepted','micro_completed','step_completed'))
   )::int
   FROM habits h WHERE h.user_id=$1 AND NOT h.archived AND
   (COALESCE((SELECT v.schedule_mask FROM habit_schedule_versions v WHERE v.habit_id=h.id AND v.effective_date <= $2::date
      ORDER BY v.effective_date DESC LIMIT 1),h.schedule_mask)
     & (1 << (EXTRACT(ISODOW FROM $2::date)::int - 1))) <> 0`, r.ID, today).Scan(&planned, &remaining)
		if err != nil {
			log.Printf("Reminder habit lookup failed: %v", err)
			failed++
			continue
		}
		for _, kind := range kinds {
			if kind == "morning" && planned == 0 {
				continue
			}
			if kind == "evening" && remaining <= 0 {
				continue
			}
			title, message := reminderContent(kind, planned, remaining)
			subs, subErr := a.DB.Query(ctx, `SELECT endpoint,p256dh,auth_key FROM push_subscriptions WHERE user_id=$1`, r.ID)
			if subErr != nil {
				log.Printf("Reminder subscription lookup failed: %v", subErr)
				failed++
				continue
			}
			list := []webpush.Subscription{}
			for subs.Next() {
				var s webpush.Subscription
				if e := subs.Scan(&s.Endpoint, &s.Keys.P256dh, &s.Keys.Auth); e == nil {
					list = append(list, s)
				}
			}
			subErr = subs.Err()
			subs.Close()
			if subErr != nil {
				log.Printf("Reminder subscription scan failed: %v", subErr)
				failed++
				continue
			}
			for _, sub := range list {
				if ctx.Err() != nil {
					break
				}
				// Claim the (device, reminder kind, local date) before contacting gateway;
				// retries and overlapping runners cannot generate duplicate pushes.
				var claimed string
				e := a.DB.QueryRow(ctx, `INSERT INTO notification_deliveries(id,user_id,endpoint,reminder_kind,local_date,status)
       VALUES($1,$2,$3,$4,$5::date,'sending') ON CONFLICT DO NOTHING RETURNING id::text`, newID(), r.ID, sub.Endpoint, kind, today).Scan(&claimed)
				if errors.Is(e, pgx.ErrNoRows) {
					continue
				}
				if e != nil {
					log.Printf("Reminder claim failed: %v", e)
					failed++
					continue
				}
				attempted++
				payload, _ := json.Marshal(gin.H{"title": title, "body": message, "url": "/today"})
				sendCtx, sendCancel := context.WithTimeout(ctx, 12*time.Second)
				resp, sendErr := webpush.SendNotificationWithContext(sendCtx, payload, &sub, &webpush.Options{
					Subscriber: os.Getenv("VAPID_SUBJECT"), VAPIDPublicKey: os.Getenv("VAPID_PUBLIC_KEY"),
					VAPIDPrivateKey: os.Getenv("VAPID_PRIVATE_KEY"), TTL: 3600, HTTPClient: &http.Client{Timeout: 10 * time.Second},
				})
				sendCancel()
				status := "failed"
				if sendErr == nil && resp != nil {
					_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 2048))
					resp.Body.Close()
					if resp.StatusCode >= 200 && resp.StatusCode < 300 {
						status = "accepted"
					} else if resp.StatusCode == 404 || resp.StatusCode == 410 {
						_, _ = a.DB.Exec(ctx, `DELETE FROM push_subscriptions WHERE user_id=$1 AND endpoint=$2`, r.ID, sub.Endpoint)
					}
					if status == "failed" {
						log.Printf("Reminder push rejected: status=%d", resp.StatusCode)
					}
				} else if sendErr != nil {
					log.Printf("Reminder gateway unavailable (request failed)")
				}
				if status == "accepted" {
					accepted++
				} else {
					failed++
				}
				if _, e := a.DB.Exec(ctx, `UPDATE notification_deliveries SET status=$2,completed_at=now() WHERE id=$1`, claimed, status); e != nil {
					log.Printf("Reminder delivery journal update failed: %v", e)
				}
			}
		}
	}
	if ctx.Err() != nil {
		log.Printf("Reminder cron exceeded time budget: %v", ctx.Err())
		fail(c, 503, "Reminder run exceeded time budget")
		return
	}
	c.JSON(200, gin.H{"ok": true, "attempted": attempted, "accepted": accepted, "failed": failed})
}

func reminderContent(kind string, planned, remaining int) (string, string) {
	if kind == "morning" {
		return "Good morning 🐧", fmt.Sprintf("You have %d %s planned today. One small step counts!", planned, pluralHabit(planned))
	}
	return "Your evening check-in 🌙", fmt.Sprintf("You have %d %s left today. Don't forget to check them off!", remaining, pluralHabit(remaining))
}
func pluralHabit(n int) string {
	if n == 1 {
		return "habit"
	}
	return "habits"
}
