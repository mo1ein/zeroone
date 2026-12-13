import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig({
  resolve: {
    alias: [
      { find: /^react-dom(\/.*)?$/, replacement: "preact/compat$1" },
      { find: /^react$/, replacement: "preact/compat" },
      { find: "react/jsx-runtime", replacement: "preact/jsx-runtime" },
    ],
  },
  plugins: [
    react(),
    {
      name: "inline-panel-styles",
      apply: "build",
      transformIndexHtml: {
        order: "post",
        handler(html, ctx) {
          html = html
            .replace(/<link rel="modulepreload"[^>]+>/g, "")
            .replace(
              /<script type="module"[^>]*src="(\/assets\/[^"]+.js)"><\/script>/,
              (_, src) =>
                '<script>document.addEventListener("DOMContentLoaded", () => window.panelReady.then(() => import(' +
                JSON.stringify(src) +
                ')).catch(() => document.getElementById("retry").hidden=false))<\/script>',
            );
          return html.replace(/<link rel="stylesheet"[^>]*href="\/([^"]+)"[^>]*>/g, (tag, name) => {
            const css = ctx.bundle?.[name];
            return css?.type === "asset" ? "<style>" + css.source + "</style>" : tag;
          });
        },
      },
    },
  ],
  server: {
    proxy: {
      "/api": "http://127.0.0.1:8091",
    },
  },
  build: {
    outDir: "dist",
    sourcemap: false,
  },
});
