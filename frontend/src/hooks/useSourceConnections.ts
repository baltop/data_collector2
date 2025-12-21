"use client";

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type {
  SourceConnection,
  SourceConnectionCreate,
  SourceConnectionList,
} from "@/types/source";

const QUERY_KEY = ["sourceConnections"];

export function useSourceConnections() {
  return useQuery({
    queryKey: QUERY_KEY,
    queryFn: () => api.get<SourceConnectionList>("/api/sources"),
  });
}

export function useCreateSourceConnection() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: SourceConnectionCreate) =>
      api.post<SourceConnection>("/api/sources", data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: QUERY_KEY });
    },
  });
}

export function useDeleteSourceConnection() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/sources/${id}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: QUERY_KEY });
    },
  });
}

export function useTestConnection() {
  return useMutation({
    mutationFn: (id: string) =>
      api.post<{ success: boolean; message: string }>(
        `/api/sources/${id}/test`,
        {}
      ),
  });
}

// New hook for pre-registration check
export function useCheckConnection() {
  return useMutation({
    mutationFn: (data: SourceConnectionCreate) =>
      api.post<{ success: boolean; message: string }>(
        "/api/sources/check",
        data
      ),
  });
}
