import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "../api";
import { subscribeBackendEvents } from "../services/bridge";
import { pushToast } from "../toastBus";
import type {
  CreateInstanceInput,
  DeleteInstanceInput,
  DuplicateInstanceInput,
  GameInstance,
  InstallProfileVersionInput,
  InstallProgressInfo,
  InstanceIntegrityReport,
  SharedStoragePaths,
  UpdateInstanceInput,
} from "../types";

function upsertInst(list: GameInstance[], nextItem: GameInstance): GameInstance[] {
  const idx = list.findIndex((x) => x.id === nextItem.id);
  if (idx >= 0) {
    const cp = list.slice();
    cp[idx] = nextItem;
    return cp;
  }
  return [nextItem, ...list];
}

function updateInstallProgress(
  current: Record<string, InstallProgressInfo>,
  id: string,
  progress: InstallProgressInfo | null,
): Record<string, InstallProgressInfo> {
  if (progress) return { ...current, [id]: progress };
  if (!(id in current)) return current;
  const next = { ...current };
  delete next[id];
  return next;
}

export function useInstances() {
  const [instances, setInstances] = useState<GameInstance[]>([]);
  const [paths, setPaths] = useState<SharedStoragePaths | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [activeInstallsById, setActiveInstallsById] = useState<Record<string, InstallProgressInfo>>({});
  const installRevisions = useRef(new Map<string, symbol>());

  const syncInstall = useCallback(async (id: string) => {
    const revision = Symbol();
    installRevisions.current.set(id, revision);
    const progress = await api.getActiveProfileInstall(id);
    setActiveInstallsById((current) => installRevisions.current.get(id) === revision
      ? updateInstallProgress(current, id, progress)
      : current);
    return progress;
  }, []);

  const refresh = useCallback(async () => {
    try {
      const snap = await api.getInstances();
      setInstances(snap.instances || []);
      if (snap.paths) setPaths(snap.paths);
      setLoadError("");
    } catch (err) {
      setLoadError(err instanceof Error ? err.message : "Не удалось загрузить игровые профили");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  const activeInstallIDs = Object.keys(activeInstallsById).sort().join(",");
  useEffect(() => {
    if (!activeInstallIDs) return;
    let stopped = false;
    let timer: number | undefined;
    const poll = async () => {
      const ids = activeInstallIDs.split(",");
      const results = await Promise.allSettled(ids.map(syncInstall));
      if (stopped) return;
      if (results.some((result) => result.status === "fulfilled" && !result.value)) void refresh();
      timer = window.setTimeout(() => void poll(), 1500);
    };
    timer = window.setTimeout(() => void poll(), 1000);
    return () => { stopped = true; window.clearTimeout(timer); };
  }, [activeInstallIDs, refresh, syncInstall]);

  useEffect(() => {
    return subscribeBackendEvents((ev) => {
      if (
        (ev.name === "instance.created" || ev.name === "instance.updated" || ev.name === "instance.status") &&
        ev.payload &&
        typeof ev.payload === "object" &&
        "id" in ev.payload
      ) {
        setInstances((prev) => upsertInst(prev, ev.payload as GameInstance));
      } else if (ev.name === "instance.deleted" && ev.payload && typeof ev.payload === "object") {
        const rec = ev.payload as { id?: string };
        if (rec.id) {
          const id = rec.id;
          installRevisions.current.delete(id);
          setActiveInstallsById((current) => updateInstallProgress(current, id, null));
          setInstances((prev) => prev.filter((x) => x.id !== id));
        }
      } else if (ev.name === "install.progress" && ev.payload && typeof ev.payload === "object") {
        const p = ev.payload as InstallProgressInfo;
        if (p.instance_id) {
          const id = p.instance_id;
          installRevisions.current.delete(id);
          setActiveInstallsById((current) => updateInstallProgress(current, id, p));
        }
      } else if (
        (ev.name === "install.completed" || ev.name === "install.error" || ev.name === "install.cancelled")
        && ev.payload && typeof ev.payload === "object"
      ) {
        const p = ev.payload as InstallProgressInfo;
        if (p.instance_id) {
          const id = p.instance_id;
          installRevisions.current.delete(id);
          setActiveInstallsById((current) => updateInstallProgress(current, id, null));
          if (ev.name === "install.error" && p.error) {
            pushToast(`Подготовка профиля: ${p.error}`, "err");
          } else if (ev.name === "install.cancelled") {
            pushToast("Установка Minecraft отменена", "info");
          }
          void api
            .getInstance(id)
            .then((updated) => {
              setInstances((prev) => upsertInst(prev, updated));
            })
            .catch(() => void refresh());
        }
      } else if (ev.name === "versions.updated" && ev.payload && typeof ev.payload === "object") {
        const rec = ev.payload as { instance_id?: string };
        if (rec.instance_id) {
          void api
            .getInstance(rec.instance_id)
            .then((updated) => {
              setInstances((prev) => upsertInst(prev, updated));
            })
            .catch(() => void refresh());
        }
      }
    });
  }, [refresh]);

  const create = useCallback(async (req: CreateInstanceInput): Promise<GameInstance> => {
    const created = await api.createInstance(req);
    setInstances((prev) => prev.some((item) => item.id === created.id) ? prev : upsertInst(prev, created));
    if (created.mc_version && created.instance_type !== "empty") {
      void syncInstall(created.id).catch(() => {});
    }
    pushToast(`Создан профиль «${created.name}»`, "ok");
    return created;
  }, [syncInstall]);

  const startInstall = useCallback(async (req: InstallProfileVersionInput): Promise<void> => {
    await api.installProfileVersion(req);
    void syncInstall(req.instance_id).catch(() => {});
  }, [syncInstall]);

  const update = useCallback(async (req: UpdateInstanceInput): Promise<GameInstance> => {
    const updated = await api.updateInstance(req);
    setInstances((prev) => upsertInst(prev, updated));
    pushToast(`Профиль «${updated.name}» сохранён`, "ok");
    return updated;
  }, []);

  const duplicate = useCallback(async (req: DuplicateInstanceInput): Promise<GameInstance> => {
    const dup = await api.duplicateInstance(req);
    setInstances((prev) => upsertInst(prev, dup));
    pushToast(`Создана независимая копия «${dup.name}»`, "ok");
    return dup;
  }, []);

  const remove = useCallback(async (req: DeleteInstanceInput): Promise<void> => {
    await api.deleteInstance(req);
    setInstances((prev) => prev.filter((x) => x.id !== req.id));
    pushToast(req.delete_files ? "Профиль и его файлы удалены" : "Запись профиля удалена (файлы сохранены)", "info");
  }, []);

  const verify = useCallback(async (id: string): Promise<InstanceIntegrityReport> => {
    const rep = await api.verifyInstance(id);
    const updated = await api.getInstance(id).catch(() => null);
    if (updated) setInstances((prev) => upsertInst(prev, updated));
    return rep;
  }, []);

  const repair = useCallback(async (id: string): Promise<InstanceIntegrityReport> => {
    const rep = await api.repairInstance(id);
    const updated = await api.getInstance(id).catch(() => null);
    if (updated) setInstances((prev) => upsertInst(prev, updated));
    pushToast("Структура директорий и instance.json проверены и восстановлены", "ok");
    return rep;
  }, []);

  return {
    instances,
    paths,
    loading,
    loadError,
    activeInstallsById,
    refresh,
    create,
    startInstall,
    update,
    duplicate,
    remove,
    verify,
    repair,
  };
}
