import snapshot from "./protocolDetails.json";

export type Template = keyof typeof snapshot;
export type CatalogRow = readonly [string, string, number, "Mobile" | "Direct"];
export type ProtocolDraft = {
  id: string;
  label: string;
  template: Template;
  address: string;
  port: number;
  settings: Record<string, string>;
};
export const profileStorage = "zeroone.local-profiles.v1";
export const builtins: readonly (readonly [Template, string, number, "Mobile" | "Direct"])[] = [
  ["ws-tls", "VLESS WS TLS", 8443, "Mobile"],
  ["ws-https", "VLESS WS HTTPS", 443, "Mobile"],
  ["xhttp-auto", "VLESS XHTTP Auto", 443, "Mobile"],
  ["ws-cdn", "VLESS WS CDN", 443, "Mobile"],
  ["ws", "VLESS WS", 443, "Direct"],
  ["hy2", "Hysteria2", 8443, "Direct"],
  ["hy2-bbr", "Hysteria2 BBR", 8449, "Direct"],
  ["tuic", "TUIC v5", 443, "Direct"],
  ["trojan", "Trojan TLS", 8443, "Direct"],
  ["vision", "VLESS Vision", 8444, "Direct"],
  ["grpc", "VLESS gRPC", 8445, "Direct"],
  ["vmess", "VMess WS", 8446, "Direct"],
  ["anytls", "AnyTLS", 8447, "Direct"],
  ["ss2022", "Shadowsocks 2022", 8448, "Direct"],
  ["xhttp-packet", "VLESS XHTTP packet-up", 443, "Direct"],
  ["xhttp-up", "VLESS XHTTP stream-up", 443, "Direct"],
  ["xhttp-one", "VLESS XHTTP stream-one", 443, "Direct"],
];
export const families = [...new Set(builtins.map(([id]) => snapshot[id].protocol))];
export function defaults(template: Template): ProtocolDraft {
  const base = snapshot[template];
  const [, , port] = builtins.find(([id]) => id === template)!;
  return {
    id: "",
    label: "",
    template,
    port,
    address: base.address,
    settings: { ...base.settings },
  };
}

export function routeOf(template: Template) {
  return builtins.find(([id]) => id === template)![3];
}

export const choices: Record<string, string[]> = {
  ALPN: ["Client default", "http/1.1", "h2", "h3"],
  "sing-box fingerprint": ["chrome", "firefox", "safari"],
  "Congestion control": ["bbr", "cubic", "new_reno"],
  "UDP relay": ["native", "quic"],
  "VMess cipher": ["auto", "aes-128-gcm", "chacha20-poly1305"],
  Cipher: ["2022-blake3-aes-256-gcm", "2022-blake3-aes-128-gcm", "2022-blake3-chacha20-poly1305"],
};
function validHost(host: string) {
  if (host.length > 253 || !host) return false;
  if (host.includes(":")) {
    if (!/^[a-f0-9:]+$/i.test(host)) return false;
    try {
      return !!new URL("http://[" + host + "]").hostname;
    } catch {
      return false;
    }
  }
  const parts = host.split(".");
  if (/^[0-9.]+$/.test(host))
    return (
      parts.length === 4 && parts.every((p) => /^(0|[1-9]\d{0,2})$/.test(p) && Number(p) < 256)
    );
  return parts.every((p) => /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/i.test(p));
}

export function validateProfile(p: ProtocolDraft): string {
  if (!p.label.trim() || p.label.length > 56 || p.label.includes("://"))
    return "Enter a profile name up to 56 characters.";
  if (!validHost(p.address))
    return "Enter only a server hostname or IP address, without a URL or port.";
  if (!Number.isInteger(p.port) || p.port < 1 || p.port > 65535)
    return "Port must be between 1 and 65535.";
  const original = snapshot[p.template].settings;
  if (Object.keys(p.settings).length !== Object.keys(original).length)
    return "Review the protocol settings.";
  for (const [key, base] of Object.entries(original)) {
    const value = p.settings[key];
    if (typeof value !== "string" || !value.trim() || value.length > 256)
      return "Check the " + key + " field.";
    if (key === "TLS server name" || key === "HTTP host") {
      if (!validHost(value)) return "Enter a valid " + key + ".";
    } else if (key === "Path") {
      if (!/^\/(?!\/)[^\s?#]*$/.test(value))
        return "Enter a path beginning with / and omit query parameters.";
    } else if (key === "Service") {
      if (!/^[\w.-]+$/.test(value)) return "Use a simple gRPC service name.";
    } else if (key === "Configured rates") {
      if (!/^[1-9]\d{0,5} up \/ [1-9]\d{0,5} down \(Mbps\)$/.test(value))
        return "Use positive whole numbers for both rates.";
    } else if (choices[key] ? !choices[key].includes(value) : base !== value)
      return "Unsupported " + key + " for this template.";
  }
  return "";
}

export function loadProfiles(): ProtocolDraft[] {
  try {
    const rows: unknown = JSON.parse(localStorage.getItem(profileStorage) ?? "[]");
    if (!Array.isArray(rows)) return [];
    const seen = new Set<string>();
    return rows.filter((p: ProtocolDraft) => {
      try {
        if (
          !/^local-[a-f0-9-]{36}$/.test(p.id) ||
          !Object.hasOwn(snapshot, p.template) ||
          seen.has(p.id) ||
          validateProfile(p)
        )
          return false;
        seen.add(p.id);
        return true;
      } catch {
        return false;
      }
    });
  } catch {
    return [];
  }
}
