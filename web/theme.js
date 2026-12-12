"use strict";

(() => {
  const systemTheme = window.matchMedia("(prefers-color-scheme: dark)");
  const preferenceKey = "palbox-color-theme";
  let preference;
  try {
    const stored = localStorage.getItem(preferenceKey);
    if (stored === "dark" || stored === "light") preference = stored;
  } catch {
    // Use the current system theme if preferences are unavailable.
  }

  function applyTheme() {
    const theme = preference || (systemTheme.matches ? "dark" : "light");
    document.documentElement.dataset.theme = theme;
    document.getElementById("theme-toggle")?.setAttribute("aria-pressed", String(theme === "dark"));
    if (theme === "dark") window.runtime?.WindowSetDarkTheme?.();
    else window.runtime?.WindowSetLightTheme?.();
  }

  applyTheme();
  systemTheme.addEventListener("change", () => { if (!preference) applyTheme(); });
  window.addEventListener("DOMContentLoaded", () => {
    applyTheme();
    document.getElementById("theme-toggle").addEventListener("click", () => {
      preference = document.documentElement.dataset.theme === "dark" ? "light" : "dark";
      try { localStorage.setItem(preferenceKey, preference); } catch { /* Keep the choice for this session. */ }
      applyTheme();
    });
  });
})();
