export type ResourceFieldType =
  | "string"
  | "text"
  | "integer"
  | "boolean"
  | "number"
  | "timestamp"
  | "uuid"
  | "json"
  | "file"
  | "rich-text"
  | "email"
  | "url"
  | "date"
  | "time"
  | "decimal"
  | "color"
  | "tags"
  | "multiselect";

export type ResourceFieldWidget =
  | "text"
  | "textarea"
  | "number"
  | "checkbox"
  | "select"
  | "date"
  | "time"
  | "decimal"
  | "email"
  | "url"
  | "color"
  | "tags"
  | "multiselect"
  | "json"
  | "upload"
  | "rich-text"
  | string;

export interface ResourceRelation {
  resource: string;
  labelField: string;
  many?: boolean;
}

export interface ResourceAction {
  name: string;
  label: string;
  description?: string;
  variant?: "default" | "destructive" | "outline";
  confirm?: string;
  roles?: string[];
  exposeMCP?: boolean;
}

export interface ResourceField {
  name: string;
  type: ResourceFieldType;
  label?: string;
  widget?: ResourceFieldWidget;
  required?: boolean;
  unique?: boolean;
  indexed?: boolean;
  listColumn?: boolean;
  filterable?: boolean;
  sortable?: boolean;
  readOnly?: boolean;
  default?: string;
  options?: string[];
  relation?: ResourceRelation;
}

export interface ResourceSchema {
  slug: string;
  label: string;
  pluralLabel?: string;
  icon?: string;
  description?: string;
  fields: ResourceField[];
  searchFields?: string[];
  readRoles?: string[];
  writeRoles?: string[];
  actions?: ResourceAction[];
}

export type ResourceRecord = {
  id: string;
  created_at?: string;
  updated_at?: string;
} & Record<string, unknown>;

export interface ResourceListParams {
  page?: number;
  pageSize?: number;
  sort?: string;
  filter?: Record<string, unknown>;
  q?: string;
}

export interface ResourceListResult {
  items: ResourceRecord[];
  total: number;
  page: number;
  pageSize: number;
}

export type ResourceBulkAction = "delete" | "update";

export interface ResourceBulkPayload {
  action: ResourceBulkAction;
  ids: string[];
  patch?: Record<string, unknown>;
}

export interface ResourceBulkResult {
  action: ResourceBulkAction;
  affected: number;
}
