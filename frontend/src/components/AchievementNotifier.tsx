"use client";

import Image from "next/image";
import { useEffect, useState } from "react";
import { X } from "lucide-react";
import { useHabiton } from "@/context/AppContext";
import { useLocale } from "@/context/LocaleContext";

// Keep this list in sync with the badge IDs used by Achievements.tsx.
const badgeTitles = [
  ["first_step", "First step"],
  ["three_days", "Three days in a row"],
  ["unstoppable", "Unstoppable"],
  ["habit_master", "Habit Master"],
  ["small_steps", "Small Steps"],
  ["century_club", "Century Club"],
  ["perfect_day", "Perfect Day"],
  ["perfect_week", "Perfect Week"],
  ["comeback", "Hero’s comeback"],
  ["rising_again", "Rising Again"],
  ["resilient_hero", "Resilient Hero"],
  ["level_up", "Level Up!"],
] as const;

type BadgeId = (typeof badgeTitles)[number][0];
type Notice = { account: string; badge: BadgeId };

export function AchievementNotifier() {
  const { user, insights } = useHabiton();
  const { t } = useLocale();
  const [queue, setQueue] = useState<Notice[]>([]);
  const account = user?.id;

  useEffect(() => {
    // Auth changes must never show another user's achievements.
    if (!account || !insights?.achievements) return;
    const key = `habiton-achievements-seen:${account}`;
    const unlocked = badgeTitles
      .filter(([id]) => insights.achievements?.[id]?.unlocked)
      .map(([id]) => id);
    try {
      const raw = window.localStorage.getItem(key);
      if (raw === null) {
        // Returning users on a new device should not receive a dozen old toasts.
        // A newly registered account gets an empty baseline before its first check-in.
        window.localStorage.setItem(key, JSON.stringify(unlocked));
        return;
      }
      let parsed: unknown;

try {
  parsed = JSON.parse(raw);
} catch {
  parsed = [];
}

const previous: string[] = Array.isArray(parsed)
  ? parsed.filter((item): item is string => typeof item === "string")
  : [];

const seen = new Set<string>(previous);
      const freshlyEarned = unlocked.filter((id) => !seen.has(id));
      // Never reannounce a badge that was already seen, even if it is temporarily
      // absent from a later API response. Persist before displaying the toast.
      const nextSeen = [...new Set([...seen, ...unlocked])];
      window.localStorage.setItem(key, JSON.stringify(nextSeen));
      if (freshlyEarned.length) {
        setQueue((existing) => [
          ...existing,
          ...freshlyEarned.filter((badge) => !existing.some((n) => n.account === account && n.badge === badge))
            .map((badge) => ({ account, badge })),
        ]);
      }
    } catch {
      // Storage may be blocked. Do not break the app or repeat announcements.
    }
  }, [account, insights?.achievements]);

  const visible = queue.find((notice) => notice.account === account);
  if (!visible) return null;
  const title = badgeTitles.find(([id]) => id === visible.badge)?.[1];
  if (!title) return null;

  return (
    <div className="achievement-toast" role="status" aria-live="polite">
      <Image className="achievement-toast-penguin" src="/images/penguin-success.png" width={52} height={52} alt="" />
      <div>
        <strong>{t("Achievement unlocked!")}</strong>
        <span>{t(title)}</span>
      </div>
      <button type="button" aria-label={t("Dismiss notification")}
        onClick={() => setQueue((items) => items.filter((n) => n !== visible))}>
        <X size={16} aria-hidden="true" />
      </button>
    </div>
  );
}
