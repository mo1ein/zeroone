import { useQuery } from "@tanstack/react-query";
import { Link } from "wouter";
import { ArrowRight, Server, RefreshCw } from "lucide-react";
import { api } from "../api/client";
import { useHealth } from "../api/hooks";
import PageHeader from "../components/PageHeader";
import StatusPill from "../components/StatusPill";

type Inventory = {
  servers: { id: string; name: string; role: "entry" | "exit"; country: string }[];
  links: { entry: string; exit: string; tunnel: string; monitored: boolean; aliases: string[] }[];
  exit_count: number;
  redundant: boolean;
  failover_enabled: boolean;
};
export default function Servers() {
  const inventory = useQuery({
    queryKey: ["servers"],
    queryFn: () => api<Inventory>("/api/servers"),
    retry: false,
    refetchInterval: 30000,
  });
  const health = useHealth();
  const data = inventory.data;
  const label = (id: string) => data?.servers.find((n) => n.id === id)?.name ?? id;
  return (
    <>
      <PageHeader
        title="Servers"
        subtitle="Read-only inventory · Shared routes count once"
        actions={
          <button
            className="btn"
            disabled={inventory.isFetching || health.isFetching}
            onClick={() => {
              void inventory.refetch();
              void health.refetch();
            }}
          >
            <RefreshCw size={14} />
            Refresh
          </button>
        }
      />
      {inventory.isPending ? (
        <p role="status">Loading inventory…</p>
      ) : inventory.isError ? (
        <p role="alert" className="panel p-5">
          {inventory.error.message}
        </p>
      ) : (
        data && (
          <div className="space-y-5">
            <section className="panel grid grid-cols-2 gap-4 p-5 sm:grid-cols-3">
              <div>
                <div className="kpi-label">Mapped exits</div>
                <strong className="text-xl">{data.exit_count}</strong>
              </div>
              <div>
                <div className="kpi-label">Redundancy</div>
                <strong>{data.redundant ? "Multiple destinations" : "No alternate exit"}</strong>
              </div>
              <div>
                <div className="kpi-label">Automatic failover</div>
                <strong>{data.failover_enabled ? "Enabled" : "Off"}</strong>
              </div>
            </section>
            <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
              {data.servers.map((n) => (
                <section key={n.id} className="panel p-5">
                  <div className="flex items-center gap-3">
                    <Server size={18} />
                    <h2 className="font-semibold">{n.name}</h2>
                    <span className="text-muted dark:text-muted-dark ml-auto text-sm">
                      {n.country} · {n.role === "entry" ? "Entry" : "Exit"}
                    </span>
                  </div>
                  <div className="text-muted dark:text-muted-dark mt-2 font-mono text-xs">
                    {n.id}
                  </div>
                </section>
              ))}
            </div>
            {data.links.map((link) => {
              const t = health.data?.tunnels?.find((item) => item.name === link.tunnel);
              const current =
                link.monitored && t && !health.isError && Date.now() - health.dataUpdatedAt < 30000;
              return (
                <section key={link.tunnel} className="panel space-y-3 p-5 text-sm">
                  <div className="flex flex-wrap items-center justify-between gap-3">
                    <h2 className="flex items-center gap-2 font-semibold">
                      {label(link.entry)}
                      <ArrowRight size={15} />
                      {label(link.exit)}
                    </h2>
                    {current && t ? (
                      <StatusPill
                        ok={t.healthy}
                        label={t.healthy ? "Link healthy" : t.up ? "Link degraded" : "Link down"}
                      />
                    ) : (
                      <span>{link.monitored ? "Check unavailable" : "Unmonitored"}</span>
                    )}
                  </div>
                  <div className="flex flex-wrap items-center gap-2">
                    <Link className="underline" href="/tunnels">
                      {link.tunnel}
                    </Link>
                    {current && t?.latency_ms != null && <span>· {t.latency_ms} ms</span>}
                  </div>
                  <p>Outbound labels · {link.aliases.join(", ") || "No matching routes"}</p>
                  {link.aliases.length > 1 && (
                    <p className="text-warn dark:text-warn-dark">
                      These labels share one exit. If it goes offline, both routes stop working.
                    </p>
                  )}
                  <p className="text-muted dark:text-muted-dark text-xs">
                    {link.monitored && health.data?.generated_at
                      ? "Last check · " + new Date(health.data.generated_at).toLocaleString()
                      : "No recorded check"}
                  </p>
                </section>
              );
            })}
          </div>
        )
      )}
    </>
  );
}
