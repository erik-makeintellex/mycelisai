import { expect, test } from "@playwright/test";
import {
    mockOrganizationWorkspace,
    openOrganization,
    proposalEnvelope,
    sendWorkspaceMessage,
} from "../support/soma-ui-testing";

test.skip(({ browserName }) => browserName !== "chromium", "Deep UI testing coverage is stabilized in Chromium for the MVP audit.");

test.describe("Soma proposal mode", () => {
    test("routes mutating requests through proposal mode and keeps cancel explicit", async ({ page }) => {
        const workspace = await mockOrganizationWorkspace(page, () => proposalEnvelope());

        await openOrganization(page);
        await sendWorkspaceMessage(page, "Create a simple python file named hello_world.py in the workspace.");

        const conversationThread = page.getByTestId("soma-conversation-thread");
        await expect(conversationThread.getByText("PROPOSED ACTION")).toBeVisible({ timeout: 20_000 });
        await expect(conversationThread.getByText("Soma wants to")).toBeVisible();
        await expect(conversationThread.getByText("create a hello_world.py file in your workspace.")).toBeVisible();
        await expect(page.getByText("A new Python file will be saved to workspace/logs/hello_world.py after approval.")).toBeVisible();
        await expect(page.getByText("workspace/logs/hello_world.py", { exact: true }).first()).toBeVisible();
        await expect(page.getByText(/Approval optional/i)).toBeVisible();
        await expect(page.getByText(/RISK MEDIUM/i)).toHaveCount(0);
        const proofDetailsBtn = page.getByRole("button", { name: /View Proof Details/i });
        await expect(proofDetailsBtn).toBeVisible();
        await proofDetailsBtn.click();
        await expect(page.getByText(/RISK MEDIUM/i)).toBeVisible();

        await page.getByRole("button", { name: /^Cancel$/i }).click();
        await expect(page.getByText(/Proposal cancelled\. No action executed\./i)).toBeVisible({ timeout: 20_000 });
        await expect.poll(() => workspace.cancelCalls()).toBe(1);
    });
});
