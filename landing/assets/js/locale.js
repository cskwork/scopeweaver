/* Runs before the English page is painted, only on the address without a language.
   A visitor who already chose a language gets it back; otherwise the first browser
   language that has an edition decides. Links to a language edition never redirect. */
(() => {
  "use strict";
  const editions = ["en", "ko", "zh-Hans", "zh-Hant", "ja", "es"];
  const match = (tag) => {
    const parts = String(tag).toLowerCase().split("-");
    if (parts[0] === "zh") {
      if (parts.includes("hans")) return "zh-Hans";
      const traditional = ["hant", "tw", "hk", "mo"].some((part) => parts.includes(part));
      return traditional ? "zh-Hant" : "zh-Hans";
    }
    return editions.find((edition) => edition === parts[0]);
  };

  let saved = null;
  try {
    saved = localStorage.getItem("scopeweaver-language");
  } catch {
    /* Storage is blocked: fall back to the browser languages. */
  }
  const wanted = editions.includes(saved)
    ? saved
    : (navigator.languages || [navigator.language]).map(match).find(Boolean);
  if (wanted && wanted !== "en") {
    location.replace(`${wanted}/${location.search}${location.hash}`);
  }
})();
