import { useMemo, useState, type FormEvent } from "react";
import { Alert } from "../ui/primitives/alert";
import { Button } from "../ui/primitives/button";
import { Field } from "../ui/primitives/field";
import { FormDialog } from "../ui/primitives/form-dialog";
import { Input } from "../ui/primitives/input";
import { PageEmpty, PageShell } from "../ui/primitives/page-shell";
import { Select } from "../ui/primitives/select";
import { Skeleton } from "../ui/primitives/skeleton";
import { Table, TBody, TD, TH, THead, TR } from "../ui/primitives/table";
import { TablePagination } from "../ui/primitives/table-pagination";
import { Textarea } from "../ui/primitives/textarea";
import { useFormDialog } from "../hooks/useFormDialog";
import { resourceErrorMessage } from "./api";
import {
  useResourceBulk,
  useResourceCreate,
  useResourceDelete,
  useResourceList,
  useResourceSchema,
  useResourceUpdate,
} from "./hooks";
import type { ResourceField, ResourceRecord, ResourceSchema } from "./types";

export interface ResourcePageProps {
  resource: string;
  title?: string;
  description?: string;
  pageSize?: number;
  initialSort?: string;
  readOnly?: boolean;
}

function fieldLabel(field: ResourceField): string {
  return field.label ?? field.name;
}

function defaultFormValues(fields: ResourceField[]): Record<string, string> {
  const out: Record<string, string> = {};
  for (const field of fields) {
    if (field.readOnly) continue;
    out[field.name] = field.default ?? "";
  }
  return out;
}

function recordToFormValues(record: ResourceRecord | undefined, fields: ResourceField[]): Record<string, string> {
  const out: Record<string, string> = {};
  for (const field of fields) {
    if (field.readOnly) continue;
    const value = record?.[field.name];
    if (value === undefined || value === null) {
      out[field.name] = field.default ?? "";
    } else if (field.type === "json") {
      out[field.name] = JSON.stringify(value);
    } else if (typeof value === "boolean") {
      out[field.name] = value ? "true" : "false";
    } else {
      out[field.name] = String(value);
    }
  }
  return out;
}

function buildPayload(fields: ResourceField[], form: Record<string, string>): { values: Record<string, unknown>; error?: string } {
  const values: Record<string, unknown> = {};
  for (const field of fields) {
    if (field.readOnly) continue;
    const raw = form[field.name] ?? "";
    if (raw.trim() === "") {
      if (field.required) {
        return { values, error: `${fieldLabel(field)} is required.` };
      }
      continue;
    }
    if (field.type === "integer") {
      const n = Number(raw);
      if (!Number.isInteger(n)) return { values, error: `${fieldLabel(field)} must be a whole number.` };
      values[field.name] = n;
    } else if (field.type === "number") {
      const n = Number(raw);
      if (!Number.isFinite(n)) return { values, error: `${fieldLabel(field)} must be a number.` };
      values[field.name] = n;
    } else if (field.type === "boolean") {
      values[field.name] = raw === "true";
    } else if (field.type === "json") {
      try {
        values[field.name] = JSON.parse(raw) as unknown;
      } catch {
        return { values, error: `${fieldLabel(field)} must be valid JSON.` };
      }
    } else {
      values[field.name] = raw;
    }
  }
  return { values };
}

function formatCell(value: unknown): string {
  if (value === null || value === undefined) return "—";
  if (typeof value === "boolean") return value ? "Yes" : "No";
  if (typeof value === "object") return JSON.stringify(value);
  return String(value);
}

function filterValueFor(field: ResourceField, raw: string): unknown {
  if (field.type === "integer") return Number.parseInt(raw, 10);
  if (field.type === "number") return Number(raw);
  if (field.type === "boolean") return raw === "true";
  return raw;
}

function FieldControl({
  field,
  value,
  onChange,
}: {
  field: ResourceField;
  value: string;
  onChange: (value: string) => void;
}) {
  if (field.options && field.options.length > 0) {
    const options = [
      ...(field.required ? [] : [{ value: "", label: "—" }]),
      ...field.options.map((option) => ({ value: option, label: option })),
    ];
    return <Select aria-label={fieldLabel(field)} value={value} onValueChange={onChange} options={options} />;
  }
  if (field.type === "boolean") {
    return (
      <Select
        aria-label={fieldLabel(field)}
        value={value}
        onValueChange={onChange}
        options={[
          { value: "", label: "—" },
          { value: "true", label: "Yes" },
          { value: "false", label: "No" },
        ]}
      />
    );
  }
  if (field.type === "text" || field.type === "json") {
    return (
      <Textarea
        aria-label={fieldLabel(field)}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        rows={field.type === "json" ? 5 : 4}
      />
    );
  }
  return (
    <Input
      aria-label={fieldLabel(field)}
      type={field.type === "integer" || field.type === "number" ? "number" : "text"}
      step={field.type === "number" ? "any" : undefined}
      value={value}
      onChange={(event) => onChange(event.target.value)}
    />
  );
}

function FilterControl({
  field,
  value,
  onChange,
}: {
  field: ResourceField;
  value: string;
  onChange: (value: string) => void;
}) {
  const label = `Filter by ${fieldLabel(field)}`;
  if (field.options && field.options.length > 0) {
    return (
      <Select
        aria-label={label}
        value={value}
        onValueChange={onChange}
        options={[{ value: "", label: "All" }, ...field.options.map((option) => ({ value: option, label: option }))]}
      />
    );
  }
  if (field.type === "boolean") {
    return (
      <Select
        aria-label={label}
        value={value}
        onValueChange={onChange}
        options={[
          { value: "", label: "All" },
          { value: "true", label: "Yes" },
          { value: "false", label: "No" },
        ]}
      />
    );
  }
  return (
    <Input
      aria-label={label}
      inputMode={field.type === "integer" || field.type === "number" ? "numeric" : undefined}
      placeholder={fieldLabel(field)}
      value={value}
      onChange={(event) => onChange(event.target.value)}
    />
  );
}

type EditorState = { mode: "create" } | { mode: "edit"; record: ResourceRecord };
type ConfirmState = { kind: "delete"; id: string } | { kind: "bulk" };

export function ResourcePage({
  resource,
  title,
  description,
  pageSize: initialPageSize = 20,
  initialSort = "",
  readOnly = false,
}: ResourcePageProps) {
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(initialPageSize);
  const [sort, setSort] = useState(initialSort);
  const [q, setQ] = useState("");
  const [filters, setFilters] = useState<Record<string, string>>({});
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [editor, setEditor] = useState<EditorState | null>(null);
  const [confirm, setConfirm] = useState<ConfirmState | null>(null);
  const [dialogError, setDialogError] = useState<string | null>(null);
  const form = useFormDialog<Record<string, string>>({});

  const schemaQuery = useResourceSchema(resource);
  const schema: ResourceSchema | undefined = schemaQuery.data;
  const fields = useMemo(() => schema?.fields ?? [], [schema]);

  const filterObject = useMemo(() => {
    const out: Record<string, unknown> = {};
    for (const field of fields) {
      const raw = filters[field.name];
      if (raw === undefined || raw.trim() === "") continue;
      out[field.name] = filterValueFor(field, raw);
    }
    return out;
  }, [fields, filters]);

  const params = useMemo(
    () => ({
      page,
      pageSize,
      sort: sort.trim() === "" ? undefined : sort,
      q: q.trim() === "" ? undefined : q.trim(),
      filter: Object.keys(filterObject).length === 0 ? undefined : filterObject,
    }),
    [page, pageSize, sort, q, filterObject],
  );
  const listQuery = useResourceList(resource, params);
  const createMutation = useResourceCreate(resource);
  const updateMutation = useResourceUpdate(resource);
  const deleteMutation = useResourceDelete(resource);
  const bulkMutation = useResourceBulk(resource);

  const label = schema?.label ?? "Record";
  const plural = schema?.pluralLabel ?? `${label}s`;
  const rows = listQuery.data?.items ?? [];
  const total = listQuery.data?.total ?? 0;
  const pageCount = Math.max(1, Math.ceil(total / pageSize));
  const filterableFields = fields.filter((field) => field.filterable && !field.readOnly);
  const columns = useMemo(() => {
    const marked = fields.filter((field) => field.listColumn);
    const chosen = marked.length > 0 ? marked : fields.slice(0, 4);
    return chosen.length > 0 ? chosen : fields;
  }, [fields]);
  const editableFields = fields.filter((field) => !field.readOnly);

  const openCreate = () => {
    setDialogError(null);
    form.reset(defaultFormValues(fields));
    setEditor({ mode: "create" });
  };

  const openEdit = (record: ResourceRecord) => {
    setDialogError(null);
    form.reset(recordToFormValues(record, fields));
    setEditor({ mode: "edit", record });
  };

  const openConfirm = (next: ConfirmState) => {
    setDialogError(null);
    setConfirm(next);
  };

  const changeFilter = (name: string, value: string) => {
    setFilters((prev) => ({ ...prev, [name]: value }));
    setPage(1);
  };

  const toggleSort = (name: string) => {
    setSort((prev) => (prev === name ? `-${name}` : name));
    setPage(1);
  };

  const toggleRow = (id: string) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const toggleAll = () => {
    setSelected((prev) => {
      const everySelected = rows.length > 0 && rows.every((row) => prev.has(String(row.id)));
      if (everySelected) return new Set();
      return new Set(rows.map((row) => String(row.id)));
    });
  };

  const onSubmitEditor = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!editor) return;
    const parsed = buildPayload(fields, form.form);
    if (parsed.error) {
      setDialogError(parsed.error);
      return;
    }
    setDialogError(null);
    void form.run(
      async () => {
        if (editor.mode === "create") {
          await createMutation.mutateAsync(parsed.values);
        } else {
          await updateMutation.mutateAsync({ id: String(editor.record.id), values: parsed.values });
        }
        setEditor(null);
      },
      (error: unknown) => setDialogError(resourceErrorMessage(error)),
    );
  };

  const onSubmitConfirm = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!confirm) return;
    setDialogError(null);
    void form.run(
      async () => {
        if (confirm.kind === "delete") {
          await deleteMutation.mutateAsync(confirm.id);
        } else {
          await bulkMutation.mutateAsync({ action: "delete", ids: Array.from(selected) });
          setSelected(new Set());
        }
        setConfirm(null);
      },
      (error: unknown) => setDialogError(resourceErrorMessage(error)),
    );
  };

  return (
    <PageShell
      title={title ?? plural}
      description={description ?? schema?.description}
      action={
        readOnly ? undefined : (
          <Button type="button" onClick={openCreate} disabled={schema === undefined}>
            New {label}
          </Button>
        )
      }
    >
      {schemaQuery.isError ? (
        <Alert variant="danger">{resourceErrorMessage(schemaQuery.error)}</Alert>
      ) : schemaQuery.isPending ? (
        <div className="space-y-2" aria-label="Loading resource">
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-32 w-full" />
        </div>
      ) : (
        <div className="space-y-4">
          <div className="flex flex-wrap items-end gap-3">
            <div className="w-56">
              <Input
                aria-label="Search"
                placeholder={`Search ${plural}`}
                value={q}
                onChange={(event) => {
                  setQ(event.target.value);
                  setPage(1);
                }}
              />
            </div>
            {filterableFields.map((field) => (
              <div key={field.name} className="w-48">
                <FilterControl
                  field={field}
                  value={filters[field.name] ?? ""}
                  onChange={(value) => changeFilter(field.name, value)}
                />
              </div>
            ))}
          </div>

          {!readOnly && selected.size > 0 ? (
            <div className="flex items-center gap-3">
              <span className="text-[13px] text-muted-foreground">{selected.size} selected</span>
              <Button type="button" variant="danger" size="sm" onClick={() => openConfirm({ kind: "bulk" })}>
                Delete selected
              </Button>
            </div>
          ) : null}

          {listQuery.isError ? (
            <Alert variant="danger">{resourceErrorMessage(listQuery.error)}</Alert>
          ) : listQuery.isPending ? (
            <div className="space-y-2" aria-label="Loading records">
              <Skeleton className="h-10 w-full" />
              <Skeleton className="h-10 w-full" />
              <Skeleton className="h-10 w-full" />
            </div>
          ) : rows.length === 0 ? (
            <PageEmpty
              title={`No ${plural.toLowerCase()} found`}
              detail="Adjust the search or filters, or create the first record."
              action={
                readOnly ? undefined : (
                  <Button type="button" onClick={openCreate}>
                    New {label}
                  </Button>
                )
              }
            />
          ) : (
            <div className="overflow-hidden rounded-[var(--radius)] border border-border">
              <Table>
                <THead>
                  <TR>
                    {!readOnly ? (
                      <TH className="w-10">
                        <input
                          type="checkbox"
                          aria-label="Select all records"
                          checked={rows.length > 0 && rows.every((row) => selected.has(String(row.id)))}
                          onChange={toggleAll}
                        />
                      </TH>
                    ) : null}
                    {columns.map((field) => {
                      const active = sort === field.name ? "ascending" : sort === `-${field.name}` ? "descending" : "none";
                      const marker = active === "ascending" ? " ↑" : active === "descending" ? " ↓" : "";
                      return (
                        <TH key={field.name} aria-sort={active}>
                          {field.sortable ? (
                            <button
                              type="button"
                              aria-label={`Sort by ${fieldLabel(field)}`}
                              className="cursor-pointer uppercase"
                              onClick={() => toggleSort(field.name)}
                            >
                              {fieldLabel(field)}
                              {marker}
                            </button>
                          ) : (
                            fieldLabel(field)
                          )}
                        </TH>
                      );
                    })}
                    {!readOnly ? <TH>Actions</TH> : null}
                  </TR>
                </THead>
                <TBody>
                  {rows.map((record) => {
                    const id = String(record.id);
                    return (
                      <TR key={id}>
                        {!readOnly ? (
                          <TD>
                            <input
                              type="checkbox"
                              aria-label={`Select ${id}`}
                              checked={selected.has(id)}
                              onChange={() => toggleRow(id)}
                            />
                          </TD>
                        ) : null}
                        {columns.map((field) => (
                          <TD key={field.name}>{formatCell(record[field.name])}</TD>
                        ))}
                        {!readOnly ? (
                          <TD>
                            <div className="flex gap-2">
                              <Button type="button" variant="subtle" size="sm" onClick={() => openEdit(record)}>
                                Edit
                              </Button>
                              <Button type="button" variant="danger" size="sm" onClick={() => openConfirm({ kind: "delete", id })}>
                                Delete
                              </Button>
                            </div>
                          </TD>
                        ) : null}
                      </TR>
                    );
                  })}
                </TBody>
              </Table>
              <TablePagination
                page={page}
                pageSize={pageSize}
                total={total}
                pageCount={pageCount}
                onPageChange={setPage}
                onPageSizeChange={(size) => {
                  setPageSize(size);
                  setPage(1);
                }}
              />
            </div>
          )}
        </div>
      )}

      {editor ? (
        <FormDialog
          title={editor.mode === "create" ? `New ${label}` : `Edit ${label}`}
          onClose={() => setEditor(null)}
          onSubmit={onSubmitEditor}
          submitLabel="Save"
          submittingLabel="Saving…"
          cancelLabel="Cancel"
          submitting={form.submitting}
        >
          {dialogError ? <Alert variant="danger">{dialogError}</Alert> : null}
          {editableFields.map((field) => (
            <Field key={field.name} label={`${fieldLabel(field)}${field.required ? " *" : ""}`}>
              <FieldControl
                field={field}
                value={form.form[field.name] ?? ""}
                onChange={(value) => form.setField(field.name, value)}
              />
            </Field>
          ))}
        </FormDialog>
      ) : null}

      {confirm ? (
        <FormDialog
          title={confirm.kind === "delete" ? `Delete ${label}?` : `Delete ${selected.size} records?`}
          onClose={() => setConfirm(null)}
          onSubmit={onSubmitConfirm}
          submitLabel="Delete"
          submittingLabel="Deleting…"
          cancelLabel="Cancel"
          submitting={form.submitting}
          submitVariant="danger"
        >
          {dialogError ? <Alert variant="danger">{dialogError}</Alert> : null}
          <p className="text-[13px] text-muted-foreground">
            {confirm.kind === "delete" ? "This record is removed permanently." : "The selected records are removed permanently."}
          </p>
        </FormDialog>
      ) : null}
    </PageShell>
  );
}
