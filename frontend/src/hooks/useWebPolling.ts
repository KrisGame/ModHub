import { useEffect, useRef } from "react";
import { isWailsDesktop } from "../services/bridge";

/** Poll snapshots in a visible browser tab, waiting for each request to finish. */
export function useWebPolling(refresh: () => Promise<void>, delayMs: number, enabled = true) {
  const refreshRef = useRef(refresh);
  refreshRef.current = refresh;

  useEffect(() => {
    if (!enabled || isWailsDesktop()) return;
    let stopped = false;
    let inFlight = false;
    let timer: number | undefined;

    async function poll() {
      window.clearTimeout(timer);
      if (stopped || inFlight || document.hidden) return;
      inFlight = true;
      try {
        await refreshRef.current();
      } catch {
        // The next poll can recover from a transient request error.
      } finally {
        inFlight = false;
        schedule();
      }
    }

    function schedule() {
      if (!stopped && !document.hidden) timer = window.setTimeout(poll, delayMs);
    }

    document.addEventListener("visibilitychange", poll);
    schedule();
    return () => {
      stopped = true;
      window.clearTimeout(timer);
      document.removeEventListener("visibilitychange", poll);
    };
  }, [delayMs, enabled]);
}
