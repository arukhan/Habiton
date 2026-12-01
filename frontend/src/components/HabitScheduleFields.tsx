"use client";

import { useLocale } from "@/context/LocaleContext";

const days = ["Mon","Tue","Wed","Thu","Fri","Sat","Sun"];
export function HabitScheduleFields({value,onChange}: {value:number;onChange:(v:number)=>void}) {
  const {t,locale}=useLocale();
  return <fieldset className="habit-schedule-fields">
    <legend>{t("Repeat on")}</legend>
    <div className="habit-schedule-days">
      {days.map((day,i)=><button key={i} type="button" aria-pressed={Boolean(value & (1<<i))}
        aria-label={t("Repeat on {day}",{day})} onClick={()=>{ const next=value ^ (1<<i);if(next)onChange(next); }}>
        {locale === "ru" ? t(`weekday.${i}`) : day}
      </button>)}
    </div>
    <p className="helper-text">{t("Select at least one day. Changes take effect tomorrow.")}</p>
  </fieldset>;
}
