import assert from "node:assert/strict";
import fs from "node:fs";
import { LOCALES, namespaceMessages } from "./locale-resources.mjs";

const apps = namespaceMessages("app");
const settings = namespaceMessages("settings");
const interfaces = namespaceMessages("interface");

export async function runReleaseChecks({ browser, base, token, ownedTask, approval, out, errors }) {
  for (const locale of LOCALES) {
    const scenario = locale + "-release";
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
          assert.ok(await current.evaluate(el => el===document.activeElement), `${scenario} header ${i} not keyboard reachable`);
          if(i+1<count) await page.keyboard.press("Tab");
        }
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

      await page.screenshot({path:`${out}/${scenario}-status.png`});
      console.log(`PASS ${scenario} header, backups, summary export and recorded status`);
    } catch (error) {
      await page.screenshot({path:`${out}/${scenario}-failure.png`}).catch(() => {});
      throw error;
    } finally {
      await context.close();
    }
  }
}
