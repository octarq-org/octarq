import { useMemo } from "react";
import { useQueries } from "@tanstack/react-query";
import { resourceApi } from "./api";
import type { ResourceField, ResourceListParams, ResourceRecord } from "./types";

const MAX_RELATION_LABEL_IDS = 200;
const RELATION_LABEL_BATCH_SIZE = 100;

export type RelationLabelMap = Map<string, Map<string, string>>;

interface RelationLabelBatch {
  resource: string;
  params: ResourceListParams;
}

export function useRelationLabels(columns: ResourceField[], rows: ResourceRecord[]): RelationLabelMap {
  const relationColumns = useMemo(
    () => columns.filter((field) => field.relation !== undefined && field.relation.resource.trim() !== ""),
    [columns],
  );

  const batches = useMemo<RelationLabelBatch[]>(() => {
    if (relationColumns.length === 0 || rows.length === 0) return [];
    const idsByResource = new Map<string, Set<string>>();
    for (const field of relationColumns) {
      const relation = field.relation;
      if (!relation) continue;
      let ids = idsByResource.get(relation.resource);
      if (!ids) {
        ids = new Set<string>();
        idsByResource.set(relation.resource, ids);
      }
      for (const row of rows) {
        if (ids.size >= MAX_RELATION_LABEL_IDS) break;
        const raw = row[field.name];
        if (relation.many) {
          if (!Array.isArray(raw)) continue;
          for (const item of raw) {
            if (ids.size >= MAX_RELATION_LABEL_IDS) break;
            if (item === null || item === undefined) continue;
            const id = String(item).trim();
            if (id !== "") ids.add(id);
          }
        } else if (raw !== null && raw !== undefined) {
          const id = String(raw).trim();
          if (id !== "") ids.add(id);
        }
      }
    }
    const out: RelationLabelBatch[] = [];
    for (const [targetResource, idSet] of idsByResource.entries()) {
      if (idSet.size === 0) continue;
      const sortedIds = Array.from(idSet).sort();
      for (let i = 0; i < sortedIds.length; i += RELATION_LABEL_BATCH_SIZE) {
        const chunk = sortedIds.slice(i, i + RELATION_LABEL_BATCH_SIZE);
        out.push({
          resource: targetResource,
          params: {
            filter: { id: { in: chunk } },
            pageSize: chunk.length,
          },
        });
      }
    }
    return out;
  }, [relationColumns, rows]);

  const queries = useQueries({
    queries: batches.map((batch) => ({
      queryKey: ["octarq-resource", batch.resource, "list", batch.params] as const,
      queryFn: () => resourceApi.list(batch.resource, batch.params),
    })),
  });

  return useMemo<RelationLabelMap>(() => {
    const recordsByResource = new Map<string, Map<string, ResourceRecord>>();
    for (let i = 0; i < batches.length; i++) {
      const items = queries[i]?.data?.items;
      if (!items || items.length === 0) continue;
      const targetResource = batches[i].resource;
      let byId = recordsByResource.get(targetResource);
      if (!byId) {
        byId = new Map<string, ResourceRecord>();
        recordsByResource.set(targetResource, byId);
      }
      for (const item of items) {
        const id = String(item.id).trim();
        if (id !== "") {
          byId.set(id, item);
        }
      }
    }

    const labelsByField: RelationLabelMap = new Map();
    for (const field of relationColumns) {
      const relation = field.relation;
      if (!relation) continue;
      const byId = recordsByResource.get(relation.resource);
      if (!byId || byId.size === 0) continue;
      const fieldLabels = new Map<string, string>();
      for (const [id, record] of byId.entries()) {
        const rawLabel = record[relation.labelField];
        if (rawLabel !== null && rawLabel !== undefined) {
          const text = String(rawLabel).trim();
          if (text !== "") {
            fieldLabels.set(id, text);
          }
        }
      }
      if (fieldLabels.size > 0) {
        labelsByField.set(field.name, fieldLabels);
      }
    }
    return labelsByField;
  }, [batches, relationColumns, queries]);
}
