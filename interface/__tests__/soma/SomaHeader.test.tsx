import { describe, it, expect, beforeEach } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { SomaHeader } from "@/components/soma/SomaHeader";
import { useCortexStore } from "@/store/useCortexStore";

describe("SomaHeader", () => {
    beforeEach(() => {
        useCortexStore.setState({
            servicesStatus: [],
            servicesStatusFailure: null,
            servicesStatusUpdatedAt: null,
            streamConnectionState: "online",
        });
    });

    it("does not claim Ready or governed execution when Core is unreachable and deduplicates the full-width banner", () => {
        useCortexStore.setState({ servicesStatusFailure: { kind: "unreachable", at: new Date().toISOString() } });

        render(<SomaHeader organizationName="Northstar" />);

        expect(screen.getByTestId("soma-header-status").getAttribute("data-reachability")).toBe("unreachable");
        expect(screen.getByText("Core API unreachable")).toBeDefined();
        expect(screen.queryByText("Ready")).toBeNull();
        expect(screen.queryByText("Governed execution enabled")).toBeNull();
        expect(screen.queryByText(/Soma cannot take requests/)).toBeNull();

        fireEvent.click(screen.getByTestId("soma-operational-status-toggle"));
        expect(screen.getByTestId("soma-operational-status-popover")).toBeDefined();
        expect(screen.getByText(/Governed execution unavailable until Core is reachable/)).toBeDefined();
        expect(screen.getByText(/uv run inv lifecycle\.up --frontend/)).toBeDefined();
    });

    it("shows a quiet checking pill before the first health check and reveals detail on click", () => {
        render(<SomaHeader />);

        expect(screen.getByText("Checking…")).toBeDefined();
        expect(screen.queryByTestId("soma-operational-status-popover")).toBeNull();

        fireEvent.click(screen.getByTestId("soma-operational-status-toggle"));
        expect(screen.getByText(/Confirming Core reachability/)).toBeDefined();
        expect(screen.queryByText("Governed execution enabled")).toBeNull();
    });

    it("shows a quiet Ready pill once Core is healthy and expands governed execution and context on click", () => {
        useCortexStore.setState({
            servicesStatusUpdatedAt: new Date().toISOString(),
            servicesStatus: [
                { name: "nats", status: "online" },
                { name: "postgres", status: "online" },
                { name: "cognitive", status: "online" },
            ],
        });

        render(<SomaHeader organizationName="Northstar" />);

        expect(screen.getByText("Ready")).toBeDefined();
        expect(screen.queryByTestId("soma-operational-status-popover")).toBeNull();

        fireEvent.click(screen.getByTestId("soma-operational-status-toggle"));
        expect(screen.getByTestId("soma-operational-status-popover")).toBeDefined();
        expect(screen.getByText("Governed execution enabled")).toBeDefined();
        expect(screen.getByText("Northstar")).toBeDefined();
    });
});
