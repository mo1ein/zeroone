import { useEffect, useRef } from "react";
import { ArrowRight, ChevronLeft, ChevronRight, X } from "lucide-react";
import catalog from "./protocolDetails.json";
import type { ProtocolDraft, Template } from "./protocolDrafts";

type Props = {
  id: string;
  draft?: ProtocolDraft;
  onEdit: () => void;
  onDelete: () => void;
  deleteError?: string;
  label: string;
  port: number;
  mobile: boolean;
  groups: string[];
  step: (offset: number) => void;
  position: number;
  count: number;
  close: () => void;
};
export default function ProtocolDetails({
  id,
  draft,
  onEdit,
  onDelete,
  deleteError,
  label,
  port,
  mobile,
  groups,
  step,
  position,
  count,
  close,
}: Props) {
  const dialog = useRef<HTMLDialogElement>(null);
  const body = useRef<HTMLDivElement>(null);
  const template = draft?.template ?? (id as Template);
  const profile = catalog[template];
  useEffect(() => {
    const el = dialog.current!;
    el.showModal();
    return () => el.close();
  }, []);
  useEffect(() => {
    body.current?.scrollTo(0, 0);
  }, [id]);
  const hops = [profile.protocol, profile.transport, profile.network];
  const details = {
    Protocol: profile.protocol,
    Transport: profile.transport,
    Server: draft?.address ?? profile.address,
    Port: port + " / " + profile.network,
    Security: template === "ss2022" ? "Shadowsocks AEAD" : "TLS",
    ...(draft?.settings ?? profile.settings),
  };
  const muted = "text-muted dark:text-muted-dark";
  return (
    <dialog
      ref={dialog}
      aria-labelledby="detail-title"
      onCancel={(e) => {
        e.preventDefault();
        close();
      }}
      onClick={(e) => {
        if (e.target === e.currentTarget) close();
      }}
      className="bg-panel text-text dark:text-text-dark dark:bg-panel-dark shadow-elev m-auto w-[min(640px,96vw)] max-w-none rounded-xl p-0 backdrop:bg-black/45"
    >
      <div className="flex max-h-[90dvh] flex-col">
        <header className="border-border dark:border-border-dark flex items-center justify-between gap-2 border-b px-4 py-4 sm:px-6">
          <div aria-live="polite">
            <p className={muted + " mb-1 text-xs"}>
              Profile {position} of {count} · {mobile ? "Mobile" : "Direct"}
            </p>
            <h2 className="text-lg font-semibold tracking-tight break-all" id="detail-title">
              {label}
            </h2>
          </div>
          <div className="flex items-center gap-1">
            {count > 1 && (
              <>
                <button className="btn px-2" aria-label="Previous profile" onClick={() => step(-1)}>
                  <ChevronLeft size={16} />
                </button>
                <button className="btn px-2" aria-label="Next profile" onClick={() => step(1)}>
                  <ChevronRight size={16} />
                </button>
              </>
            )}
            <button className="btn ml-1 px-2" aria-label="Close profile" onClick={close}>
              <X size={16} />
            </button>
          </div>
        </header>
        <div ref={body} className="space-y-5 overflow-y-auto overscroll-contain px-4 py-4 sm:px-6">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <p className="text-muted dark:text-muted-dark text-xs">
              {draft ? "Local profile · Undeployed" : "Built-in template · Example settings"}
            </p>
            <div className="flex gap-2">
              {draft && (
                <button className="btn" onClick={onEdit}>
                  Edit protocol
                </button>
              )}
              <button className="btn btn-danger" onClick={onDelete}>
                Delete
              </button>
            </div>
          </div>
          {deleteError && (
            <p role="alert" className="text-warn dark:text-warn-dark text-sm">
              {deleteError}
            </p>
          )}
          <section>
            <div className="bg-bg dark:bg-bg-dark flex flex-wrap items-center gap-1.5 rounded-lg p-3 text-xs font-medium">
              <span className={muted}>Client</span>
              {hops.map((hop, i) => (
                <span key={i} className="inline-flex items-center gap-1.5">
                  <ArrowRight className="text-accent" size={13} />
                  {hop}
                </span>
              ))}
            </div>
            <p className={muted + " mt-2 text-xs"}>
              {draft
                ? "Connection settings are saved in this browser only."
                : "Use this template as a starting point for a custom profile."}
            </p>
          </section>
          <section>
            <h3 className="mb-2.5 text-sm font-semibold">Connection settings</h3>
            <dl className="grid grid-cols-2 gap-x-4 gap-y-3">
              {Object.entries(details).map(([k, v]) => (
                <div key={k} className="min-w-0">
                  <dt className={muted + " text-xs"}>{k}</dt>
                  <dd className="mt-0.5 font-mono text-[13px] break-words">{v}</dd>
                </div>
              ))}
            </dl>
          </section>
          <section className="space-y-2">
            <div className="flex items-baseline justify-between gap-2">
              <h3 className="text-sm font-semibold">Template formats</h3>
              <span className="text-right text-xs">
                {draft
                  ? "Unpublished"
                  : template.startsWith("xhttp-")
                    ? "Base64 · Xray"
                    : "Base64 · sing-box · Clash"}
              </span>
            </div>
            <h3 className="text-sm font-semibold">Presets and saved groups</h3>
            <div className="flex flex-wrap gap-1.5">
              {!groups.length && <span className={muted + " text-xs"}>No saved groups yet.</span>}
              {groups.map((g) => (
                <span className="pill max-w-full break-all" key={g}>
                  {g}
                </span>
              ))}
            </div>
          </section>
        </div>
      </div>
    </dialog>
  );
}
