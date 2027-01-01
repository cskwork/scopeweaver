import assert from "node:assert/strict";
import fs from "node:fs";
import { LOCALES, namespaceMessages } from "./locale-resources.mjs";

const apps = namespaceMessages("app");
const settings = namespaceMessages("settings");
const interfaces = namespaceMessages("interface");

// Measure the resolved theme colors in the same browser that renders the UI.
// Canvas converts CSS colors (including OKLCH) and blends translucent fills.
async function contrast(locator, outline = false) {
  const colors = await locator.evaluate((el, ring) => {
    const style = getComputedStyle(el);
    if (ring && (!el.matches(":focus-visible") || style.outlineStyle === "none" || !parseFloat(style.outlineWidth))) {
      throw new Error("Keyboard focus indicator is missing");
    }
    const ctx = document.createElement("canvas").getContext("2d", {willReadFrequently:true});
    const paint = value => { ctx.fillStyle = value; ctx.fillRect(0, 0, 1, 1); };
    const pixel = () => Array.from(ctx.getImageData(0, 0, 1, 1).data).slice(0, 3);
    const fills = [];
    for (let p = ring ? el.parentElement : el; p; p = p.parentElement) {
      fills.push(getComputedStyle(p).backgroundColor);
    }
    paint("white");
    fills.reverse().forEach(paint);
    const bg = pixel();
    paint(ring ? style.outlineColor : style.color);
    return {bg,fg:pixel()};
  }, outline);
  const luminance = rgb => rgb.reduce((sum, byte, i) => {
    const v = byte / 255;
    return sum + [0.2126,0.7152,0.0722][i] * (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4);
  },0);
  const a = luminance(colors.bg), b = luminance(colors.fg);
  const ratio = (Math.max(a,b)+0.05) / (Math.min(a,b)+0.05);
  assert.ok(ratio >= (outline ? 3 : 4.5), `${locator} contrast ${ratio.toFixed(2)} ${JSON.stringify(colors)}`);
  return Number(ratio.toFixed(3));
}

export async function runReleaseChecks({ browser, base, token, ownedTask, approval, out, errors }) {
  for (const locale of LOCALES) {
    const scenario = locale + "-release";
    const readings = {header:[],exports:[],hitRates:[]};
    const text = interfaces[locale];
    const context = await browser.newContext({ viewport: { width: 375, height: 844 } });
    await context.addInitScript(([l, t]) => {
      localStorage.setItem("scopeweaver.locale", l);
      localStorage.setItem("scopeweaver_token", t);
    }, [locale, token]);
    const page = await context.newPage();
    page.on("pageerror", e => errors.push(scenario + ": " + e.message));
    try {
      const attempted = [];
      await page.route(/\/api\/update\/(apply|rollback)/, route => {
        attempted.push(route.request().url());
        return route.abort();
      });
      await page.route("**/api/health*", route => route.fulfill({json:{ok:true,version:"0.11.0"}}));
      await page.route("**/api/update/check*", route => route.fulfill({json:{
        current:"0.11.0", latest:"0.11.1", has_update:true, has_backup:true, comparable:true, asset_available:true,
        mode:"binary", os:"linux", arch:"amd64", repo:"fixture", asset:"fixture.zip",
      }}));
      await page.goto(`${base}/dashboard`);
      const header = page.locator("[data-app-header]");
      const account = header.getByRole("button", {name:apps[locale].accountMenu});
      await header.getByRole("link", { name: text.m0066.replace("{p0}", "0.11.1") }).waitFor();
      for (const width of [320,375]) {
        await page.setViewportSize({width,height:844});
        const controls = header.locator('button:visible, a[href]:visible');
        await controls.first().focus();
        const count = await controls.count();
        assert.ok(count >= 6, `${scenario} missing header controls`);
        for (let i=0;i<count;i++) {
          const current = controls.nth(i);
          const bounds = await current.boundingBox();
          assert.ok(bounds && bounds.x >= 0 && bounds.x + bounds.width <= width + .5, `${scenario} header ${i} clipped at ${width}`);
          assert.ok(bounds.width >= 24 && bounds.height >= 24, `${scenario} header target ${i} too small at ${width}`);
          assert.ok(await current.evaluate(el => el===document.activeElement), `${scenario} header ${i} not keyboard reachable`);
          if(i+1<count) await page.keyboard.press("Tab");
        }
        readings.header.push({width,controls:count,initial:await contrast(account.locator('[data-slot="avatar-fallback"]')),focus:await contrast(account,true)});
        await account.press("Enter");
        await page.getByRole("menu").getByText(apps[locale].versionLabel.replace("{version}", "0.11.0"), {exact:true}).waitFor();
        await page.keyboard.press("Escape");
        await page.getByRole("menu").waitFor({state:"hidden"});
        await header.screenshot({path:`${out}/${scenario}-header-${width}.png`});
      }

      await page.setViewportSize({width:1280, height:900});
      await page.goto(`${base}/system/settings`);
      const checklist = page.locator("[data-update-backup]");
      await checklist.locator("summary").click();
      for (const key of ["backupDatabase", "backupFiles", "backupSecrets", "rollbackScope"]) {
        await checklist.getByText(settings[locale][key], {exact:true}).waitFor();
      }
      let warning;
      page.once("dialog", async dialog => { warning = dialog.message(); await dialog.dismiss(); });
      await page.getByRole("button", {name:text.m1621.replace("{p0}", "0.11.1"), exact:true}).click();
      for (const key of ["backupDatabase", "backupFiles", "backupSecrets", "rollbackScope"]) {
        assert.ok(warning?.includes(settings[locale][key]), scenario + " missing backup warning " + key);
      }
      assert.deepEqual(attempted, []);
      await page.screenshot({path:`${out}/${scenario}-backup.png`});

      await page.goto(`${base}/system/intercept/approvals`);
      const exportButton = page.getByRole("button", {name:text.m0399, exact:true});
      await exportButton.click();
      const menu = page.getByRole("menu");
      await menu.getByText(apps[locale].approvalsFull, {exact:true}).waitFor();
      await menu.evaluate(el => Promise.allSettled(el.getAnimations().map(a => a.finished)));
      const exportLabels = menu.locator('[data-slot="dropdown-menu-label"]');
      assert.equal(await exportLabels.count(),3);
      for (const label of await exportLabels.all()) readings.exports.push(await contrast(label));
      await menu.screenshot({path:`${out}/${scenario}-export.png`, animations:"disabled"});
      const [downloaded] = await Promise.all([
        page.waitForEvent("download"),
        page.getByRole("menuitem", {name:apps[locale].approvalsSummaryJSON, exact:true}).click(),
      ]);
      const content = fs.readFileSync(await downloaded.path(), "utf8");
      assert.ok(!content.includes("private-"), scenario + " exposed private fields");
      const shared = JSON.parse(content).find(r => r.id === approval);
      assert.deepEqual(Object.keys(shared).sort(), ["created_at","decided_at","decided_by","decision_source","id","status"]);
      await exportButton.click();
      let fullConfirmation;
      page.once("dialog", async dialog => { fullConfirmation = dialog.message(); await dialog.dismiss(); });
      await page.getByRole("menuitem", {name:apps[locale].approvalsFullCSV,exact:true}).click();
      assert.ok(fullConfirmation?.includes(apps[locale].approvalsConfirm.split("{count}").pop()), scenario + " missing full export warning");
      readings.confirmation = fullConfirmation;
      await page.route(`**/api/tasks/${ownedTask.id}/coverage*`, route =>
        route.fulfill({json:{enabled:true,scope_rows:1,tested:22,denominator:167,pct:22/167,by_type:[]}}));
      await page.goto(`${base}/function/tasks/detail?id=${ownedTask.id}`);
      await page.getByRole("tab", { name: text.m0147, exact: true }).click();
      const summary = page.locator("[data-task-summary]");
      await summary.locator('[data-coverage-state="partial"]').waitFor();
      await summary.getByText(apps[locale].decidedUnknown, {exact:true}).waitFor();
      const download = page.waitForEvent("download");
      await summary.getByRole("button", {name:apps[locale].summaryDownload}).click();
      const snapshot = JSON.parse(fs.readFileSync(await (await download).path(), "utf8"));
      assert.deepEqual(snapshot,{task_id:String(ownedTask.id),status:"done",stop_reason:"not_recorded",coverage:{reviewed:22,total:167,state:"partial"}});

      const rates = page.locator("[data-cache-hit-rate]");
      await rates.nth(1).waitFor();
      assert.equal(await rates.count(), 2);
      for (const rate of await rates.all()) readings.hitRates.push(await contrast(rate));
      fs.writeFileSync(`${out}/${scenario}-contrast.json`, JSON.stringify(readings,null,2));
      await page.screenshot({path:`${out}/${scenario}-status.png`});
      // These isolated UI fixtures cover a collision and timeout history. The
      // corresponding server tests create real packages and local HTTP stalls.
      const list={items:[{
        id:42,task_id:9,state:"ready",task_name:"Sample",original_status:"done",
        task_description:"Sample",phase:"ready",progress:100,original_size:1000,compressed_size:400,
        archived_at:"2026-01-01T12:00:00Z",warnings:[],data_counts:{task_scope:3},
      }],page:1,total:1,size:20};
      const previewRequests = [];
      await page.route(/\/api\/task-archives(?:[/?]|$)/, route => {
        const requested=new URL(route.request().url());
        if (route.request().method()!=="GET") {
          attempted.push(requested.pathname);
          return route.abort();
        }
        if (requested.pathname === "/api/task-archives") return route.fulfill({ json:list });
        previewRequests.push(requested.pathname);
        return route.fulfill({json:{
          counts:{task_scope:3,activity:2},write_tables:["task_scope","activity"],
          conflicts:[{table:"task_scope",column:"id",count:1,examples:["9007199254740993"]}],
        }});
      });
      await page.goto(`${base}/function/tasks`);
      await page.getByRole("tab").nth(1).click();
      await page.getByRole("button",{name:apps[locale].previewRestore,exact:true}).click();
      const preview=page.locator("[data-restore-preview]");
      await preview.getByText("9007199254740993",{exact:true}).waitFor();
      await preview.getByText(apps[locale].previewLocks,{exact:true}).waitFor();
      assert.equal(await preview.locator("dt").filter({hasText:"task_scope"}).locator("..").locator("dd").innerText(),"3");
      assert.deepEqual(previewRequests,["/api/task-archives/42/preview"]);
      assert.deepEqual(attempted, []);
      await page.screenshot({path:`${out}/${scenario}-preview.png`});
      await page.keyboard.press("Escape");

      const recent=["headers","idle","cancelled","deadline"].map((reason,i)=>({
        at:new Date(1767225600000-i*1000).toISOString(),profile_id:"2",reason,
        elapsed_ms:925-i,backup_attempted:i===0,
      }));
      let history = "empty";
      await page.route("**/api/llm/pool*", route => {
        if (history === "failed") return route.fulfill({status:503,json:{error:"fixture unavailable"}});
        return route.fulfill({json:{
          enabled:false,bind_fallback:false,chain:[],
          timeouts:{header_seconds:42,idle_seconds:0,recent:history === "empty" ? [] : recent},
        }});
      });
      await page.goto(`${base}/system/llm`);
      await page.getByRole("button",{name:text.m1424,exact:true}).click();
      const diagnostics = page.locator("[data-timeout-diagnostics]");
      const refresh = diagnostics.getByRole("button", {name:namespaceMessages("common")[locale].refresh,exact:true});
      const empty = diagnostics.getByText(apps[locale].noTimeouts,{exact:true});
      await empty.waitFor();
      if (["ko","en","es"].includes(locale)) {
        const intro = page.getByText(text.m1349, {exact:true}).locator("..");
        assert.ok((await intro.innerText()).includes(text.m1349+" "+text.m1350.trim()), scenario+" rotation description spacing");
      }
      history = "failed";
      await refresh.click();
      const refreshError = diagnostics.getByRole("alert");
      await refreshError.waitFor();
      assert.equal(await refreshError.innerText(),apps[locale].poolRefreshFailed);
      assert.equal(await empty.count(),0);
      await page.screenshot({path:`${out}/${scenario}-refresh-error.png`});
      history = "recovered";
      await refresh.click();
      await refreshError.waitFor({state:"hidden"});
      for (const key of ["timeoutHeaders","timeoutIdle","timeoutCancel","timeoutDeadline","backupTried"]) {
        await diagnostics.getByText(apps[locale][key],{exact:true}).waitFor();
      }
      assert.equal(await diagnostics.getByText(apps[locale].noBackupTried,{exact:true}).count(),3);
      assert.equal(await diagnostics.locator("dd").last().innerText(),namespaceMessages("common")[locale].disabled);
      await page.screenshot({path:`${out}/${scenario}-timeouts.png`});
      console.log(`PASS ${scenario} header, backups, summary export, recorded status, restore preview, timeouts and refresh recovery`);
    } catch (error) {
      await page.screenshot({path:`${out}/${scenario}-failure.png`}).catch(() => {});
      throw error;
    } finally {
      await context.close();
    }
  }
}
