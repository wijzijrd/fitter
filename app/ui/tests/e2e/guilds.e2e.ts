import { test, expect, focused, overflowsX } from "./api";

for (const viewport of [{ width: 320, height: 720 }, { width: 1280, height: 800 }]) {
  test(`create a guild and find it in my guilds at ${viewport.width}px`, async ({ page }) => {
    await page.setViewportSize(viewport);
    await page.goto("/guilds");
    await expect(page.getByText("You're not in a guild yet")).toBeVisible();
    await page.getByRole("link", { name: "New guild" }).click();

    await page.locator("#gc-name").fill("Dawn crew");
    await page.getByRole("button", { name: "Create guild" }).click();
    await expect(page.getByText("Pick at least one focus sport.")).toBeVisible();
    expect((await focused(page)).tag).toBe("INPUT");

    await page.getByRole("checkbox", { name: "Running" }).check();
    await page.getByRole("button", { name: "Create guild" }).click();
    await expect(page.locator("h1")).toHaveText("Dawn crew");
    await expect(page.getByText("Founder")).toBeVisible();
    expect(await overflowsX(page)).toBe(false);

    await page.getByRole("link", { name: "← My guilds" }).click();
    await expect(page.getByRole("link", { name: /Dawn crew.*Running.*1 member/s })).toBeVisible();
    expect(await overflowsX(page)).toBe(false);
  });
}

test("an unknown guild says so", async ({ page }) => {
  await page.goto("/guilds/nope");
  await expect(page.getByRole("alert")).toContainText("you're not in it");
});
