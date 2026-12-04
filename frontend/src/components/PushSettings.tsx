"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { BellRing, ChevronRight } from "lucide-react";
import { request } from "@/lib/api";
import { useHabiton } from "@/context/AppContext";

interface PushConfig { enabled: boolean; public_key?: string; }
interface ReminderSettings {
  morning_enabled: boolean;
  evening_enabled: boolean;
  morning_time: string;
  evening_time: string;
  timezone: string;
}
function publicKeyBytes(base64url: string): ArrayBuffer {
  const base64 = base64url.replace(/-/g, "+").replace(/_/g, "/");
  const bytes = atob(base64.padEnd(Math.ceil(base64.length / 4) * 4, "="));
  const array = new Uint8Array(new ArrayBuffer(bytes.length));
  for (let i = 0; i < bytes.length; i++) array[i] = bytes.charCodeAt(i);
  return array.buffer;
}

export function PushSettings() {
  const { user } = useHabiton();
  const [supported, setSupported] = useState(true);
  const [configured, setConfigured] = useState(false);
  const [key, setKey] = useState("");
  const [subscribed, setSubscribed] = useState(false);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [reminders, setReminders] = useState<ReminderSettings | null>(null);
  const [reminderMessage, setReminderMessage] = useState("");

  const userId = user?.id;
  useEffect(() => {
    let active = true;
    setSubscribed(false);
    setMessage("");
    setReminderMessage("");
    setReminders(null);
    if (userId) {
      void request<ReminderSettings>("/notifications/settings")
        .then((value) => { if (active) { setReminders(value); } })
        .catch(() => { if (active) setReminderMessage("Could not load reminder settings."); });
    }
    const available = typeof window !== "undefined" && window.isSecureContext && "serviceWorker" in navigator && "PushManager" in window && "Notification" in window;
    setSupported(available);
    if (!available || !userId) return;
    void (async () => {
      try {
        const cfg = await request<PushConfig>("/push/config");
        if (!active) return;
        setConfigured(cfg.enabled);
        setKey(cfg.public_key || "");
        if (!cfg.enabled) return;
        const reg = await navigator.serviceWorker.register("/push-sw.js", { scope: "/" });
        const sub = await reg.pushManager.getSubscription();
        if (!active) return;
        setSubscribed(Boolean(sub));
        // Reconcile device subscription after refresh/login. Backend checks ownership.
        // Do not automatically subscribe or request notification permission.
        if (sub) {
          try { await request("/push/subscribe", { method: "POST", body: JSON.stringify(sub) }); }
          catch { if (active) setMessage("This device subscription may belong to another account. Disable it and enable again."); }
        }
      } catch { if (active) setMessage("Could not load push settings."); }
    })();
    return () => { active = false; };
  }, [userId]);

  async function registration(): Promise<ServiceWorkerRegistration> {
    const reg = await navigator.serviceWorker.register("/push-sw.js", { scope: "/" });
    await navigator.serviceWorker.ready;
    return reg;
  }
  async function enable() {
    setBusy(true); setMessage("");
    try {
      const permission = await Notification.requestPermission();
      if (permission !== "granted") throw new Error("Notifications permission was not granted.");
      const reg = await registration();
      let sub = await reg.pushManager.getSubscription();
      if (!sub) sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: publicKeyBytes(key) });
      await request("/push/subscribe", { method: "POST", body: JSON.stringify(sub) });
      setSubscribed(true);
      setMessage("Notifications enabled for this device.");
    } catch (e) { setMessage(e instanceof Error ? e.message : "Could not enable notifications"); }
    finally { setBusy(false); }
  }
  async function disable() {
    setBusy(true); setMessage("");
    try {
      const reg = await registration();
      const sub = await reg.pushManager.getSubscription();
      if (sub) {
        await request("/push/unsubscribe", { method: "POST", body: JSON.stringify({ endpoint: sub.endpoint }) });
        await sub.unsubscribe();
      }
      setSubscribed(false);
      setMessage("Notifications disabled on this device.");
    } catch (e) { setMessage(e instanceof Error ? e.message : "Could not disable notifications"); }
    finally { setBusy(false); }
  }
return (
  <section className="card" aria-label="Push notifications">
    <p className="eyebrow">STAY ON TRACK</p>
    <h2>Phone notifications</h2>
    <p className="muted">
      Control push notifications for this device.
    </p>

    {!supported ? (
      <p className="helper-text">
        This browser cannot use Web Push here. Use HTTPS.
        On iPhone, add Habiton to the Home Screen and open it there.
      </p>
    ) : !configured ? (
      <p className="helper-text">
        Push notifications are currently unavailable.
      </p>
    ) : (
      <div className="form-stack">
        <p className="helper-text">
          Device status: {subscribed ? "Enabled" : "Disabled"}
        </p>

        <div className="profile-actions">
          <button
            type="button"
            className="btn-primary"
            disabled={busy}
            onClick={() => void (subscribed ? disable() : enable())}
          >
            {busy
              ? "Please wait…"
              : subscribed
                ? "Disable notifications"
                : "Enable notifications"}
          </button>
        </div>
      </div>
    )}

    {message && (
      <p className="helper-text" role="status">
        {message}
      </p>
    )}

    <Link
      className="reminder-summary-link"
      href="/settings/reminders"
      aria-label="Open daily reminder settings"
    >
      <span className="reminder-summary-icon">
        <BellRing size={20} aria-hidden="true" />
      </span>

      <span className="reminder-summary-copy">
        <strong>Daily reminders</strong>
        <small>
          {reminders
            ? [
                reminders.morning_enabled
                  ? `Morning ${reminders.morning_time.slice(0, 5)}`
                  : null,
                reminders.evening_enabled
                  ? `Evening ${reminders.evening_time.slice(0, 5)}`
                  : null,
              ]
                .filter(Boolean)
                .join(" · ") || "Reminders are off"
            : reminderMessage || "Choose your reminder times"}
        </small>
      </span>

      <ChevronRight size={20} aria-hidden="true" />
    </Link>
  </section>
);

}
