// The copy button of the code blocks that src/lib/highlight.mjs writes with
// the colors of transit (D9). It works as the button of Expressive Code,
// which has its own script for the other code blocks. One listener on the
// document serves every button.

export {};

document.addEventListener("click", async (e) => {
  const button = e.target instanceof Element ? e.target.closest(".usql-code__copy button") : null;
  const figure = button?.closest(".usql-code");
  const code = figure?.querySelector(".usql-code__pre code");
  const feedback = figure?.querySelector(".usql-code__feedback");
  if (!code || !(feedback instanceof HTMLElement)) return;
  try {
    await navigator.clipboard.writeText(code.textContent ?? "");
    feedback.textContent = "Copied!";
  } catch {
    // The browser does not allow the clipboard, as on a page served over
    // plain HTTP. The code is selected for the reader to copy.
    const range = document.createRange();
    range.selectNodeContents(code);
    getSelection()?.removeAllRanges();
    getSelection()?.addRange(range);
    feedback.textContent = "Press Ctrl+C to copy";
  }
  feedback.classList.add("usql-code__feedback--show");
  setTimeout(() => feedback.classList.remove("usql-code__feedback--show"), 1500);
});
