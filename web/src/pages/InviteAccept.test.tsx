// @vitest-environment happy-dom
import { describe, expect, it, vi, afterEach } from "vitest";
import { screen, cleanup, waitFor, fireEvent } from "@testing-library/react";
import { api, ApiError } from "../api";
import InviteAcceptPage from "./InviteAccept";
import { renderWithProviders } from "../test/render";

function fillPasswords(password: string, confirmation: string) {
  fireEvent.change(screen.getByPlaceholderText(/at least 8 characters/i), { target: { value: password } });
  fireEvent.change(screen.getByPlaceholderText(/repeat new password/i), { target: { value: confirmation } });
}

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

function renderInviteAccept(path = "/invite/accept") {
  return renderWithProviders(<InviteAcceptPage />, {
    route: path,
    routePath: "/invite/accept",
  });
}

describe("InviteAcceptPage suite", () => {
  it("renders warning and disables submit button when token is missing", async () => {
    renderInviteAccept("/invite/accept");

    expect(await screen.findByText(/invalid or missing invitation link/i)).toBeTruthy();
    const submitBtn = screen.getByRole("button", { name: /activate account/i });
    expect(submitBtn.getAttribute("disabled")).not.toBeNull();
  });

  it("renders password inputs when valid invite token is provided", async () => {
    renderInviteAccept("/invite/accept?token=invite-token-123");

    expect(screen.queryByText(/invalid or missing invitation link/i)).toBeNull();
    expect(screen.getByText(/^new password$/i)).toBeTruthy();
    expect(screen.getByText(/^confirm password$/i)).toBeTruthy();
    expect(screen.getByPlaceholderText(/at least 8 characters/i)).toBeTruthy();
    expect(screen.getByPlaceholderText(/repeat new password/i)).toBeTruthy();
    const submitBtn = screen.getByRole("button", { name: /activate account/i });
    expect(submitBtn.getAttribute("disabled")).toBeNull();
  });

  it("validates password length is at least 8 characters", async () => {
    renderInviteAccept("/invite/accept?token=invite-token-123");

    fillPasswords("short", "short");
    fireEvent.click(screen.getByRole("button", { name: /activate account/i }));

    expect(await screen.findByText(/password must be at least 8 characters/i)).toBeTruthy();
  });

  it("validates that passwords match", async () => {
    renderInviteAccept("/invite/accept?token=invite-token-123");

    fillPasswords("password123", "password456");
    fireEvent.click(screen.getByRole("button", { name: /activate account/i }));

    expect(await screen.findByText(/passwords do not match/i)).toBeTruthy();
  });

  it("submits valid password and displays success state", async () => {
    renderInviteAccept("/invite/accept?token=valid-invite-abc");
    const acceptSpy = vi.spyOn(api, "acceptInvite").mockResolvedValue({ ok: true });

    fillPasswords("memberPassword123", "memberPassword123");
    fireEvent.click(screen.getByRole("button", { name: /activate account/i }));

    await waitFor(() => {
      expect(acceptSpy).toHaveBeenCalledWith("valid-invite-abc", "memberPassword123");
      expect(screen.getByText(/account activated/i)).toBeTruthy();
      expect(screen.getByText(/your account is active/i)).toBeTruthy();
    });
  });

  it("displays server error message when invite accept fails", async () => {
    renderInviteAccept("/invite/accept?token=expired-invite");
    vi.spyOn(api, "acceptInvite").mockRejectedValue(new ApiError(400, "Invitation token expired or invalid"));

    fillPasswords("memberPassword123", "memberPassword123");
    fireEvent.click(screen.getByRole("button", { name: /activate account/i }));

    expect(await screen.findByText("Invitation token expired or invalid")).toBeTruthy();
  });

  it("shows loading and disabled state while submitting", async () => {
    renderInviteAccept("/invite/accept?token=valid-invite");
    let resolveAccept!: (val: any) => void;
    vi.spyOn(api, "acceptInvite").mockImplementation(() => new Promise((resolve) => { resolveAccept = resolve; }));

    fillPasswords("memberPassword123", "memberPassword123");
    const submitBtn = screen.getByRole("button", { name: /activate account/i });
    fireEvent.click(submitBtn);

    await waitFor(() => {
      expect(submitBtn.getAttribute("disabled")).not.toBeNull();
      expect(screen.getByRole("button", { name: /activating account/i })).toBeTruthy();
    });

    resolveAccept({ ok: true });
  });
});
