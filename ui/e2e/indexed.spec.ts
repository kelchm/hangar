import { expect, test } from "@playwright/test";
import { signIn } from "./helpers";

// A Repo page opened before its new card is indexed shows the card's title
// and description once the index is ready, without a reload.
test("a page opened during indexing gets its title afterwards", async ({ page }) => {
  await signIn(page);
  let indexed = false;
  await page.route(/\/repos\/datasets\/ada\/imdb-mini(\/metadata)?(\?.*)?$/, async (route) => {
    const response = await route.fetch();
    const body = await response.json();
    if (/\/metadata/.test(route.request().url())) {
      if (!indexed) {
        await route.fulfill({ response, json: { commit: body.commit, status: "pending" } });
        return;
      }
    } else {
      delete body.description;
      if (indexed) body.summary = { title: "Fresh title", description: "Fresh description" };
      else delete body.summary;
    }
    await route.fulfill({ response, json: body });
  });
  await page.goto("/datasets/ada/imdb-mini");
  await expect(page.getByRole("complementary", { name: "About this Repo" })).toBeVisible();
  // Let every first read finish, so only a later one can bring the title.
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("Fresh title")).toHaveCount(0);
  indexed = true;
  await expect(page.getByText("Fresh title")).toBeVisible({ timeout: 12_000 });
  await expect(page.getByText("Fresh description")).toBeVisible();
});
