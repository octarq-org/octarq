import { describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { I18nProvider } from "../../i18n";
import { FormDialog } from "./form-dialog";

describe("FormDialog", () => {
  it("submits the form and closes from the cancel button", () => {
    const onClose = vi.fn();
    const onSubmit = vi.fn((event: React.FormEvent<HTMLFormElement>) => event.preventDefault());
    render(
      <I18nProvider>
        <FormDialog
          title="Create item"
          onClose={onClose}
          onSubmit={onSubmit}
          submitLabel="Save"
          cancelLabel="Cancel"
        >
          <input name="name" defaultValue="alpha" />
        </FormDialog>
      </I18nProvider>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(onSubmit).toHaveBeenCalledTimes(1);

    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(onClose).toHaveBeenCalledTimes(1);
    cleanup();
  });

  it("shows the submitting label and blocks submit while busy", () => {
    render(
      <I18nProvider>
        <FormDialog
          title="Create item"
          onClose={() => {}}
          onSubmit={() => {}}
          submitLabel="Save"
          submittingLabel="Saving"
          cancelLabel="Cancel"
          submitting
        >
          <span>Body</span>
        </FormDialog>
      </I18nProvider>,
    );

    const submit = screen.getByRole("button", { name: "Saving" }) as HTMLButtonElement;
    expect(submit.disabled).toBe(true);
    cleanup();
  });

  it("honours a custom footer class without dropping the controls", () => {
    const { baseElement } = render(
      <I18nProvider>
        <FormDialog
          title="Create item"
          onClose={() => {}}
          onSubmit={() => {}}
          submitLabel="Save"
          cancelLabel="Cancel"
          footerClassName="flex justify-end gap-2.5"
        >
          <span>Body</span>
        </FormDialog>
      </I18nProvider>,
    );

    const cancel = screen.getByRole("button", { name: "Cancel" }) as HTMLButtonElement;
    expect(cancel.parentElement?.className).toBe("flex justify-end gap-2.5");
    expect(baseElement.textContent).toContain("Body");
    cleanup();
  });
});
