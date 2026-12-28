import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { mockFetch } from "../setup";
import { useCortexStore } from "@/store/useCortexStore";

describe("createCortexMcpSlice installFromLibrary status handling", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    useCortexStore.setState({
      mcpServers: [],
      mcpTools: [],
      mcpActivity: [],
    });
  });

  afterEach(() => {
    vi.useRealTimers();
    vi.clearAllMocks();
  });

  it("reports discovered tool count immediately when server connects inline", async () => {
    mockFetch
      .mockResolvedValueOnce({ ok: true, json: async () => ({ decision: "allow" }) })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          server: { id: "s1", name: "filesystem", status: "connected" },
          tools: [{ name: "read_file" }, { name: "write_file" }],
        }),
      })
      .mockResolvedValue({ ok: true, json: async () => ({ data: [] }) });

    const res = await useCortexStore.getState().installFromLibrary("filesystem");
    expect(res.ok).toBe(true);
    expect(res.message).toContain("Installed and connected (2 tools ready)");
  });

  it("surfaces background install state and refreshes until server settles to connected", async () => {
    mockFetch
      .mockResolvedValueOnce({ ok: true, json: async () => ({ decision: "allow" }) })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          server: { id: "s2", name: "filesystem", status: "installing" },
          tools: [],
        }),
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({ data: [{ id: "s2", name: "filesystem", status: "installed", tools: [] }] }),
      })
      .mockResolvedValueOnce({ ok: true, json: async () => ({ data: [] }) })
      .mockResolvedValueOnce({ ok: true, json: async () => ({ data: [] }) })
      // Poll tick 1: server finishes connecting
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({ data: [{ id: "s2", name: "filesystem", status: "connected", tools: [{ name: "read_file" }] }] }),
      })
      .mockResolvedValue({ ok: true, json: async () => ({ data: [] }) });

    const res = await useCortexStore.getState().installFromLibrary("filesystem");
    expect(res.ok).toBe(true);
    expect(res.message).toContain("connecting in background");

    await vi.advanceTimersByTimeAsync(3100);
    expect(useCortexStore.getState().mcpServers[0]?.status).toBe("connected");
  });

  it("returns ok=false with exact server error when live connection fails", async () => {
    mockFetch
      .mockResolvedValueOnce({ ok: true, json: async () => ({ decision: "allow" }) })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          server: { id: "s3", name: "broken", status: "error", error: "binary not found" },
          tools: [],
        }),
      })
      .mockResolvedValue({ ok: true, json: async () => ({ data: [] }) });

    const res = await useCortexStore.getState().installFromLibrary("broken");
    expect(res.ok).toBe(false);
    expect(res.message).toContain("binary not found");
  });
});
