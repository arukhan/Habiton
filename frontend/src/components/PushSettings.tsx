"use client";

import { useEffect, useState } from "react";
import { request } from "@/lib/api";
import { useHabiton } from "@/context/AppContext";

interface PushConfig { enabled: boolean; public_key?: string; }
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

  useEffect(() => {
    let active = true;
    setSubscribed(false);
    setMessage("");
    const available = typeof window !== "undefined" && window.isSecureContext && "serviceWorker" in navigator && "PushManager" in window && "Notification" in window;
    setSupported(available);
    if (!available || !user) return;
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
  }, [user?.id]);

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

  return (
    <section className="card" aria-label="Push notifications">
      <p className="eyebrow">STAY ON TRACK</p>
      <h2>Phone notifications</h2>
      <p className="muted">Enable push alerts for this device. Morning and evening reminders will be added next.</p>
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
    </section>
  );
}
