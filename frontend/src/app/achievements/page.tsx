"use client";

import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { Achievements } from "@/components/Achievements";
import { Shell } from "@/components/Shell";
import { useHabiton } from "@/context/AppContext";
import { useLocale } from "@/context/LocaleContext";

export default function AchievementsPage() {
  const { insights, insightsError } = useHabiton();
  const { t } = useLocale();

  return (
    <Shell>
      <Link href="/profile" className="achievement-back">
        <ArrowLeft size={17} aria-hidden="true" /> {t("Back to profile")}
      </Link>
      <p className="eyebrow">{t("YOUR HERO JOURNEY")}</p>
      <h1>{t("Your achievements")}</h1>
      <p className="muted achievement-page-intro">{t("Every small step is worth celebrating.")}</p>
      {insights?.achievements ? (
        <Achievements progress={insights.achievements} mode="full" />
      ) : (
        <p className={insightsError ? "error" : "muted"} role="status">
          {insightsError || t("Loading achievements...")}
        </p>
      )}
    </Shell>
  );
}
