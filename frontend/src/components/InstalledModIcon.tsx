import React, { useEffect, useState } from "react";
import type { InstalledModRef } from "../types";

export function installedModTitle(mod: InstalledModRef): string {
  if (mod.recognized && mod.name?.trim()) return mod.name.trim();
  return mod.filename.replace(/\.jar(?:\.disabled)?$/i, "");
}

function safeIconDataURL(value?: string): string {
  return value && /^data:image\/(?:png|jpeg|gif|webp);base64,/i.test(value) ? value : "";
}

function initialsFor(name: string): string {
  return name.trim().split(/[\s._-]+/).filter(Boolean).slice(0, 2).map((part) => part[0]).join("").toLocaleUpperCase();
}

interface InstalledModIconProps {
  mod: InstalledModRef;
  large?: boolean;
}

export const InstalledModIcon: React.FC<InstalledModIconProps> = ({ mod, large = false }) => {
  const source = safeIconDataURL(mod.icon_data_url);
  const [imageFailed, setImageFailed] = useState(false);
  useEffect(() => setImageFailed(false), [source]);

  return (
    <span className={`mh-installed-mod-icon${large ? " is-large" : ""}${mod.enabled ? "" : " is-disabled"}`} aria-hidden="true">
      {source && !imageFailed ? (
        <img src={source} alt="" draggable={false} onError={() => setImageFailed(true)} />
      ) : mod.recognized ? (
        <span className="mh-installed-mod-monogram">{initialsFor(installedModTitle(mod)) || "M"}</span>
      ) : (
        <svg viewBox="0 0 32 32" fill="none">
          <path d="m16 3 12 6.7v12.6L16 29 4 22.3V9.7L16 3Z" fill="currentColor" fillOpacity=".12" stroke="currentColor" strokeWidth="1.7" strokeLinejoin="round" />
          <path d="M16 3v13m0 0 12-6.3M16 16 4 9.7m12 6.3v13" stroke="currentColor" strokeWidth="1.55" strokeLinejoin="round" />
          <rect x="11.5" y="10.8" width="9" height="10.5" rx="1" fill="currentColor" fillOpacity=".19" stroke="currentColor" strokeWidth="1.4" />
          <path d="M14 13.5h4m-4 3h4m-4 3h2" stroke="currentColor" strokeWidth="1.35" strokeLinecap="round" />
        </svg>
      )}
    </span>
  );
};
