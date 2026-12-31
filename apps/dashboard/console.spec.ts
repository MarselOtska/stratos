import { test, expect } from "@playwright/test";
test("local operator journey", async ({ page }) => {
  await page.goto(process.env.CONSOLE_URL || "http://localhost:3180");
  await expect(page.getByText("● Connected")).toBeVisible();
  await page.getByText("Run sample").click();
  await expect(page.locator("tbody tr").first()).toBeVisible();
  await page.locator("tbody tr").first().press("Enter");
  await expect(page.locator("dialog")).toContainText("Reserved");
  await page.keyboard.press("Escape");
  for (const n of [
    "Routing map",
    "Requests",
    "Providers",
    "Cost intelligence",
    "Shadow evaluation",
    "Routing policy",
    "Resilience lab",
  ]) {
    await page.locator("aside").getByText(n, { exact: true }).click();
    await expect(page.locator("h1")).toHaveText(n);
  }
  await page.getByRole("button", { name: "Run", exact: true }).first().click();
  await expect(page.getByText(/Passed/)).toBeVisible();
  await page.setViewportSize({ width: 390, height: 844 });
  await page.locator(".hamb").click();
  await page.getByText("Overview", { exact: true }).click();
  expect(
    await page.evaluate(() => document.body.scrollWidth),
  ).toBeLessThanOrEqual(390);
});
test("cost report switches UTC periods and filters by ledger", async ({
  page,
}) => {
  await page.goto(process.env.CONSOLE_URL || "http://localhost:3180");
  await page.getByText("Run sample").click();
  await expect(page.getByText("Run sample")).toBeEnabled();
  await page.locator("aside").getByText("Cost intelligence").click();
  await expect(page.getByText("Daily usage · UTC")).toBeVisible();
  await page.getByLabel("Group by").selectOption("month");
  await expect(page.getByText("Monthly usage · UTC")).toBeVisible();
  await page
    .getByRole("combobox", { name: "Ledger", exact: true })
    .selectOption("shadow");
  await expect(page.locator("tbody tr").first()).toContainText("shadow");
  await expect(page.locator("tbody td").first()).toHaveText(/^\d{4}-\d{2}$/);
  await page.getByLabel("From", { exact: true }).fill("2099-01");
  await expect(
    page.getByText("No settled attempts for this selection."),
  ).toBeVisible();
  await page.getByText("Reset filters").click();
  await expect(page.getByText("Spend by provider")).toBeVisible();
  const scenarios = page.getByRole("region", { name: "Savings scenarios" });
  await expect(scenarios.locator("tbody tr")).toHaveCount(2);
  await expect(scenarios.locator("tbody tr").first()).toContainText(
    /mock-fast.*saved/,
  );
  await expect(scenarios.locator("tbody tr").last()).toContainText(
    /mock-pro.*more/,
  );
});
test("route audit distinguishes fallback, exclusions and saved attempts", async ({
  page,
}) => {
  await page.goto(process.env.CONSOLE_URL || "http://localhost:3180");
  await page.getByText("Run sample").click();
  await expect(page.getByText("Run sample")).toBeEnabled();
  await page.locator("aside").getByText("Routing map").click();
  await expect(page.getByText("Different model requested")).toBeVisible();
  await page.getByRole("button", { name: "Simulate fallback" }).click();
  await expect(page.getByText("Retryable failure")).toBeVisible();
  await expect(page.getByText("Fallback completed")).toBeVisible();
  await expect(page.locator(".react-flow__edge")).toHaveCount(5);
  await page.getByText("Follow latest").click();
  await expect(page.getByText("Different model requested")).toBeVisible();
  await page.locator("aside").getByText("Requests", { exact: true }).click();
  await page.locator("tbody tr").first().press("Enter");
  await page.getByText("View route →").click();
  await expect(page.getByText("Saved attempt")).toBeVisible();
  await page.locator("aside").getByText("Resilience lab").click();
  await page
    .locator(".line")
    .filter({ hasText: "Local only" })
    .getByRole("button", { name: "Run" })
    .click();
  await page.getByText("View route", { exact: true }).click();
  await expect(page.locator(".decisions")).toContainText("Local only");
  await expect(page.locator(".decisions")).toContainText("1");
  await page.setViewportSize({ width: 390, height: 844 });
  await expect
    .poll(() =>
      page.locator(".route-canvas").evaluate((canvas) => {
        const frame = canvas.getBoundingClientRect();
        const nodes = Array.from(canvas.querySelectorAll(".react-flow__node"));
        return (
          nodes.length === 6 &&
          nodes.every((n) => {
            const box = n.getBoundingClientRect();
            return (
              box.width > 100 &&
              box.left >= frame.left &&
              box.right <= frame.right &&
              box.top >= frame.top &&
              box.bottom <= frame.bottom
            );
          })
        );
      }),
    )
    .toBe(true);
  expect(
    await page.evaluate(() => document.body.scrollWidth),
  ).toBeLessThanOrEqual(390);
});
test("shadow comparison filters pairs and isolates the regression", async ({
  page,
}) => {
  await page.goto(process.env.CONSOLE_URL || "http://localhost:3180");
  await page.getByText("Run sample").click();
  await expect(page.getByText("Run sample")).toBeEnabled();
  await page.locator("aside").getByText("Shadow evaluation").click();
  const view = page.locator(".shadow-view");
  const rows = view.locator("tbody tr");
  await expect(rows.first()).toBeVisible();
  await view.getByLabel("Sample run").selectOption({ index: 1 });
  await view
    .getByLabel("Model direction")
    .selectOption("mock-pro → mock-fast");
  await expect(rows.filter({ hasText: "Cirrus → Atlas" })).toHaveCount(0);
  await expect(rows.first()).toContainText("Atlas → Cirrus");
  const last = rows.last().getByRole("button");
  await last.press("Enter");
  await expect(last).toHaveAttribute("aria-pressed", "true");
  await view.getByRole("button", { name: "Reset filters" }).click();
  await expect(view.getByLabel("Model direction")).toHaveValue("");
  await view.getByRole("button", { name: "Simulate regression" }).click();
  await expect(view.getByText("Isolated simulation")).toBeVisible();
  await expect(rows).toHaveCount(1);
  await expect(rows.first()).toContainText("Regression");
  await expect(view.locator(".pair-sides")).toContainText(
    "Invalid JSON object",
  );
  await view.getByRole("button", { name: "Return to live results" }).click();
  await expect(rows.filter({ hasText: "Regression" })).toHaveCount(0);
  await page.setViewportSize({ width: 390, height: 844 });
  expect(
    await page.evaluate(() => document.body.scrollWidth),
  ).toBeLessThanOrEqual(390);
});
test("shadow history pages through older records", async ({ page }) => {
  const side = (Model: string) => ({
    Provider: "Atlas",
    Model,
    MS: 10,
    Input: 1,
    Output: 1,
    Cost: 1,
    Confirmed: true,
    Status: "ok",
    Object: true,
  });
  const run = "a".repeat(32);
  const asked: string[] = [];
  await page.route("**/api/v1/evaluations/comparisons?*", (route) => {
    const q = new URL(route.request().url()).searchParams;
    const before = q.get("before") || "";
    asked.push(before);
    return route.fulfill({
      json: {
        Runs: before ? [run] : [],
        Directions: ["mock-pro → mock-fast"],
        Legacy: 0,
        Next: before || q.get("run") ? "" : "older-cursor",
        Summary: {
          Pairs: 1,
          Successful: 1,
          Failures: 0,
          Checked: 1,
          Passed: 1,
          Regressions: 0,
          Improvements: 0,
          Lower: 0.2,
          Upper: 1,
          PrimaryMS: 10,
          ShadowMS: 10,
          PrimaryCost: 1,
          ShadowCost: 1,
          PrimaryTokens: 2,
          ShadowTokens: 2,
        },
        Data: [
          {
            ID: before ? "older-pair" : "newest-pair",
            Run: run,
            Rule: "json-object-v1",
            Strategy: "auto",
            Result: "Both valid",
            At: before ? "2026-12-01T10:00:00Z" : "2026-12-31T10:00:00Z",
            Sample: 1,
            Primary: side("mock-pro"),
            Shadow: side("mock-fast"),
          },
        ],
      },
    });
  });
  await page.goto(process.env.CONSOLE_URL || "http://localhost:3180");
  await page.locator("aside").getByText("Shadow evaluation").click();
  const view = page.locator(".shadow-view");
  const pages = view.getByRole("navigation", {
    name: "Comparison history pages",
  });
  const newer = pages.getByRole("button", { name: "Newer" });
  const older = pages.getByRole("button", { name: "Older" });
  await expect(newer).toBeDisabled();
  await older.press("Enter");
  await expect(pages).toContainText("Page 2");
  await expect(view.locator("tbody tr")).toContainText("older-pair");
  await expect(older).toBeDisabled();
  expect(asked.at(-1)).toBe("older-cursor");
  await page.setViewportSize({ width: 390, height: 844 });
  expect(
    await page.evaluate(() => document.body.scrollWidth),
  ).toBeLessThanOrEqual(390);
  await newer.click();
  await expect(view.locator("tbody tr")).toContainText("newest-pair");
  await older.click();
  // A filter restarts at the newest page and keeps a run that page does not list.
  await view.getByLabel("Sample run").selectOption(run);
  await expect(pages).toHaveCount(0);
  await expect(view.getByLabel("Sample run")).toHaveValue(run);
  await expect(view.locator("tbody tr")).toContainText("newest-pair");
});
