import {
  CartesianGrid,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { useMetrics, useUserBandwidth } from "../api/hooks";
import { formatTimeShort } from "../lib/format";
export default function LiveBandwidthChart({ email }: { email: string }) {
  const live = useUserBandwidth();
  const metrics = useMetrics("1h");
  const cur = live.data?.users?.[email];
  const series = (metrics.data?.samples ?? [])
    .map((s) => ({
      t: s.t,
      up: s.v[`user_${email}_uplink_bps`] ?? 0,
      down: s.v[`user_${email}_downlink_bps`] ?? 0,
    }))
    .filter((p) => p.up > 0 || p.down > 0);
  const fmtBps = (bps: number) =>
    bps > 1_000_000
      ? `${(bps / 1_000_000).toFixed(1)} Mbps`
      : bps > 1000
        ? `${(bps / 1000).toFixed(1)} Kbps`
        : `${bps.toFixed(0)} bps`;
  return (
    <div className="border-border dark:border-border-dark rounded-lg border">
      <div className="border-border text-muted dark:border-border-dark flex items-center justify-between border-b px-4 py-2 text-xs font-semibold tracking-wider uppercase">
        <span>Live bandwidth</span>
        {cur && (
          <span className="text-muted font-mono tracking-normal normal-case">
            ↓ {fmtBps(cur.downlink_bps)} · ↑ {fmtBps(cur.uplink_bps)}
          </span>
        )}
      </div>
      <div className="h-40 px-2 py-1">
        {series.length < 2 ? (
          <div className="text-muted dark:text-muted-dark flex h-full items-center justify-center text-xs">
            Collecting samples — bandwidth refreshes every 60s.
          </div>
        ) : (
          <ResponsiveContainer width="100%" height="100%">
            <LineChart data={series}>
              <CartesianGrid stroke="rgba(125,125,135,.15)" vertical={false} />
              <XAxis
                dataKey="t"
                tickFormatter={formatTimeShort}
                fontSize={10}
                stroke="rgba(125,125,135,.7)"
              />
              <YAxis
                fontSize={10}
                stroke="rgba(125,125,135,.7)"
                width={48}
                tickFormatter={fmtBps}
              />
              <Tooltip
                labelFormatter={(v) => formatTimeShort(Number(v))}
                formatter={(v) => fmtBps(Number(v))}
                contentStyle={{ borderRadius: 8 }}
              />
              <Line
                dataKey="down"
                name="↓"
                type="monotone"
                stroke="#1a7fbf"
                strokeWidth={1.5}
                dot={false}
                isAnimationActive={false}
              />
              <Line
                dataKey="up"
                name="↑"
                type="monotone"
                stroke="#f38020"
                strokeWidth={1.5}
                dot={false}
                isAnimationActive={false}
              />
            </LineChart>
          </ResponsiveContainer>
        )}
      </div>
    </div>
  );
}
