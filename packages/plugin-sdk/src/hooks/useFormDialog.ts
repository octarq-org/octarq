import { useCallback, useState, type Dispatch, type SetStateAction } from "react";

export interface FormDialogState<T extends object> {
  form: T;
  setForm: Dispatch<SetStateAction<T>>;
  setField: <K extends keyof T>(key: K, value: T[K]) => void;
  reset: (next?: T) => void;
  submitting: boolean;
  run: (action: () => Promise<void>, onError: (error: unknown) => void) => Promise<void>;
}

export function useFormDialog<T extends object>(initial: T): FormDialogState<T> {
  const [form, setForm] = useState<T>(initial);
  const [submitting, setSubmitting] = useState(false);

  const setField = useCallback(<K extends keyof T>(key: K, value: T[K]) => {
    setForm((prev) => ({ ...prev, [key]: value }));
  }, []);

  const reset = useCallback((next?: T) => {
    setForm(next ?? initial);
  }, [initial]);

  const run = useCallback(async (action: () => Promise<void>, onError: (error: unknown) => void) => {
    setSubmitting(true);
    try {
      await action();
    } catch (error) {
      onError(error);
    } finally {
      setSubmitting(false);
    }
  }, []);

  return { form, setForm, setField, reset, submitting, run };
}
