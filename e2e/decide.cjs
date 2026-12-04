const assert = require("node:assert/strict");
const fs = require("node:fs");
const { chromium } = require("playwright");

async function main() {
  const fixture = JSON.parse(fs.readFileSync(0, "utf8"));
  const { accepted, agent, custom, launch, responsePath, stale } = fixture;
  const browser = await chromium.launch({
    executablePath: fixture.executablePath || undefined,
    timeout: 10_000,
  });
  try {
    const page = await browser.newPage();
    page.setDefaultTimeout(5_000);
    const errors = [];
    page.on("pageerror", error => errors.push(error.message));
    const card = item => page.locator("#item-" + item.id);
    const button = name => page.getByRole("button", { name, exact: true });

    await page.goto(launch);
    await card(stale).waitFor();
    assert.equal(new URL(page.url()).hash, "", "ticket URL fragment should be cleared");

    await button("Trial check 1").click();
    await card(custom).getByText("Review required", { exact: true }).waitFor();
    assert.equal(await card(custom).locator("strong").textContent(), "Review required");
    assert.match(await card(custom).textContent(), /<img src=x onerror=alert\(1\)>/);
    assert.equal(await card(custom).locator("img, a[href^='javascript:']").count(), 0);
    await card(custom).getByRole("button", { name: "confirm", exact: true }).waitFor();

    await button("Decisions 2").click();
    for (const item of [stale, accepted]) {
      await card(item).getByRole("button", { name: "Choose Gradual" }).click();
      await card(item).getByLabel("Note").fill(item === stale ? "Keep this draft." : "Ship slowly.");
    }
    await button("Review queued (2)").click();
    await page.getByRole("dialog", { name: "Queued responses" }).waitFor();
    await button("Close").click();

    const submissions = [];
    const serverResponses = [];
    await page.route("**" + responsePath, async route => {
      submissions.push(route.request().postDataJSON());
      if (submissions.length === 1) {
        // Change the revision after the browser freezes its draft, then let
        // the server commit the batch before dropping the browser's response.
        const edit = await page.request.patch(new URL("/api/v1/items/" + stale.id, launch).href, {
          headers: { Authorization: "Bearer " + agent, Cookie: "" },
          data: { expected_revision: stale.revision, subject: "Edited during submission" },
        });
        assert.equal(edit.status(), 200);
      }
      const response = await route.fetch();
      assert.equal(response.status(), 200);
      serverResponses.push(await response.json());
      if (submissions.length === 1) await route.abort("failed");
      else await route.fulfill({ response });
    });

    await button("Submit").click();
    await button("Retry submission").waitFor();
    await card(stale).getByText("Submission unconfirmed. Retry to recover its result.").waitFor();
    await button("Retry submission").click();
    await card(stale).getByText("Changed since you answered.", { exact: false }).waitFor();
    assert.equal(await card(stale).getByLabel("Note").inputValue(), "Keep this draft.");
    assert.equal(submissions.length, 2);
    assert.equal(submissions[0].actions.length, 2);
    assert.deepEqual(submissions[1], submissions[0], "retry must reuse the frozen payload");
    const resultFor = (response, item) => response.results.find(result => result.item_id === item.id);
    assert.equal(resultFor(serverResponses[1], stale).outcome, "conflict");
    const originalReceipt = resultFor(serverResponses[0], accepted).receipt;
    assert.deepEqual(resultFor(serverResponses[1], accepted).receipt, originalReceipt);
    await button("History 1").click();
    await card(accepted).getByText("Ship slowly.", { exact: true }).waitFor();
    assert.deepEqual(errors, []);
  } finally {
    await browser.close();
  }
}

main().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
