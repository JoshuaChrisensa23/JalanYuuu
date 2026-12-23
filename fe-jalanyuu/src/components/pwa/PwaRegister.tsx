"use client";

import { useEffect, useState } from "react";
import { IconDownload, IconX } from "@tabler/icons-react";

interface BeforeInstallPromptEvent extends Event {
  prompt: () => Promise<void>;
  userChoice: Promise<{ outcome: "accepted" | "dismissed" }>;
}

export function PwaRegister() {
  const [installPrompt, setInstallPrompt] =
    useState<BeforeInstallPromptEvent | null>(null);
  const [dismissed, setDismissed] = useState(false);

  useEffect(() => {
    if ("serviceWorker" in navigator) {
      if (process.env.NODE_ENV === "production") {
        navigator.serviceWorker
          .register("/sw.js", { scope: "/" })
          .catch(() => {});
      } else {
        navigator.serviceWorker.getRegistrations().then((regs) => {
          regs.forEach((reg) => reg.unregister());
        });
        if ("caches" in window) {
          caches.keys().then((keys) => {
            keys
              .filter((k) => k.startsWith("jalanyuuu-pwa"))
              .forEach((k) => caches.delete(k));
          });
        }
      }
    }

    const onBeforeInstall = (e: Event) => {
      e.preventDefault();
      setInstallPrompt(e as BeforeInstallPromptEvent);
    };

    window.addEventListener("beforeinstallprompt", onBeforeInstall);
    return () =>
      window.removeEventListener("beforeinstallprompt", onBeforeInstall);
  }, []);

  if (!installPrompt || dismissed) return null;

  const handleInstall = async () => {
    await installPrompt.prompt();
    const { outcome } = await installPrompt.userChoice;
    if (outcome === "accepted") {
      setInstallPrompt(null);
    } else {
      setDismissed(true);
    }
  };

  return (
    <div className="fixed bottom-20 left-4 md:bottom-16 md:left-4 z-50 flex items-center gap-3 rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-surface)]/95 px-4 py-2.5 shadow-xl backdrop-blur-md">
      <button
        type="button"
        onClick={handleInstall}
        className="inline-flex items-center gap-1.5 rounded-xl bg-[#F75726] px-3 py-1.5 text-xs font-bold text-white cursor-pointer"
      >
        <IconDownload size={15} />
        Install JalanYuuu
      </button>
      <button
        type="button"
        aria-label="Tutup banner install"
        onClick={() => setDismissed(true)}
        className="rounded-lg p-1 text-[var(--text-secondary)] hover:bg-[var(--bg-elevated)] cursor-pointer"
      >
        <IconX size={15} />
      </button>
    </div>
  );
}
