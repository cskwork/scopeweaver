// Static landing regression: no application server, database, or external service required.
import assert from "node:assert/strict";
import fs from "node:fs";
import { createServer } from "node:http";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const landing = path.join(root, "landing");
const locales = JSON.parse(fs.readFileSync(path.join(root, "locale/definitions.json"))).locales;
const out = path.resolve(process.env.E2E_OUT || path.join(root, "e2e/e2e-results"), "landing-locales");
fs.mkdirSync(out, { recursive: true });
const copied = { en: "Copied", ko: "복사됨", "zh-Hans": "已复制", "zh-Hant": "已複製", ja: "コピーしました", es: "Copiado" };
const contentTypes = {
  ".html": "text/html; charset=utf-8", ".css": "text/css", ".js": "text/javascript",
  ".svg": "image/svg+xml", ".png": "image/png", ".jpg": "image/jpeg", ".webp": "image/webp", ".woff2": "font/woff2",
};
const mount = "/scopeweaver/";
const server = createServer((req, res) => {
  try {
    const pathname = decodeURIComponent(new URL(req.url, "http://localhost").pathname);
    assert.ok(pathname.startsWith(mount));
    let file = path.resolve(landing, pathname.slice(mount.length));
    assert.ok(file === landing || file.startsWith(landing + path.sep));
    if (fs.statSync(file).isDirectory()) file = path.join(file, "index.html");
    const body = fs.readFileSync(file);
    res.writeHead(200, { "Content-Type": contentTypes[path.extname(file)] || "application/octet-stream" });
    res.end(body);
  } catch {
    res.writeHead(404);
    res.end("Not found");
  }
});
// The console's own wording for one message key. English and Korean share a file, English first.
function consoleText(id, key) {
  const file = { en: "interface", ko: "interface", "zh-Hans": "zh-hans", "zh-Hant": "zh-hant" }[id] || id;
  const source = fs.readFileSync(path.join(root, "web/src/i18n/messages", `${file}.ts`), "utf8");
  return [...source.matchAll(new RegExp(`"?${key}"?:\\s*"([^"]+)"`, "g"))][id === "ko" ? 1 : 0][1];
}
const results = [];
let browser;
let englishCommand;
try {
  await new Promise((resolve, reject) => { server.once("error", reject); server.listen(0, "127.0.0.1", resolve); });
  const base = `http://127.0.0.1:${server.address().port}${mount}`;
  browser = await chromium.launch();
  for (const [index, { id }] of locales.entries()) for (const width of [1440, 390]) {
    const context = await browser.newContext({ viewport: { width, height: 900 } });
    await context.addInitScript(() => Object.defineProperty(navigator, "clipboard", {
      configurable: true, value: { writeText: async text => { window.__copiedText = text; } },
    }));
    const page = await context.newPage();
    const errors = [];
    page.on("pageerror", error => errors.push(error.message));
    page.on("response", response => { if (response.status() >= 400) errors.push(`${response.status()} ${response.url()}`); });
    const url = base + (id === "en" ? "" : `${id}/`);
    try {
      await page.goto(url, { waitUntil: "networkidle" });
      assert.equal(await page.locator("html").getAttribute("lang"), id);
      await checkOverflow();
      const broken = await page.locator("img:visible").evaluateAll(images => images.filter(image => {
        const rect = image.getBoundingClientRect();
        return rect.top < innerHeight && rect.bottom > 0 && (!image.complete || image.naturalWidth === 0);
      }).map(image => image.src));
      assert.deepEqual(broken, []);
      await page.screenshot({ path: path.join(out, `${id}-${width}-hero.png`) });

      const menu = page.locator(".language-menu"), summary = menu.locator("summary");
      await summary.click();
      assert.notEqual(await menu.getAttribute("open"), null);
      const names = await menu.locator(".language-options > *").allTextContents();
      assert.deepEqual(names.map(text => text.trim()).sort(), locales.map(locale => locale.nativeName).sort());
      await checkOverflow();
      const geometry = await menu.evaluate(element => {
        const panel = element.querySelector(".language-options").getBoundingClientRect();
        const trigger = element.querySelector("summary").getBoundingClientRect();
        const options = [...element.querySelectorAll(".language-options > *")].map(option => {
          const rect = option.getBoundingClientRect();
          const hit = document.elementFromPoint(rect.x + rect.width / 2, rect.y + rect.height / 2);
          return { text: option.textContent.trim(), width: rect.width, height: rect.height, hit: hit === option || option.contains(hit) };
        });
        const style = getComputedStyle(element);
        return { overflow: style.overflow, display: style.display, left: panel.left, right: panel.right, top: panel.top,
          bottom: panel.bottom, viewportWidth: innerWidth, viewportHeight: innerHeight,
          triggerWidth: trigger.width, triggerHeight: trigger.height, options };
      });
      assert.ok(geometry.left >= 0 && geometry.right <= width, "language panel must fit the viewport horizontally");
      assert.ok(geometry.top >= 0 && geometry.bottom <= geometry.viewportHeight, "language panel must fit the viewport vertically");
      assert.ok(geometry.triggerWidth >= 44 && geometry.triggerHeight >= 44, "language trigger target must be at least 44px");
      assert.ok(geometry.options.every(option => option.width >= 44 && option.height >= 44), "language option targets must be at least 44px");
      assert.ok(geometry.options.every(option => option.hit), `language options clipped or covered: ${JSON.stringify(geometry)}`);
      await page.screenshot({ path: path.join(out, `${id}-${width}-menu.png`) });
      const next = locales[(index + 1) % locales.length].id;
      await menu.locator(`a[hreflang="${next}"]`).click();
      await checkNavigation(next);

      // The language just chosen would otherwise reopen from the address without a language.
      await page.evaluate(() => localStorage.clear());
      await page.goto(url, { waitUntil: "networkidle" });
      await summary.focus();
      await page.keyboard.press("Enter");
      assert.notEqual(await menu.getAttribute("open"), null, "Enter must open the native disclosure");
      assert.equal(await summary.evaluate(element => element.matches(":focus-visible") && getComputedStyle(element).outlineStyle !== "none"), true);
      const first = menu.locator(".language-options a").first();
      const keyboardTarget = await first.getAttribute("hreflang");
      await page.keyboard.press("Tab");
      assert.equal(await first.evaluate(element => document.activeElement === element), true, "Tab must reach the first language link");
      await page.keyboard.press("Enter");
      await checkNavigation(keyboardTarget);

      await page.evaluate(() => localStorage.clear());
      await page.goto(url, { waitUntil: "networkidle" });
      const button = page.locator('[data-copy-target="#inst-docker"]');
      await button.scrollIntoViewIfNeeded();
      await button.click();
      await page.waitForFunction(() => typeof window.__copiedText === "string");
      const command = await page.evaluate(() => window.__copiedText);
      if (id === "en" && width === 1440) englishCommand = command;
      assert.equal(command, englishCommand);
      assert.ok(command.includes("docker compose up -d --build"));
      assert.equal(await button.getAttribute("aria-label"), copied[id]);

      await checkUnmatched();
      await checkSectionLinks();
      await checkEnlarge();
      assert.deepEqual(errors, []);
      results.push({ locale: id, width, status: "PASS", menu: geometry });
      console.log(`PASS landing ${id} ${width}: native menu click/keyboard, unclipped targets, copy, unmatched commands, section links, enlarge, assets`);

      // Approval records do not cover every command. The site and the README must say so and
      // name the console screen that lists the rest, by the name the console uses for it.
      async function checkUnmatched() {
        const screen = consoleText(id, "m0287");
        const row = page.locator("#control #unmatched");
        assert.ok((await row.innerText()).includes(screen), `#unmatched must name the "${screen}" screen`);
        const readme = fs.readFileSync(path.join(root, id === "en" ? "README.md" : `README.${id}.md`), "utf8");
        for (const name of [screen, consoleText(id, "m1206")]) assert.ok(readme.includes(`**${name}**`), `README must name "${name}"`);
      }
      // Every menu entry must land on its own section, not one or two sections away.
      async function checkSectionLinks() {
        const toggle = page.locator(".nav-toggle");
        const hrefs = await page.locator("#primary-nav a").evaluateAll(links => links.map(link => link.getAttribute("href")));
        for (const href of hrefs) {
          await page.evaluate(() => scrollTo({ top: 0, behavior: "instant" }));
          await page.waitForTimeout(250);
          if (await toggle.isVisible()) await toggle.click();
          await page.locator(`#primary-nav a[href="${href}"]`).click();
          // Smooth scrolling has settled when the section is still in place a moment later.
          const landed = () => page.locator(href).evaluate(element => {
            const { top } = element.getBoundingClientRect();
            const atEnd = scrollY + innerHeight >= document.documentElement.scrollHeight - 2;
            return { top, ok: (top >= 0 && top < 160) || (atEnd && top > 0) };
          });
          let result = await landed();
          for (let settled = 0, i = 0; settled < 3 && i < 100; i++) {
            await page.waitForTimeout(100);
            result = await landed();
            settled = result.ok ? settled + 1 : 0;
          }
          assert.ok(result.ok, `${href} landed at ${result.top}px`);
        }
      }
      // "Enlarge" must show the picture clearly larger than the page does.
      async function checkEnlarge() {
        const figure = page.locator("#walkthrough figure:visible");
        const before = (await figure.locator("img").boundingBox()).width;
        await figure.locator(".shot__zoom").click();
        const picture = page.locator("#lightbox-img");
        await page.waitForFunction(() => document.getElementById("lightbox-img").complete);
        const after = await picture.evaluate(image => image.offsetWidth);
        assert.ok(after >= before * 1.4, `enlarged picture is ${after}px, page picture ${before}px`);
        await page.locator("#shot-lightbox form button").click();
      }
      async function checkOverflow() {
        assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1), "horizontal overflow");
      }
      async function checkNavigation(target) {
        await page.waitForFunction(locale => document.documentElement.lang === locale, target);
        // Static editions use both directory links and explicit index.html links.
        assert.equal(page.url().replace(/\/index\.html$/, "/"), base + (target === "en" ? "" : `${target}/`));
      }
    } catch (error) {
      results.push({ locale: id, width, status: "FAIL", error: error.stack });
      console.error(`FAIL landing ${id} ${width}: ${error.stack}`);
    } finally {
      await context.close();
    }
  }
  // The address without a language follows the visitor; addresses with one never move.
  const open = async (locale, path, saved, expected) => {
    const context = await browser.newContext({ locale });
    const page = await context.newPage();
    if (saved) await page.addInitScript(value => localStorage.setItem("scopeweaver-language", value), saved);
    await page.goto(base + path, { waitUntil: "load" });
    await page.waitForURL(base + expected, { timeout: 5000 }).catch(() => {});
    const result = page.url().slice(base.length);
    await context.close();
    return result;
  };
  for (const [locale, path, saved, expected] of [
    ["ko-KR", "", null, "ko/"], ["ko-KR", "#limits", null, "ko/#limits"], ["zh-TW", "", null, "zh-Hant/"],
    ["zh-CN", "", null, "zh-Hans/"], ["fr-FR", "", null, ""], ["en-US", "", null, ""],
    ["ko-KR", "", "en", ""], ["en-US", "", "es", "es/"], ["en-US", "", "nonsense", ""], ["ko-KR", "ja/", null, "ja/"],
  ]) {
    try {
      assert.equal(await open(locale, path, saved, expected), expected);
      results.push({ locale, path, saved, status: "PASS" });
      console.log(`PASS landing address "${path}" for ${locale}, saved ${saved}: "${expected}"`);
    } catch (error) {
      results.push({ locale, path, saved, status: "FAIL", error: error.stack });
      console.error(`FAIL landing address "${path}" for ${locale}, saved ${saved}: ${error.message}`);
    }
  }
} finally {
  try { await browser?.close(); }
  finally {
    await new Promise(resolve => server.close(resolve));
    fs.writeFileSync(path.join(out, "results.json"), JSON.stringify(results, null, 2) + "\n");
  }
}
if (results.some(result => result.status === "FAIL")) process.exitCode = 1;
