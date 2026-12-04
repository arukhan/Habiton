"use client";

import { useEffect, useState } from "react";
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
const defaultReminders: ReminderSettings = {
  morning_enabled: false,
  evening_enabled: false,
  morning_time: "09:00",
  evening_time: "20:30",
  timezone: "Asia/Almaty",
};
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
  const [reminders, setReminders] = useState<ReminderSettings>(defaultReminders);
  const [remindersLoaded, setRemindersLoaded] = useState(false);
  const [savingReminders, setSavingReminders] = useState(false);
  const [reminderMessage, setReminderMessage] = useState("");

  const userId = user?.id;
  useEffect(() => {
    let active = true;
    setSubscribed(false);
    setMessage("");
    setRemindersLoaded(false);
    if (userId) {
      void request<ReminderSettings>("/notifications/settings")
        .then((value) => { if (active) { setReminders(value); setRemindersLoaded(true); } })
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
  async function test() {
    setBusy(true); setMessage("");
    try {
      const reg = await registration();
      const sub = await reg.pushManager.getSubscription();
      if (!sub) throw new Error("Enable notifications first.");
      await request("/push/test", { method: "POST", body: JSON.stringify({ endpoint: sub.endpoint }) });
      setMessage("Test notification sent to the push service. Check your device notifications.");
    } catch (e) { setMessage(e instanceof Error ? e.message : "Could not send test notification"); }
    finally { setBusy(false); }
  }

  async function saveReminders() {
    setSavingReminders(true);
    setReminderMessage("");
    try {
      const saved = await request<ReminderSettings>("/notifications/settings", {
        method: "PATCH", body: JSON.stringify(reminders),
      });
      setReminders(saved);
      setReminderMessage("Reminder settings saved. Messages will arrive around your chosen times.");
    } catch (e) {
      setReminderMessage(e instanceof Error ? e.message : "Could not save reminders.");
    } finally { setSavingReminders(false); }
  }

  return (
    <section className="card" aria-label="Push notifications">
      <p className="eyebrow">STAY ON TRACK</p>
      <h2>Phone notifications</h2>
      <p className="muted">Enable push alerts for this device and choose daily reminders.</p>
      {!supported ? <p className="helper-text">This browser cannot use Web Push here. Use HTTPS. On iPhone, add Habiton to the Home Screen and open it there.</p>
        : !configured ? <p className="helper-text">Push is not configured on the server yet. Add VAPID keys to Backend settings.</p>
        : <div className="form-stack">
          <p className="helper-text">Device status: {subscribed ? "Enabled" : "Disabled"}</p>
          <div className="profile-actions">
            <button type="button" className="btn-primary" disabled={busy} onClick={() => void (subscribed ? disable() : enable())}>{busy ? "Please wait…" : subscribed ? "Disable notifications" : "Enable notifications"}</button>
            {subscribed && <button type="button" className="btn-outline" disabled={busy} onClick={() => void test()}>Send test notification</button>}
          </div>
        </div>}
      {message && <p className="helper-text" role="status">{message}</p>}
      {remindersLoaded && <div className="form-stack" style={{ marginTop: 20 }}>
        <h3>Daily reminders</h3>
        <p className="helper-text">Your habit schedule and streaks currently use Almaty time (UTC+5). Reminders are sent near your chosen time, not necessarily to the minute.</p>
        <label className="confirm">
          <input type="checkbox" checked={reminders.morning_enabled}
            onChange={(event) => setReminders({ ...reminders, morning_enabled: event.target.checked })} />
          Morning — today&apos;s planned habits
        </label>
        {reminders.morning_enabled && <label>Morning time
          <input type="time" value={reminders.morning_time}
            onChange={(event) => setReminders({ ...reminders, morning_time: event.target.value })} />
        </label>}
        <label className="confirm">
          <input type="checkbox" checked={reminders.evening_enabled}
            onChange={(event) => setReminders({ ...reminders, evening_enabled: event.target.checked })} />
          Evening — unfinished habits only
        </label>
        {reminders.evening_enabled && <label>Evening time
          <input type="time" value={reminders.evening_time}
            onChange={(event) => setReminders({ ...reminders, evening_time: event.target.value })} />
        </label>}
        <button type="button" className="btn-primary" disabled={savingReminders || !subscribed}
          onClick={() => void saveReminders()}>
          {savingReminders ? "Saving…" : "Save reminder settings"}
        </button>
        {!subscribed && <p className="helper-text">Enable device notifications first to receive reminders here.</p>}
        {reminderMessage && <p className="helper-text" role="status">{reminderMessage}</p>}
      </div>}
    </section>
  );
}
