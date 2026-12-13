import { useEffect, useRef, useState } from "react";
import { X, ArrowRight, Plus, Check } from "lucide-react";
import snapshot from "./protocolDetails.json";
import {
  builtins,
  defaults,
  families,
  choices,
  validateProfile,
  routeOf,
  type Template,
  type ProtocolDraft,
  type CatalogRow,
} from "./protocolDrafts";

type Props = {
  existing?: ProtocolDraft;
  profiles: readonly CatalogRow[];
  close: () => void;
  save: (p: ProtocolDraft, select: boolean) => boolean;
};

const fieldStyle = "flex min-w-0 flex-col gap-1.5 text-xs font-medium";
const readonly = "bg-bg dark:bg-bg-dark rounded-md px-3 py-2 text-sm font-normal";
export default function AddProtocol({ existing, profiles, close, save }: Props) {
  const ref = useRef<HTMLDialogElement>(null);
  const [form, setForm] = useState(() => existing ?? defaults("ws"));
  const [error, setError] = useState("");
  const [addToGroup, setAddToGroup] = useState(true);
  const base = snapshot[form.template];
  const variants = builtins.filter(([id]) => snapshot[id].protocol === base.protocol);
  const mobile = routeOf(form.template) === "Mobile";
  const hops = [base.protocol, base.transport, base.network];
  const rates = form.settings["Configured rates"]?.match(/\d+/g) ?? [];
  useEffect(() => {
    const el = ref.current!;
    el.showModal();
    return () => el.close();
  }, []);
  function template(id: Template) {
    setForm({ ...defaults(id), label: form.label, id: form.id });
    setError("");
  }
  function setting(key: string, value: string) {
    setForm({ ...form, settings: { ...form.settings, [key]: value } });
  }
  function submit(e: React.FormEvent) {
    e.preventDefault();
    const clean = {
      ...form,
      label: form.label.trim(),
      address: form.address.trim(),
    };
    const invalid = validateProfile(clean);
    if (invalid) {
      setError(invalid);
      return;
    }
    if (
      profiles.some(
        ([id, name]) => id !== clean.id && name.toLowerCase() === clean.label.toLowerCase(),
      )
    ) {
      setError("That name is already in the catalog. Choose a different name.");
      return;
    }
    if (
      !save({ ...clean, id: clean.id || "local-" + crypto.randomUUID() }, !existing && addToGroup)
    )
      setError("Unable to save in this browser. Check local storage.");
  }
  return (
    <dialog
      ref={ref}
      aria-labelledby="protocol-title"
      onCancel={(e) => {
        e.preventDefault();
        close();
      }}
      className="bg-panel text-text dark:bg-panel-dark dark:text-text-dark shadow-elev m-auto w-[min(600px,96vw)] max-w-none rounded-xl p-0 backdrop:bg-black/45"
    >
      <form
        onSubmit={submit}
        onInput={() => setError("")}
        className="flex max-h-[91dvh] flex-col"
        autoComplete="off"
      >
        <header className="border-border dark:border-border-dark flex items-center justify-between gap-2 border-b px-4 py-4 sm:px-6">
          <div>
            <h2 className="text-lg font-semibold" id="protocol-title">
              {existing ? "Edit protocol" : "Add protocol"}
            </h2>
            <p className="text-muted dark:text-muted-dark mt-1 text-xs">
              Save a draft in this browser. Live listeners and subscriptions stay unchanged.
            </p>
          </div>
          <button type="button" className="btn px-2" onClick={close} aria-label="Close editor">
            <X size={16} />
          </button>
        </header>
        <div className="space-y-4 overflow-y-auto overscroll-contain px-4 py-4 sm:px-6">
          <label className={fieldStyle}>
            Profile name
            <input
              className="input"
              autoFocus
              required
              maxLength={56}
              value={form.label}
              placeholder={"e.g. " + base.protocol + " Test"}
              onChange={(e) => setForm({ ...form, label: e.currentTarget.value })}
            />
          </label>
          <div className="grid gap-3 sm:grid-cols-2">
            <label className={fieldStyle}>
              Protocol
              <select
                className="input"
                value={base.protocol}
                onChange={(e) =>
                  template(
                    builtins.find(([id]) => snapshot[id].protocol === e.currentTarget.value)![0],
                  )
                }
              >
                {families.map((f) => (
                  <option key={f}>{f}</option>
                ))}
              </select>
            </label>
            <label className={fieldStyle}>
              Profile template
              <select
                className="input"
                value={form.template}
                onChange={(e) => template(e.currentTarget.value as Template)}
              >
                {variants.map(([id, title]) => (
                  <option key={id} value={id}>
                    {title}
                  </option>
                ))}
              </select>
            </label>
          </div>
          <div className="bg-bg dark:bg-bg-dark rounded-lg p-3 text-xs">
            <div className="mb-2 flex flex-wrap items-center gap-1.5 font-semibold">
              <span>{mobile ? "Mobile" : "Direct"}</span>

              <span>· {base.protocol === "Shadowsocks 2022" ? "AEAD" : "TLS"}</span>
            </div>
            <div className="flex flex-wrap items-center gap-1">
              Client
              {hops.map((h, i) => (
                <span key={i} className="flex items-center gap-1">
                  <ArrowRight className="text-accent" size={13} />
                  {h}
                </span>
              ))}
            </div>
          </div>
          <div className="grid grid-cols-[minmax(0,1fr)_105px] gap-3">
            <label className={fieldStyle}>
              Server address
              <input
                className="input"
                required
                maxLength={253}
                value={form.address}
                onChange={(e) => setForm({ ...form, address: e.currentTarget.value })}
              />
            </label>
            <label className={fieldStyle}>
              Port · {base.network}
              <input
                className="input"
                type="number"
                required
                min={1}
                max={65535}
                step={1}
                value={form.port || ""}
                onChange={(e) => setForm({ ...form, port: Number(e.currentTarget.value) })}
              />
            </label>
          </div>
          <div className="grid gap-3 sm:grid-cols-2">
            {Object.entries(form.settings).map(([key, value]) => {
              if (key === "Configured rates")
                return ["Upload", "Download"].map((direction, i) => (
                  <label className={fieldStyle} key={direction}>
                    {direction} · Mbps
                    <input
                      className="input"
                      type="number"
                      required
                      min={1}
                      max={999999}
                      value={Number(rates[i]) || ""}
                      onChange={(e) => {
                        const pair = [...rates];
                        pair[i] = e.currentTarget.value || "0";
                        setting(key, pair[0] + " up / " + pair[1] + " down (Mbps)");
                      }}
                    />
                  </label>
                ));
              return (
                <label key={key} className={fieldStyle}>
                  {key}
                  {choices[key] ? (
                    <select
                      className="input"
                      value={value}
                      onChange={(e) => setting(key, e.currentTarget.value)}
                    >
                      {choices[key].map((v) => (
                        <option key={v}>{v}</option>
                      ))}
                    </select>
                  ) : ["TLS server name", "HTTP host", "Service", "Path"].includes(key) ? (
                    <input
                      className="input"
                      required
                      maxLength={256}
                      value={value}
                      onChange={(e) => setting(key, e.currentTarget.value)}
                    />
                  ) : (
                    <span className={readonly}>{value}</span>
                  )}
                </label>
              );
            })}
          </div>
          {!existing && (
            <label className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                className="accent-accent h-4 w-4"
                checked={addToGroup}
                onChange={(e) => setAddToGroup(e.currentTarget.checked)}
              />
              Select in the current group draft
            </label>
          )}
        </div>
        <footer className="border-border dark:border-border-dark border-t px-4 py-3 sm:px-6">
          {error && (
            <p role="alert" className="text-bad dark:text-bad-dark mb-2 text-sm">
              {error}
            </p>
          )}
          <div className="flex items-center justify-end gap-2">
            <button type="button" className="btn" onClick={close}>
              Cancel
            </button>
            <button type="submit" className="btn btn-primary">
              {existing ? <Check size={14} /> : <Plus size={14} />}
              {existing ? "Save changes" : "Save protocol"}
            </button>
          </div>
        </footer>
      </form>
    </dialog>
  );
}
