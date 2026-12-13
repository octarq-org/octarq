import type { FormEvent, ReactNode } from "react";
import { Button, type ButtonVariant } from "./button";
import { Modal } from "./modal";

export interface FormDialogProps {
  title: string;
  onClose: () => void;
  onSubmit: (event: FormEvent<HTMLFormElement>) => void;
  submitLabel: ReactNode;
  cancelLabel: ReactNode;
  children: ReactNode;
  submitting?: boolean;
  submittingLabel?: ReactNode;
  submitDisabled?: boolean;
  submitVariant?: ButtonVariant;
  cancelVariant?: ButtonVariant;
  footerClassName?: string;
  wide?: boolean;
  className?: string;
}

export function FormDialog({
  title,
  onClose,
  onSubmit,
  submitLabel,
  cancelLabel,
  children,
  submitting = false,
  submittingLabel,
  submitDisabled = false,
  submitVariant = "primary",
  cancelVariant = "ghost",
  footerClassName = "flex justify-end gap-2 border-t border-border pt-4",
  wide,
  className,
}: FormDialogProps) {
  return (
    <Modal title={title} onClose={onClose} wide={wide} className={className}>
      <form onSubmit={onSubmit} className="space-y-4">
        {children}
        <div className={footerClassName}>
          <Button type="button" variant={cancelVariant} onClick={onClose}>
            {cancelLabel}
          </Button>
          <Button type="submit" variant={submitVariant} disabled={submitDisabled || submitting}>
            {submitting ? submittingLabel ?? submitLabel : submitLabel}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
