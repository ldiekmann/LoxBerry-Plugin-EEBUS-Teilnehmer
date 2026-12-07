(() => {
  const panel = document.getElementById("eebus-panel");

  if (!panel) {
    return;
  }

  let observer;

  function fitPanel() {
    observer?.disconnect();

    const documentBody = panel.contentDocument?.body;
    if (!documentBody) {
      return;
    }

    const resize = () => {
      const height = Math.ceil(documentBody.getBoundingClientRect().height);
      if (height > 0) {
        panel.style.height = `${height + 1}px`;
      }
    };

    resize();
    if (typeof ResizeObserver === "function") {
      observer = new ResizeObserver(resize);
      observer.observe(documentBody);
    }
  }

  panel.addEventListener("load", fitPanel);
  fitPanel();
})();
