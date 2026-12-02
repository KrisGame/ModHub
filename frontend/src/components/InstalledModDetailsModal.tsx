import React, { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import { useOverlayTransition } from "../hooks";
import { useModalFocus } from "../hooks/useModalFocus";
import { CloseIcon } from "../icons";
import type { InstalledModRef } from "../types";
import { formatBytes } from "../utils";
import { InstalledModIcon, installedModTitle } from "./InstalledModIcon";

interface InstalledModDetailsModalProps {
  mod: InstalledModRef | null;
  onClose: () => void;
}

export const InstalledModDetailsModal: React.FC<InstalledModDetailsModalProps> = ({ mod, onClose }) => {
  const { mounted, shown } = useOverlayTransition(Boolean(mod), 220);
  const [visibleMod, setVisibleMod] = useState(mod);
  const dialogRef = useModalFocus(Boolean(mod) && mounted, onClose);

  useEffect(() => {
    if (mod) setVisibleMod(mod);
  }, [mod]);

  const item = mod || visibleMod;
  if (!mounted || !item) return null;

  const title = installedModTitle(item);
  const filenameTitle = item.filename.replace(/\.jar(?:\.disabled)?$/i, "");

  return createPortal(
    <div
      className={`modal-backdrop overlay-animated${shown ? " is-open" : ""}`}
      aria-hidden={!shown}
      onClick={onClose}
    >
      <section
        ref={dialogRef}
        className="modal-window modal-md mh-installed-mod-dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby="installed-mod-dialog-title"
        tabIndex={-1}
        onClick={(event) => event.stopPropagation()}
      >
        <header className="modal-header">
          <div className="mh-installed-mod-dialog-heading">
            <InstalledModIcon mod={item} large />
            <div className="mh-installed-mod-dialog-title">
              <h2 className="modal-title" id="installed-mod-dialog-title">{title}</h2>
              <p className="modal-subtitle" title={item.filename}>{item.filename}</p>
            </div>
          </div>
          <button type="button" className="icon-close" aria-label="Закрыть" onClick={onClose}>
            <CloseIcon size={15} />
          </button>
        </header>

        <div className="modal-body mh-installed-mod-dialog-body">
          <div className="mh-installed-mod-dialog-badges">
            {item.recognized && <span className="mh-installed-mod-detail-badge is-known">Данные прочитаны из JAR</span>}
            <span className={`mh-installed-mod-detail-badge${item.enabled ? " is-enabled" : " is-disabled"}`}>
              {item.enabled ? "Включён в профиле" : "Отключён в профиле"}
            </span>
          </div>
          {!item.recognized && (
            <p className="mh-installed-mod-description is-empty">Не удалось прочитать описание мода из JAR. Показано имя файла.</p>
          )}
          {item.description?.trim() ? (
            <p className="mh-installed-mod-description">{item.description.trim()}</p>
          ) : item.recognized ? (
            <p className="mh-installed-mod-description is-empty">В JAR-файле нет описания этого мода.</p>
          ) : null}

          <dl className="mh-installed-mod-detail-grid">
            <div>
              <dt>Версия мода</dt>
              <dd>{item.version?.trim() || "Не указана"}</dd>
            </div>
            <div>
              <dt>Размер файла</dt>
              <dd>{formatBytes(item.size)}</dd>
            </div>
            <div className="is-wide">
              <dt>Авторы</dt>
              <dd>{item.authors?.length ? item.authors.join(", ") : "Не указаны"}</dd>
            </div>
            <div className="is-wide">
              <dt>Файл профиля</dt>
              <dd className="mono-num" title={item.filename}>{filenameTitle}</dd>
            </div>
          </dl>
        </div>

        <footer className="modal-footer">
          <button type="button" className="btn btn-primary btn-sm" onClick={onClose}>Закрыть</button>
        </footer>
      </section>
    </div>,
    document.body,
  );
};
