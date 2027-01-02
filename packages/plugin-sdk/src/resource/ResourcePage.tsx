import { useMemo, useState, type ChangeEvent, type FormEvent, type ReactNode } from "react";
import { Alert } from "../ui/primitives/alert";
import { Button, type ButtonVariant } from "../ui/primitives/button";
import { Field } from "../ui/primitives/field";
import { FormDialog } from "../ui/primitives/form-dialog";
import { Input } from "../ui/primitives/input";
import { PageEmpty, PageShell } from "../ui/primitives/page-shell";
import { Select, type SelectOption } from "../ui/primitives/select";
import { Skeleton } from "../ui/primitives/skeleton";
import { Table, TBody, TD, TH, THead, TR } from "../ui/primitives/table";
import { TablePagination } from "../ui/primitives/table-pagination";
import { Textarea } from "../ui/primitives/textarea";
import { useToast } from "../ui/toast";
import { useFormDialog } from "../hooks/useFormDialog";
import { useI18n, type TFunc } from "../i18n";
import { ResourceApiError } from "./api";
import {
  useResourceAction,
  useResourceBulk,
  useResourceCreate,
  useResourceDelete,
  useResourceList,
  useResourceSchema,
  useResourceUpdate,
} from "./hooks";
import { useRelationLabels, type RelationLabelMap } from "./relationLabels";
import type { ResourceAction, ResourceField, ResourceRecord, ResourceRelation, ResourceSchema } from "./types";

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

function localizeResourceError(error: unknown, t: TFunc): string {
  if (error instanceof ResourceApiError) return error.message;
  if (error instanceof Error && error.message.trim() !== "") return error.message;
  return t("resource.requestFailed");
}

type FormFieldValue = string | string[];

function isArrayField(field: ResourceField): boolean {
  return field.type === "multiselect" || Boolean(field.relation?.many);
}

function defaultFormValues(fields: ResourceField[]): Record<string, FormFieldValue> {
  const out: Record<string, FormFieldValue> = {};
  for (const field of fields) {
    if (field.readOnly) continue;
    out[field.name] = isArrayField(field) ? [] : (field.default ?? "");
  }
  return out;
}

const MAX_TAGS_COUNT = 32;
const MAX_TAG_LENGTH = 50;
const MAX_DECIMAL_INT_DIGITS = 18;
const MAX_DECIMAL_FRAC_DIGITS = 6;
const HEX_COLOR_RE = /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/;
const DATE_ISO_RE = /^\d{4}-\d{2}-\d{2}$/;
const TIME_24H_RE = /^(\d{2}):(\d{2})(?::(\d{2}))?$/;

function parseTagsInput(raw: string): string[] {
  return raw
    .split(",")
    .map((token) => token.trim())
    .filter((token) => token !== "");
}

function normalizePickerColor(raw: string): string {
  const trimmed = raw.trim();
  if (/^#[0-9a-fA-F]{6}$/.test(trimmed)) return trimmed.toLowerCase();
  if (/^#[0-9a-fA-F]{3}$/.test(trimmed)) {
    const r = trimmed[1];
    const g = trimmed[2];
    const b = trimmed[3];
    return `#${r}${r}${g}${g}${b}${b}`.toLowerCase();
  }
  return "#000000";
}

function isSafeHttpUrl(raw: string): boolean {
  const trimmed = raw.trim();
  if (trimmed === "" || /[\s\u0000-\u001f\u007f]/.test(trimmed)) return false;
  try {
    const parsed = new URL(trimmed);
    if (parsed.protocol !== "http:" && parsed.protocol !== "https:") return false;
    if (!parsed.hostname) return false;
    if (parsed.username !== "" || parsed.password !== "") return false;
    return true;
  } catch {
    return false;
  }
}

function isValidEmailInput(raw: string): boolean {
  const trimmed = raw.trim();
  if (trimmed === "" || trimmed.length > 254 || /[\s<>]/.test(trimmed)) return false;
  const at = trimmed.lastIndexOf("@");
  return at > 0 && at < trimmed.length - 1;
}

function isValidDateInput(raw: string): boolean {
  const trimmed = raw.trim();
  if (!DATE_ISO_RE.test(trimmed)) return false;
  const [yearStr, monthStr, dayStr] = trimmed.split("-");
  const year = Number(yearStr);
  const month = Number(monthStr);
  const day = Number(dayStr);
  const d = new Date(Date.UTC(year, month - 1, day));
  return d.getUTCFullYear() === year && d.getUTCMonth() === month - 1 && d.getUTCDate() === day;
}

function isValidTimeInput(raw: string): boolean {
  const trimmed = raw.trim();
  const match = TIME_24H_RE.exec(trimmed);
  if (!match) return false;
  const hh = Number(match[1]);
  const mm = Number(match[2]);
  const ss = match[3] !== undefined ? Number(match[3]) : 0;
  return hh >= 0 && hh <= 23 && mm >= 0 && mm <= 59 && ss >= 0 && ss <= 59;
}

function canonicalizeDecimalInput(raw: string): string | null {
  const trimmed = raw.trim();
  if (trimmed === "") return null;
  let neg = false;
  let body = trimmed;
  if (body.startsWith("-")) {
    neg = true;
    body = body.slice(1);
  } else if (body.startsWith("+")) {
    body = body.slice(1);
  }
  if (body === "") return null;
  const dot = body.indexOf(".");
  let intPart = body;
  let fracPart = "";
  if (dot !== -1) {
    intPart = body.slice(0, dot);
    fracPart = body.slice(dot + 1);
    if (fracPart.length === 0 || fracPart.length > MAX_DECIMAL_FRAC_DIGITS || !/^\d+$/.test(fracPart)) {
      return null;
    }
  }
  if (intPart.length === 0 || intPart.length > MAX_DECIMAL_INT_DIGITS || !/^\d+$/.test(intPart)) {
    return null;
  }
  intPart = intPart.replace(/^0+/, "") || "0";
  fracPart = fracPart.replace(/0+$/, "");
  if (intPart === "0" && fracPart === "") return "0";
  const prefix = neg ? "-" : "";
  return fracPart === "" ? `${prefix}${intPart}` : `${prefix}${intPart}.${fracPart}`;
}

function recordToFormValues(record: ResourceRecord | undefined, fields: ResourceField[]): Record<string, FormFieldValue> {
  const out: Record<string, FormFieldValue> = {};
  for (const field of fields) {
    if (field.readOnly) continue;
    const value = record?.[field.name];
    if (isArrayField(field)) {
      out[field.name] = Array.isArray(value) ? value.map((item) => String(item)) : [];
    } else if (value === undefined || value === null) {
      out[field.name] = field.default ?? "";
    } else if (field.type === "tags") {
      out[field.name] = Array.isArray(value) ? value.map((item) => String(item)).join(", ") : String(value);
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

function buildPayload(
  fields: ResourceField[],
  form: Record<string, FormFieldValue>,
  t: TFunc,
  initialRecord?: ResourceRecord,
): { values: Record<string, unknown>; error?: string } {
  const values: Record<string, unknown> = {};
  for (const field of fields) {
    if (field.readOnly) continue;
    const rawValue = form[field.name];
    if (field.type === "multiselect") {
      const selected = Array.isArray(rawValue) ? rawValue : [];
      if (selected.length === 0) {
        if (field.required) {
          return { values, error: t("resource.validation.required", { field: fieldLabel(field) }) };
        }
        if (initialRecord) {
          const prev = initialRecord[field.name];
          if (Array.isArray(prev) && prev.length > 0) {
            values[field.name] = [];
          }
        }
        continue;
      }
      const allowed = new Set(field.options ?? []);
      const seen = new Set<string>();
      for (const option of selected) {
        if (!allowed.has(option)) {
          return { values, error: t("resource.validation.multiselectOption", { field: fieldLabel(field) }) };
        }
        seen.add(option);
      }
      values[field.name] = Array.from(seen);
      continue;
    }
    if (field.relation?.many) {
      const selected = Array.isArray(rawValue)
        ? rawValue.map((item) => item.trim()).filter((item) => item !== "")
        : [];
      if (selected.length === 0) {
        if (field.required) {
          return { values, error: t("resource.validation.required", { field: fieldLabel(field) }) };
        }
        if (initialRecord) {
          const prev = initialRecord[field.name];
          if (Array.isArray(prev) && prev.length > 0) {
            values[field.name] = [];
          }
        }
        continue;
      }
      const seen = new Set<string>();
      for (const id of selected) {
        if (seen.has(id)) {
          return { values, error: t("resource.validation.relationManyDuplicate", { field: fieldLabel(field) }) };
        }
        seen.add(id);
      }
      values[field.name] = selected;
      continue;
    }
    const raw = typeof rawValue === "string" ? rawValue : "";
    if (field.type === "tags") {
      const tokens = parseTagsInput(raw);
      if (tokens.length === 0) {
        if (field.required) {
          return { values, error: t("resource.validation.required", { field: fieldLabel(field) }) };
        }
        if (initialRecord) {
          const prev = initialRecord[field.name];
          if (Array.isArray(prev) && prev.length > 0) {
            values[field.name] = [];
          }
        }
        continue;
      }
      if (tokens.length > MAX_TAGS_COUNT) {
        return { values, error: t("resource.validation.tagsMaxCount", { field: fieldLabel(field) }) };
      }
      const seen = new Set<string>();
      for (const token of tokens) {
        if (Array.from(token).length > MAX_TAG_LENGTH) {
          return { values, error: t("resource.validation.tagsMaxLength", { field: fieldLabel(field) }) };
        }
        if (seen.has(token)) {
          return { values, error: t("resource.validation.tagsDuplicate", { field: fieldLabel(field) }) };
        }
        seen.add(token);
      }
      values[field.name] = tokens;
      continue;
    }
    if (raw.trim() === "") {
      if (field.required) {
        return { values, error: t("resource.validation.required", { field: fieldLabel(field) }) };
      }
      if (
        (
          field.type === "file" ||
          field.type === "rich-text" ||
          field.type === "email" ||
          field.type === "url" ||
          field.type === "date" ||
          field.type === "time" ||
          field.type === "decimal" ||
          field.type === "color" ||
          Boolean(field.relation)
        ) &&
        initialRecord
      ) {
        const prev = initialRecord[field.name];
        if (prev !== null && prev !== undefined && String(prev).trim() !== "") {
          values[field.name] = "";
        }
      }
      continue;
    }
    if (field.type === "integer") {
      const n = Number(raw);
      if (!Number.isInteger(n)) return { values, error: t("resource.validation.integer", { field: fieldLabel(field) }) };
      values[field.name] = n;
    } else if (field.type === "number") {
      const n = Number(raw);
      if (!Number.isFinite(n)) return { values, error: t("resource.validation.number", { field: fieldLabel(field) }) };
      values[field.name] = n;
    } else if (field.type === "boolean") {
      values[field.name] = raw === "true";
    } else if (field.type === "json") {
      try {
        values[field.name] = JSON.parse(raw) as unknown;
      } catch {
        return { values, error: t("resource.validation.json", { field: fieldLabel(field) }) };
      }
    } else if (field.type === "email") {
      const trimmed = raw.trim();
      if (!isValidEmailInput(trimmed)) return { values, error: t("resource.validation.email", { field: fieldLabel(field) }) };
      values[field.name] = trimmed;
    } else if (field.type === "url") {
      const trimmed = raw.trim();
      if (!isSafeHttpUrl(trimmed)) return { values, error: t("resource.validation.url", { field: fieldLabel(field) }) };
      values[field.name] = trimmed;
    } else if (field.type === "date") {
      const trimmed = raw.trim();
      if (!isValidDateInput(trimmed)) return { values, error: t("resource.validation.date", { field: fieldLabel(field) }) };
      values[field.name] = trimmed;
    } else if (field.type === "time") {
      const trimmed = raw.trim();
      if (!isValidTimeInput(trimmed)) return { values, error: t("resource.validation.time", { field: fieldLabel(field) }) };
      values[field.name] = trimmed;
    } else if (field.type === "decimal") {
      const canonical = canonicalizeDecimalInput(raw);
      if (canonical === null) return { values, error: t("resource.validation.decimal", { field: fieldLabel(field) }) };
      values[field.name] = canonical;
    } else if (field.type === "color") {
      const trimmed = raw.trim();
      if (!HEX_COLOR_RE.test(trimmed)) return { values, error: t("resource.validation.color", { field: fieldLabel(field) }) };
      values[field.name] = normalizePickerColor(trimmed);
    } else {
      values[field.name] = raw;
    }
  }
  return { values };
}

function stripHtmlToText(html: string): string {
  if (html.trim() === "") return "";
  let text = html;
  if (typeof DOMParser !== "undefined") {
    const doc = new DOMParser().parseFromString(html, "text/html");
    text = doc.body.textContent ?? "";
  } else {
    text = html.replace(/<[^>]*>/g, " ");
  }
  const normalized = text.replace(/\s+/g, " ").trim();
  if (normalized.length <= 80) return normalized;
  return `${normalized.slice(0, 80)}…`;
}

function formatCell(field: ResourceField, value: unknown, t: TFunc, relationLabels?: RelationLabelMap): ReactNode {
  if (value === null || value === undefined) return "—";
  if (field.type === "rich-text") {
    const preview = stripHtmlToText(String(value));
    return preview === "" ? "—" : preview;
  }
  if (field.type === "file") {
    const id = String(value).trim();
    if (id === "") return "—";
    return (
      <a
        href={`/api/files/${encodeURIComponent(id)}/download`}
        target="_blank"
        rel="noopener noreferrer"
        className="underline"
      >
        #{id}
      </a>
    );
  }
  if (field.relation?.many) {
    const fieldLabels = relationLabels?.get(field.name);
    if (Array.isArray(value)) {
      const items = value
        .map((item) => String(item).trim())
        .filter((item) => item !== "")
        .map((id) => fieldLabels?.get(id) ?? id);
      return items.length === 0 ? "—" : items.join(", ");
    }
    const text = String(value).trim();
    return text === "" ? "—" : (fieldLabels?.get(text) ?? text);
  }
  if (field.relation) {
    const id = String(value).trim();
    if (id === "") return "—";
    return relationLabels?.get(field.name)?.get(id) ?? id;
  }
  if (field.type === "tags" || field.type === "multiselect") {
    if (Array.isArray(value)) {
      const items = value.map((item) => String(item).trim()).filter((item) => item !== "");
      return items.length === 0 ? "—" : items.join(", ");
    }
    const text = String(value).trim();
    return text === "" ? "—" : text;
  }
  if (field.type === "color") {
    const hex = String(value).trim();
    if (hex === "") return "—";
    return (
      <span className="inline-flex items-center gap-2">
        <span
          aria-hidden="true"
          className="inline-block h-3.5 w-3.5 rounded-sm border border-border"
          style={{ backgroundColor: hex }}
        />
        <span className="font-mono text-[13px]">{hex}</span>
      </span>
    );
  }
  if (field.type === "url") {
    const rawUrl = String(value).trim();
    if (rawUrl === "") return "—";
    if (isSafeHttpUrl(rawUrl)) {
      return (
        <a href={rawUrl} target="_blank" rel="noopener noreferrer" className="underline">
          {rawUrl}
        </a>
      );
    }
    return rawUrl;
  }
  if (field.type === "email" || field.type === "date" || field.type === "time" || field.type === "decimal") {
    const text = String(value).trim();
    return text === "" ? "—" : text;
  }
  if (typeof value === "boolean") return value ? t("resource.yes") : t("resource.no");
  if (typeof value === "object") return JSON.stringify(value);
  return String(value);
}

function filterValueFor(field: ResourceField, raw: string): unknown {
  if (field.type === "integer") return Number.parseInt(raw, 10);
  if (field.type === "number") return Number(raw);
  if (field.type === "boolean") return raw === "true";
  return raw;
}

function actionButtonVariant(variant?: ResourceAction["variant"]): ButtonVariant {
  if (variant === "destructive") return "danger";
  if (variant === "outline") return "outline";
  return "primary";
}

function RelationFieldControl({
  field,
  relation,
  value,
  onChange,
  t,
}: {
  field: ResourceField;
  relation: ResourceRelation;
  value: FormFieldValue;
  onChange: (value: FormFieldValue) => void;
  t: TFunc;
}) {
  const listQuery = useResourceList(relation.resource, { pageSize: 200 });
  const items = listQuery.data?.items ?? [];

  if (relation.many) {
    const selected = Array.isArray(value) ? value : [];
    const selectedSet = new Set(selected);
    const options: Array<{ value: string; label: string }> = items.map((item) => {
      const id = String(item.id);
      const rawLabel = item[relation.labelField];
      const label = rawLabel != null && String(rawLabel).trim() !== "" ? String(rawLabel) : id;
      return { value: id, label };
    });
    for (const id of selected) {
      if (!options.some((opt) => opt.value === id)) {
        options.push({ value: id, label: id });
      }
    }
    const toggle = (id: string) => {
      const next = selectedSet.has(id) ? selected.filter((item) => item !== id) : [...selected, id];
      onChange(next);
    };
    return (
      <div
        role="group"
        aria-label={fieldLabel(field)}
        className="max-h-48 space-y-1.5 overflow-y-auto rounded-[var(--radius)] border border-border p-2.5"
      >
        {listQuery.isPending ? (
          <p className="text-[12px] text-muted-foreground">{t("resource.relationLoading")}</p>
        ) : listQuery.isError ? (
          <p className="text-[12px] text-destructive">{t("resource.relationError")}</p>
        ) : options.length === 0 ? (
          <p className="text-[12px] text-muted-foreground">{t("resource.relationEmpty")}</p>
        ) : (
          options.map((opt) => (
            <label key={opt.value} className="flex cursor-pointer items-center gap-2 text-[13px]">
              <input
                type="checkbox"
                checked={selectedSet.has(opt.value)}
                onChange={() => toggle(opt.value)}
              />
              <span>{opt.label}</span>
            </label>
          ))
        )}
      </div>
    );
  }

  const singleValue = typeof value === "string" ? value : "";
  const options: SelectOption[] = [];
  if (!field.required) {
    options.push({ value: "", label: "—" });
  }
  if (listQuery.isPending) {
    options.push({ value: "__loading__", label: t("resource.relationLoading"), disabled: true });
  } else if (listQuery.isError) {
    options.push({ value: "__error__", label: t("resource.relationError"), disabled: true });
  } else if (items.length === 0) {
    options.push({ value: "__empty__", label: t("resource.relationEmpty"), disabled: true });
  } else {
    for (const item of items) {
      const id = String(item.id);
      const rawLabel = item[relation.labelField];
      const label = rawLabel != null && String(rawLabel).trim() !== "" ? String(rawLabel) : id;
      options.push({ value: id, label });
    }
  }
  if (singleValue !== "" && !options.some((opt) => opt.value === singleValue)) {
    options.push({ value: singleValue, label: singleValue });
  }
  const placeholder = listQuery.isPending
    ? t("resource.relationLoading")
    : listQuery.isError
      ? t("resource.relationError")
      : items.length === 0
        ? t("resource.relationEmpty")
        : undefined;
  return (
    <Select
      aria-label={fieldLabel(field)}
      value={singleValue}
      onValueChange={onChange}
      options={options}
      placeholder={placeholder}
    />
  );
}

function MultiselectFieldControl({
  field,
  value,
  onChange,
  t,
}: {
  field: ResourceField;
  value: string[];
  onChange: (value: string[]) => void;
  t: TFunc;
}) {
  const options = field.options ?? [];
  const selectedSet = new Set(value);
  const toggle = (option: string) => {
    const next = selectedSet.has(option) ? value.filter((item) => item !== option) : [...value, option];
    onChange(next);
  };
  return (
    <div
      role="group"
      aria-label={fieldLabel(field)}
      className="space-y-1.5 rounded-[var(--radius)] border border-border p-2.5"
    >
      {options.length === 0 ? (
        <p className="text-[12px] text-muted-foreground">{t("resource.relationEmpty")}</p>
      ) : (
        options.map((option) => (
          <label key={option} className="flex cursor-pointer items-center gap-2 text-[13px]">
            <input
              type="checkbox"
              checked={selectedSet.has(option)}
              onChange={() => toggle(option)}
            />
            <span>{option}</span>
          </label>
        ))
      )}
    </div>
  );
}

interface UploadFilePayload {
  file?: {
    id?: number | string;
    name?: string;
    size?: number;
    contentType?: string;
  };
  detail?: string;
  message?: string;
  error?: string;
}

function FileFieldControl({
  field,
  value,
  onChange,
  t,
}: {
  field: ResourceField;
  value: string;
  onChange: (value: string) => void;
  t: TFunc;
}) {
  const toast = useToast();
  const [uploading, setUploading] = useState(false);
  const [fileName, setFileName] = useState("");
  const [error, setError] = useState<string | null>(null);

  const handleFileChange = async (event: ChangeEvent<HTMLInputElement>) => {
    const picked = event.target.files?.[0];
    if (!picked) return;
    setUploading(true);
    setError(null);
    try {
      const body = new FormData();
      body.append("file", picked);
      const response = await fetch("/api/files/upload", {
        method: "POST",
        body,
        credentials: "include",
      });
      let payload: UploadFilePayload | undefined;
      try {
        payload = (await response.json()) as UploadFilePayload;
      } catch {
        payload = undefined;
      }
      if (!response.ok) {
        const message =
          (typeof payload?.detail === "string" && payload.detail.trim() !== "" ? payload.detail : undefined) ??
          (typeof payload?.message === "string" && payload.message.trim() !== "" ? payload.message : undefined) ??
          (typeof payload?.error === "string" && payload.error.trim() !== "" ? payload.error : undefined) ??
          t("resource.fileUploadFailed");
        setError(message);
        toast.error(message);
        return;
      }
      const uploaded = payload?.file;
      if (!uploaded || uploaded.id === undefined || uploaded.id === null || String(uploaded.id).trim() === "") {
        const message = t("resource.fileUploadFailed");
        setError(message);
        toast.error(message);
        return;
      }
      onChange(String(uploaded.id));
      setFileName(typeof uploaded.name === "string" && uploaded.name.trim() !== "" ? uploaded.name : picked.name);
    } catch (err: unknown) {
      const message = err instanceof Error && err.message.trim() !== "" ? err.message : t("resource.fileUploadFailed");
      setError(message);
      toast.error(message);
    } finally {
      setUploading(false);
      event.target.value = "";
    }
  };

  const trimmed = value.trim();

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-2">
        <input
          type="file"
          aria-label={fieldLabel(field)}
          disabled={uploading}
          onChange={(event) => {
            void handleFileChange(event);
          }}
          className="block text-[13px]"
        />
        {uploading ? <span className="text-[12px] text-muted-foreground">{t("resource.fileUploading")}</span> : null}
      </div>
      {trimmed !== "" ? (
        <div className="flex flex-wrap items-center gap-3 text-[13px]">
          <span>{fileName !== "" ? fileName : `#${trimmed}`}</span>
          <a
            href={`/api/files/${encodeURIComponent(trimmed)}/download`}
            target="_blank"
            rel="noopener noreferrer"
            className="underline"
          >
            {t("resource.fileDownload")}
          </a>
          <Button
            type="button"
            variant="subtle"
            size="sm"
            disabled={uploading}
            onClick={() => {
              onChange("");
              setFileName("");
              setError(null);
            }}
          >
            {t("resource.fileClear")}
          </Button>
        </div>
      ) : null}
      {error ? (
        <p role="alert" className="text-[12px] text-destructive">
          {error}
        </p>
      ) : null}
    </div>
  );
}

function RichTextFieldControl({
  field,
  value,
  storedHtml,
  onChange,
  t,
}: {
  field: ResourceField;
  value: string;
  storedHtml?: string;
  onChange: (value: string) => void;
  t: TFunc;
}) {
  return (
    <div className="space-y-2">
      <Textarea
        aria-label={fieldLabel(field)}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        rows={6}
      />
      <div className="rounded-[var(--radius)] border border-border p-3">
        <div className="mb-1 text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
          {t("resource.richTextPreview")}
        </div>
        {storedHtml && storedHtml.trim() !== "" ? (
          <div
            className="prose prose-sm max-w-none text-[13px]"
            data-testid={`rich-text-preview-${field.name}`}
            dangerouslySetInnerHTML={{ __html: storedHtml }}
          />
        ) : (
          <p className="text-[12px] text-muted-foreground">{t("resource.richTextPreviewEmpty")}</p>
        )}
      </div>
    </div>
  );
}

function ColorFieldControl({
  field,
  value,
  onChange,
  t,
}: {
  field: ResourceField;
  value: string;
  onChange: (value: string) => void;
  t: TFunc;
}) {
  const trimmed = value.trim();
  const pickerValue = normalizePickerColor(trimmed);
  return (
    <div className="flex flex-wrap items-center gap-2">
      <input
        type="color"
        aria-label={fieldLabel(field)}
        value={pickerValue}
        onChange={(event) => onChange(event.target.value)}
        className="h-9 w-12 cursor-pointer rounded-[var(--radius)] border border-border bg-transparent p-1"
      />
      <span className="font-mono text-[13px] text-muted-foreground" data-testid={`color-value-${field.name}`}>
        {trimmed !== "" ? trimmed : "—"}
      </span>
      {!field.required && trimmed !== "" ? (
        <Button type="button" variant="subtle" size="sm" onClick={() => onChange("")}>
          {t("resource.colorClear")}
        </Button>
      ) : null}
    </div>
  );
}

function TagsFieldControl({
  field,
  value,
  onChange,
  t,
}: {
  field: ResourceField;
  value: string;
  onChange: (value: string) => void;
  t: TFunc;
}) {
  const previewTags = parseTagsInput(value);
  return (
    <div className="space-y-2">
      <Input
        aria-label={fieldLabel(field)}
        type="text"
        placeholder={t("resource.tagsPlaceholder")}
        value={value}
        onChange={(event) => onChange(event.target.value)}
      />
      {previewTags.length > 0 ? (
        <div className="flex flex-wrap gap-1.5" data-testid={`tags-preview-${field.name}`}>
          {previewTags.map((tag, index) => (
            <span
              key={`${tag}-${index}`}
              className="inline-flex items-center rounded-full border border-border bg-muted px-2 py-0.5 text-[12px]"
            >
              {tag}
            </span>
          ))}
        </div>
      ) : null}
    </div>
  );
}

function FieldControl({
  field,
  value,
  storedValue,
  onChange,
  t,
}: {
  field: ResourceField;
  value: FormFieldValue;
  storedValue?: unknown;
  onChange: (value: FormFieldValue) => void;
  t: TFunc;
}) {
  const stringValue = typeof value === "string" ? value : "";
  if (field.type === "multiselect" || field.widget === "multiselect") {
    return (
      <MultiselectFieldControl
        field={field}
        value={Array.isArray(value) ? value : []}
        onChange={onChange}
        t={t}
      />
    );
  }
  if (field.type === "file" || field.widget === "upload") {
    return <FileFieldControl field={field} value={stringValue} onChange={onChange} t={t} />;
  }
  if (field.type === "rich-text" || field.widget === "rich-text") {
    const storedHtml = typeof storedValue === "string" ? storedValue : undefined;
    return <RichTextFieldControl field={field} value={stringValue} storedHtml={storedHtml} onChange={onChange} t={t} />;
  }
  if (field.type === "color" || field.widget === "color") {
    return <ColorFieldControl field={field} value={stringValue} onChange={onChange} t={t} />;
  }
  if (field.type === "tags" || field.widget === "tags") {
    return <TagsFieldControl field={field} value={stringValue} onChange={onChange} t={t} />;
  }
  if (field.relation) {
    return (
      <RelationFieldControl
        field={field}
        relation={field.relation}
        value={value}
        onChange={onChange}
        t={t}
      />
    );
  }
  if (field.options && field.options.length > 0) {
    const options = [
      ...(field.required ? [] : [{ value: "", label: "—" }]),
      ...field.options.map((option) => ({ value: option, label: option })),
    ];
    return <Select aria-label={fieldLabel(field)} value={stringValue} onValueChange={onChange} options={options} />;
  }
  if (field.type === "boolean") {
    return (
      <Select
        aria-label={fieldLabel(field)}
        value={stringValue}
        onValueChange={onChange}
        options={[
          { value: "", label: "—" },
          { value: "true", label: t("resource.yes") },
          { value: "false", label: t("resource.no") },
        ]}
      />
    );
  }
  if (field.type === "text" || field.type === "json") {
    return (
      <Textarea
        aria-label={fieldLabel(field)}
        value={stringValue}
        onChange={(event) => onChange(event.target.value)}
        rows={field.type === "json" ? 5 : 4}
      />
    );
  }
  if (field.type === "email" || field.widget === "email") {
    return (
      <Input
        aria-label={fieldLabel(field)}
        type="email"
        value={stringValue}
        onChange={(event) => onChange(event.target.value)}
      />
    );
  }
  if (field.type === "url" || field.widget === "url") {
    return (
      <Input
        aria-label={fieldLabel(field)}
        type="url"
        value={stringValue}
        onChange={(event) => onChange(event.target.value)}
      />
    );
  }
  if (field.type === "date" || field.widget === "date") {
    return (
      <Input
        aria-label={fieldLabel(field)}
        type="date"
        value={stringValue}
        onChange={(event) => onChange(event.target.value)}
      />
    );
  }
  if (field.type === "time" || field.widget === "time") {
    return (
      <Input
        aria-label={fieldLabel(field)}
        type="time"
        step={1}
        value={stringValue}
        onChange={(event) => onChange(event.target.value)}
      />
    );
  }
  if (field.type === "decimal" || field.widget === "decimal") {
    return (
      <Input
        aria-label={fieldLabel(field)}
        type="text"
        inputMode="decimal"
        placeholder={t("resource.decimalPlaceholder")}
        value={stringValue}
        onChange={(event) => onChange(event.target.value)}
      />
    );
  }
  return (
    <Input
      aria-label={fieldLabel(field)}
      type={field.type === "integer" || field.type === "number" ? "number" : "text"}
      step={field.type === "number" ? "any" : undefined}
      value={stringValue}
      onChange={(event) => onChange(event.target.value)}
    />
  );
}

function FilterControl({
  field,
  value,
  onChange,
  t,
}: {
  field: ResourceField;
  value: string;
  onChange: (value: string) => void;
  t: TFunc;
}) {
  const label = t("resource.filterBy", { field: fieldLabel(field) });
  if (field.options && field.options.length > 0) {
    return (
      <Select
        aria-label={label}
        value={value}
        onValueChange={onChange}
        options={[{ value: "", label: t("resource.all") }, ...field.options.map((option) => ({ value: option, label: option }))]}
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
          { value: "", label: t("resource.all") },
          { value: "true", label: t("resource.yes") },
          { value: "false", label: t("resource.no") },
        ]}
      />
    );
  }
  return (
    <Input
      aria-label={label}
      inputMode={field.type === "integer" || field.type === "number" ? "numeric" : field.type === "decimal" ? "decimal" : undefined}
      placeholder={fieldLabel(field)}
      value={value}
      onChange={(event) => onChange(event.target.value)}
    />
  );
}

type EditorState = { mode: "create" } | { mode: "edit"; record: ResourceRecord };
type ConfirmState =
  | { kind: "delete"; id: string }
  | { kind: "bulk" }
  | { kind: "action"; id: string; action: ResourceAction };

export function ResourcePage({
  resource,
  title,
  description,
  pageSize: initialPageSize = 20,
  initialSort = "",
  readOnly = false,
}: ResourcePageProps) {
  const { t } = useI18n();
  const toast = useToast();
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(initialPageSize);
  const [sort, setSort] = useState(initialSort);
  const [q, setQ] = useState("");
  const [filters, setFilters] = useState<Record<string, string>>({});
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [editor, setEditor] = useState<EditorState | null>(null);
  const [confirm, setConfirm] = useState<ConfirmState | null>(null);
  const [dialogError, setDialogError] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const form = useFormDialog<Record<string, FormFieldValue>>({});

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
  const actionMutation = useResourceAction(resource);

  const label = schema?.label ?? t("resource.record");
  const plural = schema?.pluralLabel ?? t("resource.records", { label });
  const rows = useMemo(() => listQuery.data?.items ?? [], [listQuery.data?.items]);
  const total = listQuery.data?.total ?? 0;
  const pageCount = Math.max(1, Math.ceil(total / pageSize));
  const filterableFields = fields.filter((field) => field.filterable && !field.readOnly);
  const columns = useMemo(() => {
    const marked = fields.filter((field) => field.listColumn);
    const chosen = marked.length > 0 ? marked : fields.slice(0, 4);
    return chosen.length > 0 ? chosen : fields;
  }, [fields]);
  const relationLabels = useRelationLabels(columns, rows);
  const editableFields = fields.filter((field) => !field.readOnly);
  const rowActions = useMemo(() => {
    const all = schema?.actions ?? [];
    if (!readOnly) return all;
    return all.filter(
      (action) =>
        action.variant !== "destructive" &&
        Array.isArray(action.roles) &&
        action.roles.includes("member"),
    );
  }, [schema, readOnly]);
  const showActionsColumn = !readOnly || rowActions.length > 0;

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
    const parsed = buildPayload(fields, form.form, t, editor.mode === "edit" ? editor.record : undefined);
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
      (error: unknown) => setDialogError(localizeResourceError(error, t)),
    );
  };

  const runAction = async (id: string, action: ResourceAction) => {
    setActionError(null);
    try {
      await actionMutation.mutateAsync({ name: action.name, id });
      toast.success(t("resource.actionDone", { label: action.label }));
    } catch (error: unknown) {
      const message = localizeResourceError(error, t);
      toast.error(message);
      setActionError(message);
      throw error;
    }
  };

  const triggerAction = (id: string, action: ResourceAction) => {
    if (action.confirm && action.confirm.trim() !== "") {
      openConfirm({ kind: "action", id, action });
      return;
    }
    void runAction(id, action).catch(() => {});
  };

  const onSubmitConfirm = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!confirm) return;
    setDialogError(null);
    void form.run(
      async () => {
        if (confirm.kind === "delete") {
          await deleteMutation.mutateAsync(confirm.id);
        } else if (confirm.kind === "bulk") {
          await bulkMutation.mutateAsync({ action: "delete", ids: Array.from(selected) });
          setSelected(new Set());
        } else {
          await runAction(confirm.id, confirm.action);
        }
        setConfirm(null);
      },
      (error: unknown) => setDialogError(localizeResourceError(error, t)),
    );
  };

  return (
    <PageShell
      title={title ?? plural}
      description={description ?? schema?.description}
      action={
        readOnly ? undefined : (
          <Button type="button" onClick={openCreate} disabled={schema === undefined}>
            {t("resource.new", { label })}
          </Button>
        )
      }
    >
      {schemaQuery.isError ? (
        <Alert variant="danger">{localizeResourceError(schemaQuery.error, t)}</Alert>
      ) : schemaQuery.isPending ? (
        <div className="space-y-2" aria-label={t("resource.loadingResource")}>
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-32 w-full" />
        </div>
      ) : (
        <div className="space-y-4">
          <div className="flex flex-wrap items-end gap-3">
            <div className="w-56">
              <Input
                aria-label={t("resource.search")}
                placeholder={t("resource.searchPlaceholder", { plural })}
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
                  t={t}
                />
              </div>
            ))}
          </div>

          {!readOnly && selected.size > 0 ? (
            <div className="flex items-center gap-3">
              <span className="text-[13px] text-muted-foreground">{t("resource.selectedCount", { count: selected.size })}</span>
              <Button type="button" variant="danger" size="sm" onClick={() => openConfirm({ kind: "bulk" })}>
                {t("resource.deleteSelected")}
              </Button>
            </div>
          ) : null}

          {actionError ? (
            <Alert variant="danger" onDismiss={() => setActionError(null)}>
              {actionError}
            </Alert>
          ) : null}

          {listQuery.isError ? (
            <Alert variant="danger">{localizeResourceError(listQuery.error, t)}</Alert>
          ) : listQuery.isPending ? (
            <div className="space-y-2" aria-label={t("resource.loadingRecords")}>
              <Skeleton className="h-10 w-full" />
              <Skeleton className="h-10 w-full" />
              <Skeleton className="h-10 w-full" />
            </div>
          ) : rows.length === 0 ? (
            <PageEmpty
              title={t("resource.emptyTitle", { plural: plural.toLowerCase() })}
              detail={t("resource.emptyDetail")}
              action={
                readOnly ? undefined : (
                  <Button type="button" onClick={openCreate}>
                    {t("resource.new", { label })}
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
                          aria-label={t("resource.selectAll")}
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
                              aria-label={t("resource.sortBy", { field: fieldLabel(field) })}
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
                    {showActionsColumn ? <TH>{t("resource.actions")}</TH> : null}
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
                              aria-label={t("resource.selectRow", { id })}
                              checked={selected.has(id)}
                              onChange={() => toggleRow(id)}
                            />
                          </TD>
                        ) : null}
                        {columns.map((field) => (
                          <TD key={field.name}>{formatCell(field, record[field.name], t, relationLabels)}</TD>
                        ))}
                        {showActionsColumn ? (
                          <TD>
                            <div className="flex gap-2">
                              {!readOnly ? (
                                <>
                                  <Button type="button" variant="subtle" size="sm" onClick={() => openEdit(record)}>
                                    {t("resource.edit")}
                                  </Button>
                                  <Button type="button" variant="danger" size="sm" onClick={() => openConfirm({ kind: "delete", id })}>
                                    {t("resource.delete")}
                                  </Button>
                                </>
                              ) : null}
                              {rowActions.map((action) => (
                                <Button
                                  key={action.name}
                                  type="button"
                                  variant={actionButtonVariant(action.variant)}
                                  size="sm"
                                  disabled={actionMutation.isPending}
                                  onClick={() => triggerAction(id, action)}
                                >
                                  {action.label}
                                </Button>
                              ))}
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
          title={editor.mode === "create" ? t("resource.new", { label }) : t("resource.editTitle", { label })}
          onClose={() => setEditor(null)}
          onSubmit={onSubmitEditor}
          submitLabel={t("resource.save")}
          submittingLabel={t("resource.saving")}
          cancelLabel={t("resource.cancel")}
          submitting={form.submitting}
        >
          {dialogError ? <Alert variant="danger">{dialogError}</Alert> : null}
          {editableFields.map((field) => (
            <Field key={field.name} label={`${fieldLabel(field)}${field.required ? " *" : ""}`}>
              <FieldControl
                field={field}
                value={form.form[field.name] ?? (isArrayField(field) ? [] : "")}
                storedValue={editor.mode === "edit" ? editor.record[field.name] : undefined}
                onChange={(value) => form.setField(field.name, value)}
                t={t}
              />
            </Field>
          ))}
        </FormDialog>
      ) : null}

      {confirm ? (
        <FormDialog
          title={
            confirm.kind === "delete"
              ? t("resource.deleteTitle", { label })
              : confirm.kind === "bulk"
                ? t("resource.bulkDeleteTitle", { count: selected.size })
                : t("resource.actionConfirm", { label: confirm.action.label })
          }
          onClose={() => setConfirm(null)}
          onSubmit={onSubmitConfirm}
          submitLabel={confirm.kind === "action" ? confirm.action.label : t("resource.delete")}
          submittingLabel={confirm.kind === "action" ? t("resource.actionRunning") : t("resource.deleting")}
          cancelLabel={t("resource.cancel")}
          submitting={form.submitting}
          submitVariant={confirm.kind === "action" ? actionButtonVariant(confirm.action.variant) : "danger"}
        >
          {dialogError ? <Alert variant="danger">{dialogError}</Alert> : null}
          <p className="text-[13px] text-muted-foreground">
            {confirm.kind === "delete"
              ? t("resource.deleteDetail")
              : confirm.kind === "bulk"
                ? t("resource.bulkDeleteDetail")
                : confirm.action.confirm || t("resource.actionConfirm", { label: confirm.action.label })}
          </p>
        </FormDialog>
      ) : null}
    </PageShell>
  );
}
