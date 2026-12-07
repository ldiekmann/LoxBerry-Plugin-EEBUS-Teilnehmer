(() => {
  const button = document.getElementById("status-refresh");
  const updated = document.getElementById("status-updated");
  const feedback = document.getElementById("status-error");
  const regions = [...document.querySelectorAll("[data-status]")];
  const lastFragments = new Map(regions.map((region) => [region.dataset.status, region.innerHTML]));
  const statusURL = new URL("?view=status", window.location.href);
  let interval;
  let request;

  async function refresh() {
    if (document.hidden || request) return;

    const controller = new AbortController();
    request = controller;
    button.setAttribute("aria-disabled", "true");
    let timedOut = false;
    const timeout = window.setTimeout(() => {
      timedOut = true;
      controller.abort();
    }, 7500);

    try {
      const response = await fetch(statusURL, {
        credentials: "same-origin",
        cache: "no-store",
        redirect: "error",
        signal: controller.signal,
        headers: { Accept: "application/json" },
      });
      if (response.status === 401 || response.status === 403) {
        throw new Error("Statusabruf fehlgeschlagen. Die LoxBerry-Anmeldung ist erforderlich.");
      }
      if (!response.ok || !response.headers.get("Content-Type")?.startsWith("application/json")) {
        throw new Error("Der Statusdienst ist derzeit nicht erreichbar.");
      }
      const { sampled, csrf, fragments } = await response.json();
      const timestamp = new Date(sampled);
      if (typeof sampled !== "string" || Number.isNaN(timestamp.getTime()) || typeof csrf !== "string" ||
          !csrf || !fragments || !regions.every((region) => typeof fragments[region.dataset.status] === "string")) {
        throw new Error("Der Statusdienst hat ungültige Daten geliefert.");
      }
      if (document.hidden || controller.signal.aborted) return;
      for (const region of regions) {
        const name = region.dataset.status;
        const html = fragments[name];
        if (lastFragments.get(name) !== html) {
          region.innerHTML = html;
          lastFragments.set(name, html);
        }
      }
      // A restarted service issues a new CSRF token. Keep all editable fields intact.
      for (const token of document.querySelectorAll('input[type="hidden"][name="csrf"]')) {
        token.value = csrf;
      }
      updated.dateTime = timestamp.toISOString();
      updated.textContent = timestamp.toLocaleString("de-DE", { dateStyle: "short", timeStyle: "medium" });
      feedback.hidden = true;
      feedback.textContent = "";
    } catch (error) {
      if (document.hidden || (controller.signal.aborted && !timedOut)) return;
      const message = timedOut ? "Zeitlimit für den Statusabruf erreicht." :
        error instanceof TypeError || error instanceof SyntaxError ?
          "Der Statusabruf ist fehlgeschlagen." : error.message;
      feedback.textContent = message + " Die zuletzt geladenen Werte bleiben sichtbar.";
      feedback.hidden = false;
    } finally {
      window.clearTimeout(timeout);
      request = undefined;
      button.removeAttribute("aria-disabled");
    }
  }

  function updateSchedule() {
    window.clearInterval(interval);
    if (document.hidden) {
      request?.abort();
      return;
    }
    interval = window.setInterval(refresh, 5000);
  }

  button.addEventListener("click", refresh);
  document.addEventListener("visibilitychange", () => {
    updateSchedule();
    if (!document.hidden) refresh();
  });
  updateSchedule();
})();
