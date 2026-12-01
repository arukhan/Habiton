"use client";

import { useMemo, useState } from "react";
import { Award, CalendarCheck, CheckCircle2, ChevronDown, Crown, Flame, Footprints, Heart, LockKeyhole, ShieldCheck, Star, Target, TrendingUp, Trophy } from "lucide-react";
import { useLocale } from "@/context/LocaleContext";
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

export function Achievements({ progress }: { progress: AchievementProgress }) {
  const { t } = useLocale();
  const [expanded, setExpanded] = useState(false);
  const unlocked = badges.filter((badge) => progress[badge.id]?.unlocked).length;
  const preview = useMemo(() => {
    const next = badges.filter((badge) => !progress[badge.id]?.unlocked)
      .sort((a, b) => {
        const p = (id: string) => {
          const value = progress[id];
          return value?.target ? value.current / value.target : 0;
        };
        return p(b.id) - p(a.id);
      });
    return [...next, ...badges.filter((badge) => progress[badge.id]?.unlocked)].slice(0, 3);
  }, [progress]);
  const visible = expanded ? badges : preview;

  return (
    <section className="card" aria-labelledby="achievements-heading">
      <div className="achievements-header">
        <h2 id="achievements-heading">{t("Hero achievements")}</h2>
        <span className="small-note">{unlocked} / {badges.length}</span>
      </div>
      <p className="muted achievements-intro">{t("Your milestones stay unlocked, even if your streak resets.")}</p>
      <div className="achievement-list">
        {visible.map(({ id, title, description, Icon }) => {
          const value = progress[id] ?? { current: 0, target: 1, unlocked: false };
          const percentage = value.target > 0 ? Math.min(100, Math.round(100 * value.current / value.target)) : 0;
          return (
            <div key={id} className={`achievement-row-v2 ${value.unlocked ? "is-unlocked" : "is-locked"}`}>
              <span className="achievement-icon" aria-hidden="true">
                {value.unlocked ? <Icon size={20} /> : <LockKeyhole size={18} />}
              </span>
              <div className="achievement-details">
                <strong>{t(title)}</strong>
                <small>{t(description)}</small>
                {!value.unlocked && <div className="achievement-progress" role="progressbar"
                  aria-label={`${t(title)}: ${value.current} / ${value.target}`}
                  aria-valuemin={0} aria-valuemax={value.target} aria-valuenow={value.current}>
                  <span style={{ width: `${percentage}%` }} />
                </div>}
              </div>
              <div className="achievement-state">
                {value.unlocked ? <><Award size={17} aria-hidden="true"/><span>{t("Unlocked")}</span></>
                  : <span>{value.current} / {value.target}</span>}
              </div>
            </div>
          );
        })}
      </div>
      <button type="button" className="achievement-expand" aria-expanded={expanded}
        onClick={() => setExpanded((old) => !old)}>
        {t(expanded ? "Show fewer achievements" : "View all achievements")}
        <ChevronDown size={16} className={expanded ? "achievement-chevron-open" : ""} aria-hidden="true" />
      </button>
    </section>
  );
}
