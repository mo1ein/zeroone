import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { Router } from "wouter";
import App from "./App";
import "./index.css";
import type { Me } from "./api/auth";

declare global {
  interface Window {
    panelReady: Promise<Me>;
  }
}

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 5_000,
      refetchOnWindowFocus: false,
      retry: 1,
    },
  },
});

const basename = (() => {
  const path = window.location.pathname;
  if (path.startsWith("/monitor-go/")) return "/monitor-go";
  if (path.startsWith("/monitor/")) return "/monitor";
  return "/";
})();

window.panelReady.then((me) => {
  queryClient.setQueryData(["me"], me);
  createRoot(document.getElementById("app")!).render(
    <StrictMode>
      <QueryClientProvider client={queryClient}>
        <Router base={basename === "/" ? "" : basename}>
          <App />
        </Router>
      </QueryClientProvider>
    </StrictMode>,
  );
});
