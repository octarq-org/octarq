// @vitest-environment happy-dom
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import * as ui from "@octarq/plugin-sdk";
import { api, ApiError, type ApprovalRequestSummary } from "../../api";
import { renderWithProviders } from "../../test/render";
import { ApprovalSettings } from "./approvals";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const pending: ApprovalRequestSummary = {
  id: 7,
  endpoint: "resource_tickets_delete",
  method: "DELETE",
  path: "/api/resources/tickets/42",
  status: "pending",
  requestedBy: 12,
  inputHash: "abc123",
  input: { id: 42, reason: "duplicate" },
  requestedAt: new Date(Date.now() - 60_000).toISOString(),
  expiresAt: new Date(Date.now() + 3_600_000).toISOString(),
};

function renderPage(role = "admin") {
  return renderWithProviders(<ApprovalSettings />, { role: { role, isInstanceAdmin: false } });
}

describe("ApprovalSettings", () => {
  it("shows the pending queue with the request input", async () => {
    const listSpy = vi.spyOn(api, "approvals").mockResolvedValue({ requests: [pending] });
    renderPage();

    expect(await screen.findByText("resource_tickets_delete")).toBeTruthy();
    expect(screen.getByText("/api/resources/tickets/42")).toBeTruthy();
    expect(screen.getByText("Requested by user #12")).toBeTruthy();
    expect(screen.getByText(/"reason": "duplicate"/)).toBeTruthy();
    expect(listSpy).toHaveBeenCalledWith("pending");
  });

  it("approves a request and shows the one-time token instructions", async () => {
    vi.spyOn(api, "approvals").mockResolvedValue({ requests: [pending] });
    const approveSpy = vi.spyOn(api, "approveApproval").mockResolvedValue({
      id: 7,
      token: "tok-once-123",
      expiresAt: new Date(Date.now() + 300_000).toISOString(),
    });
    const confirmSpy = vi.spyOn(ui, "confirmDialog").mockResolvedValue(true);
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, "clipboard", { value: { writeText }, configurable: true });
    const toastSpy = vi.spyOn(ui.toast, "success");
    renderPage();

    const approveButton = await screen.findByRole("button", { name: "Approve" });
    fireEvent.click(approveButton);

    await waitFor(() => expect(approveSpy).toHaveBeenCalledWith(7));
    expect(confirmSpy).toHaveBeenCalled();
    expect(screen.getByRole("dialog", { name: "Approval token issued" })).toBeTruthy();
    expect(screen.getAllByText(/X-Octarq-Approval-Token: tok-once-123/).length).toBeGreaterThan(0);
    expect(screen.getByText(/octarq\/approvalToken/)).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Copy token" }));
    await waitFor(() => expect(writeText).toHaveBeenCalledWith("tok-once-123"));
    expect(toastSpy).toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog", { name: "Approval token issued" })).toBeNull();
  });

  it("denies a request and refreshes the list", async () => {
    const listSpy = vi.spyOn(api, "approvals").mockResolvedValue({ requests: [pending] });
    const denySpy = vi.spyOn(api, "denyApproval").mockResolvedValue({ id: 7, status: "denied" });
    vi.spyOn(ui, "confirmDialog").mockResolvedValue(true);
    const toastSpy = vi.spyOn(ui.toast, "success");
    renderPage();

    fireEvent.click(await screen.findByRole("button", { name: "Deny" }));

    await waitFor(() => expect(denySpy).toHaveBeenCalledWith(7));
    expect(toastSpy).toHaveBeenCalledWith("Request denied.");
    await waitFor(() => expect(listSpy.mock.calls.length).toBeGreaterThan(1));
  });

  it("surfaces a load error and retries", async () => {
    const listSpy = vi.spyOn(api, "approvals")
      .mockRejectedValueOnce(new ApiError(503, "Approval service unavailable"))
      .mockResolvedValue({ requests: [] });
    renderPage();

    expect(await screen.findByText("Approval service unavailable")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));

    expect(await screen.findByText("No approval requests")).toBeTruthy();
    expect(listSpy).toHaveBeenCalledTimes(2);
  });

  it("shows an empty state when there are no requests", async () => {
    vi.spyOn(api, "approvals").mockResolvedValue({ requests: [] });
    renderPage();

    expect(await screen.findByText("No approval requests")).toBeTruthy();
    expect(screen.getByText(/Destructive actions that need approval appear here/)).toBeTruthy();
  });

  it("blocks members from opening the approval queue", async () => {
    const listSpy = vi.spyOn(api, "approvals").mockResolvedValue({ requests: [pending] });
    renderPage("member");

    expect(await screen.findByText(/Only workspace owners and admins can review approval requests/)).toBeTruthy();
    expect(listSpy).not.toHaveBeenCalled();
  });
});
