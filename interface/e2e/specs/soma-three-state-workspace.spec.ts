import { expect, test } from "@playwright/test";

test.skip(({ browserName }) => browserName !== "chromium", "Three-state executive workspace E2E runs in Chromium.");

test.describe("Soma Three-State Adaptive Executive Workspace", () => {
    test("evolves smoothly across Intent formation, Collaborative understanding, and Governed manifestation", async ({ page }) => {
        let turnCount = 0;

        await page.route("**/api/v1/services/status", async (route) => {
            await route.fulfill({
                status: 200,
                contentType: "application/json",
                body: JSON.stringify({
                    ok: true,
                    meta: { workspace_epoch: "epoch-three-state-e2e" },
                    data: [
                        { name: "nats", status: "online" },
                        { name: "postgres", status: "online" },
                        { name: "cognitive", status: "online" },
                    ],
                }),
            });
        });

        await page.route("**/api/v1/organizations**", async (route) => {
            await route.fulfill({
                status: 200,
                contentType: "application/json",
                body: JSON.stringify({
                    ok: true,
                    data: [{ id: "org-northstar", name: "Northstar Labs", purpose: "Product strategy" }],
                }),
            });
        });

        await page.route("**/api/v1/chat", async (route) => {
            turnCount += 1;
            if (turnCount === 1) {
                await route.fulfill({
                    status: 200,
                    contentType: "application/json",
                    body: JSON.stringify({
                        ok: true,
                        data: {
                            meta: { source_node: "admin", timestamp: new Date().toISOString() },
                            signal_type: "chat.reply",
                            trust_score: 0.92,
                            mode: "answer",
                            payload: {
                                text: "Before assembling structure, let us clarify whether this initiative targets enterprise buyers or self-serve developers.",
                                ask_class: "direct_answer",
                            },
                        },
                    }),
                });
                return;
            }

            await route.fulfill({
                status: 200,
                contentType: "application/json",
                body: JSON.stringify({
                    ok: true,
                    data: {
                        meta: { source_node: "admin", timestamp: new Date().toISOString() },
                        signal_type: "chat.proposal",
                        trust_score: 0.95,
                        mode: "proposal",
                        payload: {
                            text: "I prepared a governed team plan and starter brief for your enterprise launch initiative.",
                            ask_class: "governed_mutation",
                            proposal: {
                                intent: "Form enterprise launch team and draft launch brief",
                                operator_summary: "Enterprise launch team & brief",
                                teams: 1,
                                agents: 3,
                                tools: ["write_file", "search_web"],
                                risk_level: "medium",
                                confirm_token: "tok-e2e-3state",
                                intent_proof_id: "proof-e2e-3state",
                            },
                            artifacts: [
                                {
                                    id: "art-launch-brief",
                                    type: "document",
                                    title: "Enterprise Launch Brief",
                                    saved_path: "deliverables/enterprise-launch-brief.md",
                                },
                            ],
                        },
                    },
                }),
            });
        });

        await page.addInitScript(() => {
            window.localStorage.setItem("mycelis-advanced-mode", "false");
        });

        await page.goto("/dashboard?fresh=1", { waitUntil: "domcontentloaded" });

        // State 1: Intent formation
        const surface = page.getByTestId("soma-operating-surface");
        await expect(surface).toHaveAttribute("data-workspace-state", "intent_formation");
        await expect(page.getByRole("heading", { name: "What do you want to accomplish?" })).toBeVisible();
        await expect(page.getByTestId("soma-central-composer")).toBeVisible();
        await expect(page.getByText("Optional directions")).toBeVisible();
        await expect(page.getByTestId("soma-queue-prompt-btn")).toHaveCount(0);
        await expect(page.getByTestId("soma-manifestation-panel")).toHaveCount(0);

        // Quiet expandable operational status
        await page.getByTestId("soma-operational-status-toggle").click();
        await expect(page.getByTestId("soma-operational-status-popover")).toBeVisible();
        await page.keyboard.press("Escape");

        // Persistent organizational context selector
        await page.getByTestId("organization-context-trigger").click();
        await expect(page.getByTestId("organization-context-menu")).toBeVisible();
        await expect(page.getByText("Northstar Labs")).toBeVisible();
        await page.keyboard.press("Escape");

        // Collapsible Builder & Admin nav
        const builderToggle = page.getByTestId("nav-builder-workspace-toggle");
        await expect(builderToggle).toHaveAttribute("aria-expanded", "false");
        await builderToggle.click();
        await expect(builderToggle).toHaveAttribute("aria-expanded", "true");
        await expect(page.getByTestId("nav-builder-workspace-links")).toBeVisible();
        await builderToggle.click();
        await expect(builderToggle).toHaveAttribute("aria-expanded", "false");

        // Transition to State 2: Collaborative understanding
        const heroComposer = page.getByLabel("Directive for Soma");
        await heroComposer.fill("Help me plan our Q4 product launch strategy");
        await heroComposer.press("Enter");

        await expect(surface).toHaveAttribute("data-workspace-state", "collaborative_understanding");
        await expect(page.getByText(/enterprise buyers or self-serve developers/i)).toBeVisible();
        await expect(page.getByTestId("soma-contextual-activity")).toBeVisible();
        await expect(page.getByTestId("soma-manifestation-panel")).toHaveCount(0);
        await expect(page.getByTestId("soma-queue-prompt-btn")).toHaveCount(0);

        // Expand inline contextual activity inside conversation
        await page.getByTestId("soma-contextual-activity-toggle").click();
        await expect(page.getByTestId("soma-contextual-activity-details")).toBeVisible();

        // Transition to State 3: Governed manifestation
        const dockedInput = page.getByPlaceholder(/Describe the outcome you need from Soma/i);
        await dockedInput.fill("Target enterprise buyers and assemble a launch team with a launch brief");
        await dockedInput.press("Enter");

        await expect(surface).toHaveAttribute("data-workspace-state", "governed_manifestation");
        await expect(page.getByTestId("soma-manifestation-panel")).toBeVisible();
        await expect(page.getByTestId("manifestation-proposals-section")).toBeVisible();
        await expect(page.getByTestId("manifestation-artifacts-section")).toBeVisible();
        await expect(page.getByTestId("soma-queue-prompt-btn")).toBeVisible();

        // Collapse and restore manifestation pane
        await page.getByTestId("soma-manifestation-toggle").click();
        await expect(page.getByTestId("soma-manifestation-panel")).toHaveCount(0);
        await page.getByTestId("soma-manifestation-toggle").click();
        await expect(page.getByTestId("soma-manifestation-panel")).toBeVisible();
    });

    test("supports multi-line paste and triple-backtick markdown quoting in hero and docked composers", async ({ page }) => {
        const sentPayloads: string[] = [];

        await page.route("**/api/v1/services/status", async (route) => {
            await route.fulfill({
                status: 200,
                contentType: "application/json",
                body: JSON.stringify({
                    ok: true,
                    meta: { workspace_epoch: "epoch-quoted-input-e2e" },
                    data: [{ name: "cognitive", status: "online" }],
                }),
            });
        });
        await page.route("**/api/v1/organizations**", async (route) => {
            await route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify({ ok: true, data: [] }) });
        });
        await page.route("**/api/v1/chat", async (route) => {
            const body = route.request().postDataJSON() as { messages?: Array<{ content?: string }> };
            const last = body?.messages?.[body.messages.length - 1]?.content ?? "";
            sentPayloads.push(last);
            await route.fulfill({
                status: 200,
                contentType: "application/json",
                body: JSON.stringify({
                    ok: true,
                    data: {
                        meta: { source_node: "admin", timestamp: new Date().toISOString() },
                        signal_type: "chat.reply",
                        trust_score: 0.94,
                        mode: "answer",
                        payload: { text: "Received your quoted block cleanly.", ask_class: "direct_answer" },
                    },
                }),
            });
        });

        await page.goto("/dashboard", { waitUntil: "domcontentloaded" });
        const hero = page.getByLabel("Directive for Soma");
        await expect(hero).toBeVisible();

        const quotedSample = "Review this config:\n```yaml\nservice: core\nmode: fail_closed\n```";
        await hero.evaluate((el, text) => {
            const dt = new DataTransfer();
            dt.setData("text/plain", text);
            el.dispatchEvent(new ClipboardEvent("paste", { clipboardData: dt, bubbles: true, cancelable: true }));
        }, quotedSample.replace(/\n/g, "\r\n"));

        await expect(hero).toHaveValue(quotedSample);
        await expect(page.getByTestId("soma-quoted-block-indicator")).toContainText("1 quoted block");
        await hero.press("Enter");

        await expect(page.getByText("Received your quoted block cleanly.")).toBeVisible();
        expect(sentPayloads[0]).toBe(quotedSample);
        await expect(page.locator("pre code").first()).toContainText("service: core");
        await expect(page.getByTestId("markdown-copy-block-btn").first()).toBeVisible();

        const docked = page.getByPlaceholder(/Describe the outcome you need from Soma/i);
        await docked.evaluate((el, text) => {
            const dt = new DataTransfer();
            dt.setData("text/plain", text);
            el.dispatchEvent(new ClipboardEvent("paste", { clipboardData: dt, bubbles: true, cancelable: true }));
        }, "line one\r\nline two\r\nline three");
        await expect(docked).toHaveValue("line one\nline two\nline three");
    });
});
