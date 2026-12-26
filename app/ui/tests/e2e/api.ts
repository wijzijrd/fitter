import { test as base, type Page } from "@playwright/test";
import { CURRENT } from "../../src/lib/releases";
import { fixtures } from "../../src/mock/handlers";

async function mockApi(page: Page, seen: string): Promise<void> {
  const handlers = fixtures(seen);
  await page.addInitScript(() => localStorage.setItem("fitter_token", "e2e"));
  await page.route("**/api/fitter.v1.*/**", async (route) => {
    const method = route.request().url().split("/fitter.v1.")[1];
    const handler = handlers[method];
    if (!handler) {
      await route.fulfill({ status: 501, contentType: "application/json", body: JSON.stringify({ code: "unimplemented", message: `no e2e mock for ${method}` }) });
      return;
    }
    let body: unknown;
    try {
      body = handler(JSON.parse(route.request().postData() || "{}"));
    } catch (err) {
      await route.fulfill({ status: 400, contentType: "application/json", body: JSON.stringify(err) });
      return;
    }
    await route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
  });
}

// `page` arrives signed in as an admin with the mock API installed.
// `seen` is the release version the member last closed; the default has nothing new to show.
export const test = base.extend<{ seen: string }>({
  seen: [CURRENT, { option: true }],
  page: async ({ page, seen }, use) => {
    await mockApi(page, seen);
    await use(page);
  },
});
export { expect } from "@playwright/test";

export const focused = (page: Page) =>
  page.evaluate(() => {
    const a = document.activeElement as HTMLElement | null;
    return { tag: a?.tagName ?? "", id: a?.id ?? "", text: a?.textContent?.trim() ?? "" };
  });

export const overflowsX = (page: Page) => page.evaluate(() => document.documentElement.scrollWidth > innerWidth);
