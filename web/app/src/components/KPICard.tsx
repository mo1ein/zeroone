import { ReactNode } from "react";

type Series = { t: number; v: number }[];

export default function KPICard({
  label,
  value,
  hint,
  series,
  tone = "default",
  icon,
}: {
  label: string;
  value: ReactNode;
  hint?: ReactNode;
  series?: Series;
  tone?: "default" | "ok" | "warn" | "bad";
  icon?: ReactNode;
}) {
  const stroke =
    tone === "ok"
      ? "#0a8050"
      : tone === "warn"
        ? "#b45309"
        : tone === "bad"
          ? "#b91c1c"
          : "#f38020";
  return (
    <div className="panel panel-pad relative overflow-hidden">
      <div className="flex items-start justify-between gap-2">
        <div className="kpi-label">{label}</div>
        {icon && <div className="text-muted dark:text-muted-dark">{icon}</div>}
      </div>
      <div className="kpi-value mt-1">{value}</div>
      {hint && <div className="kpi-foot mt-1">{hint}</div>}
      {series && series.length > 1 && (
        <div className="-mx-5 mt-3 -mb-5 h-12">
          <Sparkline series={series} stroke={stroke} />
        </div>
      )}
    </div>
  );
}

// Keep the overview independent of the analytics library.
function Sparkline({ series, stroke }: { series: Series; stroke: string }) {
  const values = series.map(({ v }) => v);
  const max = Math.max(1, ...values);
  const points = values
    .map((v, i) => (100 * i) / (values.length - 1) + "," + (46 - (44 * v) / max))
    .join(" ");
  return (
    <svg
      viewBox="0 0 100 48"
      preserveAspectRatio="none"
      width="100%"
      height="100%"
      aria-hidden="true"
    >
      <polygon points={"0,48 " + points + " 100,48"} fill={stroke} fillOpacity={0.1} />
      <polyline
        points={points}
        fill="none"
        stroke={stroke}
        strokeWidth="1.5"
        vectorEffect="non-scaling-stroke"
      />
    </svg>
  );
}
