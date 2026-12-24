import { useEffect, useRef } from "react";

// Keep the next read behind the previous one, even on a slow mobile link.
export function useVisibleRefresh(
  read: () => Promise<void>,
  delay = 4000,
  key = "",
) {
  const latest = useRef(read);
  latest.current = read;
  useEffect(() => {
    let stopped = false;
    let pending = false;
    let timer: number;
    async function refresh() {
      if (stopped || pending || document.hidden) return;
      clearTimeout(timer);
      pending = true;
      try {
        await latest.current();
      } finally {
        pending = false;
        if (!stopped) timer = window.setTimeout(refresh, delay);
      }
    }
    void refresh();
    document.addEventListener("visibilitychange", refresh);
    return () => {
      stopped = true;
      clearTimeout(timer);
      document.removeEventListener("visibilitychange", refresh);
    };
  }, [delay, key]);
}
