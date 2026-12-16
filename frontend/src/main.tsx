import "@fontsource-variable/inter";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./styles/index.css";
import { ErrorBoundary } from "./components/boundary/ErrorBoundary";
import { ToastProvider } from "./components/boundary/ToastProvider";
import { App } from "./App";

const rootElement = document.getElementById("root");
if (!rootElement) {
  throw new Error("Elemen #root tidak ditemukan pada dokumen HTML.");
}

createRoot(rootElement).render(
  <StrictMode>
    <ErrorBoundary fallbackTitle="Terjadi Kesalahan Aplikasi Sekura">
      <ToastProvider>
        <App />
      </ToastProvider>
    </ErrorBoundary>
  </StrictMode>,
);
