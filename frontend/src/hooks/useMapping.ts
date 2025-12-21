"use client";

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type {
  MappingRule,
  MappingRuleList,
  MappingRuleDetail,
  CreateMappingRuleRequest,
  UpdateMappingRuleRequest,
} from "@/types/mapping";

export function useMappingRules(params?: {
  propertyId?: string;
  columnId?: string;
}) {
  const queryParams = new URLSearchParams();
  if (params?.propertyId) queryParams.set("property_id", params.propertyId);
  if (params?.columnId) queryParams.set("column_id", params.columnId);

  const queryString = queryParams.toString();
  const url = queryString ? `/api/mappings?${queryString}` : "/api/mappings";

  return useQuery({
    queryKey: ["mappingRules", params],
    queryFn: () => api.get<MappingRuleList>(url),
  });
}

export function useMappingRule(id: string) {
  return useQuery({
    queryKey: ["mappingRule", id],
    queryFn: () => api.get<MappingRuleDetail>(`/api/mappings/${id}`),
    enabled: !!id,
  });
}

export function useCreateMappingRule() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateMappingRuleRequest) =>
      api.post<MappingRule>("/api/mappings", data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["mappingRules"] });
    },
  });
}

export function useCreateBulkMappingRules() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateMappingRuleRequest[]) =>
      api.post<{ created: number; items: MappingRule[] }>("/api/mappings/bulk", data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["mappingRules"] });
    },
  });
}

export function useUpdateMappingRule() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateMappingRuleRequest }) =>
      api.patch<MappingRule>(`/api/mappings/${id}`, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["mappingRules"] });
    },
  });
}

export function useDeleteMappingRule() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/mappings/${id}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["mappingRules"] });
    },
  });
}
