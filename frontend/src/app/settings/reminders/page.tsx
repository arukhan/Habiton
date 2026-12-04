"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { ArrowLeft, Moon, Sun } from "lucide-react";
import { Shell } from "@/components/Shell";
import { useHabiton } from "@/context/AppContext";
import { request } from "@/lib/api";

interface ReminderSettings {
  morning_enabled: boolean;
  evening_enabled: boolean;
  morning_time: string;
  evening_time: string;
  timezone: string;
}

const defaults: ReminderSettings = {
  morning_enabled: false,
  evening_enabled: false,
  morning_time: "09:00",
  evening_time: "20:30",
  timezone: "Asia/Almaty",
};

export default function ReminderSettingsPage() {
  const { user } = useHabiton();
  const userId = user?.id;
  const [settings, setSettings] = useState<ReminderSettings>(defaults);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    if (!userId) { setLoading(false); return; }
    setLoading(true);
    setError("");
    void request<ReminderSettings>("/notifications/settings")
      .then((value) => { if (active) setSettings(value); })
      .catch((e: unknown) => {
        if (active) setError(e instanceof Error ? e.message : "Could not load reminder settings.");
      })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [userId]);

  async function save() {
    setNotice("");
    setError("");
    setSaving(true);
    try {
      const saved = await request<ReminderSettings>("/notifications/settings", {
        method: "PATCH", body: JSON.stringify(settings),
      });
      setSettings(saved);
      setNotice("Reminder settings saved. Messages will arrive around your chosen times.");
    } catch (e) {
      setError(e instanceof Error ? e.message : "Could not save reminders.");
    } finally { setSaving(false); }
  }

  return <Shell>
    <Link href="/profile" className="back-link reminder-back"><ArrowLeft size={17} /> Back to profile</Link>
    <p className="eyebrow">STAY ON TRACK</p>
    <h1>Daily reminders</h1>
    <p className="muted">Choose when your penguin reminds you to take a small step.</p>
    <section className="card reminder-settings-card" aria-label="Daily reminder settings">
      {loading ? <p className="helper-text">Loading reminder settings…</p> : <div className="reminder-editor">
        <div className="reminder-editor-section">
          <label className="reminder-toggle">
            <span className="reminder-toggle-label"><Sun size={18} aria-hidden="true" /> Morning reminder</span>
            <input type="checkbox" checked={settings.morning_enabled} onChange={(e) => setSettings(v => ({ ...v, morning_enabled: e.target.checked }))}/>
          </label>
          <p className="helper-text">Get ready for habits planned today.</p>
          {settings.morning_enabled && <label className="reminder-time-label" htmlFor="habit-morning-time">Morning time
            <input id="habit-morning-time" type="time" value={settings.morning_time.slice(0, 5)}
              onChange={(e) => setSettings(v => ({ ...v, morning_time: e.target.value }))}/>
          </label>}
        </div>
        <div className="reminder-editor-section">
          <label className="reminder-toggle">
            <span className="reminder-toggle-label"><Moon size={18} aria-hidden="true" /> Evening reminder</span>
            <input type="checkbox" checked={settings.evening_enabled} onChange={(e) => setSettings(v => ({ ...v, evening_enabled: e.target.checked }))}/>
          </label>
          <p className="helper-text">Only sent when scheduled habits are unfinished.</p>
          {settings.evening_enabled && <label className="reminder-time-label" htmlFor="habit-evening-time">Evening time
            <input id="habit-evening-time" type="time" value={settings.evening_time.slice(0, 5)}
              onChange={(e) => setSettings(v => ({ ...v, evening_time: e.target.value }))}/>
          </label>}
        </div>
        <p className="helper-text reminder-timezone">Timezone: Asia/Almaty (UTC+5). Reminders are sent near your chosen time.</p>
        <button type="button" className="btn-primary" onClick={() => void save()} disabled={saving}>
          {saving ? "Saving…" : "Save reminder settings"}
        </button>
      </div>}
      {error && <p className="error" role="alert">{error}</p>}
      {notice && <p className="profile-notice" role="status">{notice}</p>}
    </section>
  </Shell>;
}
