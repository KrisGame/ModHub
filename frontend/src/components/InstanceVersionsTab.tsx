import React, { useEffect, useState } from "react";
import { api } from "../api";
import type { GameInstance, InstalledProfileVersion, InstallProfileVersionInput } from "../types";
import { formatLoaderName } from "../utils";
import { InstallVersionWizard } from "./InstallVersionWizard";

interface InstanceVersionsTabProps {
  instance: GameInstance;
  installing: boolean;
  running: boolean;
  onStartInstall: (req: InstallProfileVersionInput) => Promise<void>;
  onRefresh: () => Promise<void>;
  onOpenJavaSettings: () => void;
  onToast: (text: string, kind?: "info" | "ok" | "err") => void;
}

export function InstanceVersionsTab({
  instance, installing, running, onStartInstall, onRefresh, onOpenJavaSettings, onToast,
}: InstanceVersionsTabProps) {
  const [versions, setVersions] = useState<InstalledProfileVersion[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [actionError, setActionError] = useState("");
  const [busy, setBusy] = useState(false);
  const [showInstaller, setShowInstaller] = useState(false);
  const [revision, setRevision] = useState(0);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setLoadError("");
    api.listProfileInstalledVersions(instance.id)
      .then((result) => {
        if (active) setVersions(result);
      })
      .catch((error: unknown) => {
        if (active) setLoadError(error instanceof Error ? error.message : String(error));
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => { active = false; };
  }, [instance.id, installing, revision]);

  const unavailable = installing || running || busy;

  const manageVersion = async (version: InstalledProfileVersion, action: "activate" | "verify") => {
    setBusy(true);
    setActionError("");
    try {
      if (action === "activate") {
        await api.activateProfileVersion(instance.id, version.id, true);
        onToast(`Выбрана версия ${version.version_id}`, "ok");
        await onRefresh();
      } else {
        const report = await api.verifyProfileVersion(instance.id, version.id);
        if (report.valid) {
          onToast("Файлы игры и загрузчика проверены", "ok");
        } else {
          setActionError(report.errors?.[0] || "Обнаружены отсутствующие или повреждённые файлы.");
        }
      }
      setRevision((value) => value + 1);
    } catch (error) {
      setActionError(error instanceof Error ? error.message : String(error));
    } finally {
      setBusy(false);
    }
  };

  return (
    <section className="mh-panel">
      <div className="mh-panel-head">
        <h2>Версия и загрузчик</h2>
        <button type="button" className="btn btn-primary btn-xs" disabled={unavailable} onClick={() => setShowInstaller(true)}>
          Установить или переустановить
        </button>
      </div>
      {running && <p className="help-text">Закройте игру, чтобы установить или переключить версию.</p>}
      {actionError && <p className="inline-status is-err" role="alert">{actionError}</p>}
      {loadError ? (
        <div role="alert">
          <p>Не удалось загрузить список версий. {loadError}</p>
          <button type="button" className="btn btn-secondary btn-xs" onClick={() => setRevision((value) => value + 1)}>Повторить</button>
        </div>
      ) : loading ? (
        <p role="status">Загрузка списка установленных версий…</p>
      ) : versions.length ? (
        <div className="mh-dl-list">
          {versions.map((version) => (
            <article key={version.id} className="mh-dl-row">
              <div className="mh-dl-row-top">
                <div className="mh-dl-row-main">
                  <strong>Minecraft {version.mc_version}</strong>
                  <div className="mh-dl-meta">
                    <span>{version.install_type === "vanilla" ? "Vanilla" : formatLoaderName(version.install_type)} {version.loader_version}</span>
                    {version.active && <span className="pill pill-installed">Используется</span>}
                    {!version.verified && <span>Требует проверки</span>}
                  </div>
                </div>
                <div style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
                  <button type="button" className="btn btn-ghost btn-xs" disabled={unavailable} onClick={() => void manageVersion(version, "verify")}>Проверить файлы</button>
                  {!version.active && (
                    <button type="button" className="btn btn-secondary btn-xs" disabled={unavailable} onClick={() => void manageVersion(version, "activate")}>Использовать</button>
                  )}
                </div>
              </div>
            </article>
          ))}
        </div>
      ) : (
        <p className="help-text">{instance.status === "ready" && instance.mc_version
          ? `Профиль использует Minecraft ${instance.mc_version}. Установка через мастер добавит версию в этот список.`
          : "Выберите и установите Minecraft и подходящий загрузчик для этого профиля."}</p>
      )}
      <InstallVersionWizard
        open={showInstaller}
        instance={instance}
        onClose={() => setShowInstaller(false)}
        onStartInstall={onStartInstall}
        onOpenJavaSettings={onOpenJavaSettings}
      />
    </section>
  );
}
