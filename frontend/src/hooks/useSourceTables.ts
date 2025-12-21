"use client";

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type {
  SourceTable,
  SourceTableList,
  SourceConnection,
  CrawlResult,
} from "@/types/source";

export function useSourceConnection(id: string) {
  return useQuery({
    queryKey: ["sourceConnection", id],
    queryFn: () => api.get<SourceConnection>(`/api/sources/${id}`),
    enabled: !!id,
  });
}

export function useSourceTables(connectionId: string) {
  return useQuery({
    queryKey: ["sourceTables", connectionId],
    queryFn: () => api.get<SourceTableList>(`/api/sources/${connectionId}/tables`),
    enabled: !!connectionId,
  });
}

export function useSourceTable(tableId: string) {
  return useQuery({
    queryKey: ["sourceTable", tableId],
    queryFn: () => api.get<SourceTable>(`/api/tables/${tableId}`),
    enabled: !!tableId,
  });
}

export function useCrawlSchema() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (connectionId: string) =>
      api.post<CrawlResult>(`/api/sources/${connectionId}/crawl`, {}),
    onSuccess: (_, connectionId) => {
      queryClient.invalidateQueries({ queryKey: ["sourceTables", connectionId] });
      queryClient.invalidateQueries({ queryKey: ["sourceConnections"] });
    },
  });
}
