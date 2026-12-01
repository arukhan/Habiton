"use client";

import Link from "next/link";
import Image from "next/image";
import { useEffect, useMemo, useState } from "react";
import { Award, CalendarCheck, CheckCircle2, Crown, Flame, Footprints, Heart, LockKeyhole, ShieldCheck, Star, Target, TrendingUp, Trophy, X } from "lucide-react";
import { useLocale } from "@/context/LocaleContext";
import { useHabiton } from "@/context/AppContext";
import type { Achievements as AchievementProgress } from "@/types";

const badges = [
  { id: "first_step", title: "First step", description: "Complete any habit.", Icon: Footprints },
  { id: "three_days", title: "Three days in a row", description: "Complete one habit on three consecutive days.", Icon: Flame },
  { id: "unstoppable", title: "Unstoppable", description: "Reach a 7-day streak.", Icon: Flame },
  { id: "habit_master", title: "Habit Master", description: "Reach a 30-day streak.", Icon: Crown },
  { id: "small_steps", title: "Small Steps", description: "Complete 10 habit sessions.", Icon: CheckCircle2 },
  { id: "century_club", title: "Century Club", description: "Complete 100 habit sessions.", Icon: Trophy },
  { id: "perfect_day", title: "Perfect Day", description: "Complete every scheduled habit in one day.", Icon: Target },
  { id: "perfect_week", title: "Perfect Week", description: "Complete all scheduled habits in a calendar week.", Icon: CalendarCheck },
  { id: "comeback", title: "Hero’s comeback", description: "Complete a recovery micro-quest after a missed day.", Icon: Heart },
  { id: "rising_again", title: "Rising Again", description: "Complete a full recovery journey.", Icon: TrendingUp },
  { id: "resilient_hero", title: "Resilient Hero", description: "Complete 5 recovery journeys.", Icon: ShieldCheck },
  { id: "level_up", title: "Level Up!", description: "Reach hero level 5.", Icon: Star },
] as const;

type AchievementId = (typeof badges)[number]["id"];

type Props = {
  progress: AchievementProgress;
  mode?: "summary" | "full";
};

export function Achievements({ progress, mode = "summary" }: Props) {
  const { t } = useLocale();
  const { user } = useHabiton();
  const [newAward, setNewAward] = useState<AchievementId | null>(null);

  const unlocked = badges.filter((badge) => progress[badge.id]?.unlocked).length;
  const preview = useMemo(() => {
    const next = badges.filter((badge) => !progress[badge.id]?.unlocked)
      .sort((a, b) => {
        const ratio = (id: AchievementId) => {
          const item = progress[id];
          return item?.target ? item.current / item.target : 0;
        };
        return ratio(b.id) - ratio(a.id);
      });
    return [...next, ...badges.filter((badge) => progress[badge.id]?.unlocked)].slice(0, 3);
  }, [progress]);

  const visible = mode === "full" ? badges : preview;

  // First visit establishes a baseline. Later earned awards are announced once
  // per account on this device. The server remains the source of truth.
  useEffect(() => {
    if (!user?.id) return;
    const key = `habiton-achievements-seen:${user.id}`;
    const current = badges.filter((badge) => progress[badge.id]?.unlocked).map((badge) => badge.id);
    try {
      const stored = window.localStorage.getItem(key);
      if (stored !== null) {
        const previous = JSON.parse(stored) as unknown;
        if (Array.isArray(previous)) {
          const earned = current.find((id) => !previous.includes(id));
          if (earned) setNewAward(earned);
        }
      }
      window.localStorage.setItem(key, JSON.stringify(current));
    } catch {
      // Storage can be disabled; achievements continue to work normally.
    }
  }, [progress, user?.id]);

  const announced = badges.find((badge) => badge.id === newAward);

  return (
    <>
      <section className="card" aria-labelledby="achievements-heading">
        <div className="achievements-header">
          <h2 id="achievements-heading">{t(mode === "full" ? "All hero achievements" : "Hero achievements")}</h2>
          <span className="small-note">{unlocked} / {badges.length}</span>
        </div>
        <p className="muted achievements-intro">{t("Your milestones stay unlocked, even if your streak resets.")}</p>
        <div className="achievement-list">
          {visible.map(({ id, title, description, Icon }) => {
            const value = progress[id] ?? { current: 0, target: 1, unlocked: false };
            const percentage = value.target > 0 ? Math.min(100, Math.max(0, Math.round(100 * value.current / value.target))) : 0;
            return (
              <div key={id} className={`achievement-row-v2 ${value.unlocked ? "is-unlocked" : "is-locked"}`}>
                <span className="achievement-icon" aria-hidden="true">
                  {value.unlocked ? <Icon size={20} /> : <LockKeyhole size={18} />}
                </span>
                <div className="achievement-details">
                  <strong>{t(title)}</strong>
                  <small>{t(description)}</small>
                  {!value.unlocked && (
                    <div className="achievement-progress" role="progressbar"
                      aria-label={`${t(title)}: ${value.current} / ${value.target}`}
                      aria-valuemin={0} aria-valuemax={value.target} aria-valuenow={Math.min(value.target, value.current)}>
                      <span style={{ width: `${percentage}%` }} />
                    </div>
                  )}
                </div>
                <div className="achievement-state">
                  {value.unlocked ? <><Award size={17} aria-hidden="true"/><span>{t("Unlocked")}</span></>
                    : <span>{value.current} / {value.target}</span>}
                </div>
              </div>
            );
          })}
        </div>
        {mode === "summary" && (
          <Link className="achievement-expand" href="/achievements">
            {t("View all achievements")} <span aria-hidden="true">→</span>
          </Link>
        )}
      </section>
      {announced && (
        <div className="achievement-toast" role="status" aria-live="polite">
          <Image className="achievement-toast-penguin" src="/images/penguin-success.png" width={52} height={52} alt="" />
          <div>
            <strong>{t("Achievement unlocked!")}</strong>
            <span>{t(announced.title)}</span>
          </div>
          <button type="button" aria-label={t("Dismiss notification")} onClick={() => setNewAward(null)}>
            <X size={16} aria-hidden="true" />
          </button>
        </div>
      )}
    </>
  );
}
