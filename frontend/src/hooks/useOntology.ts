"use client";

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type {
  OntologyType,
  OntologyTypeList,
  OntologyProperty,
  OntologyPropertyList,
  CreateOntologyTypeRequest,
  UpdateOntologyTypeRequest,
  CreateOntologyPropertyRequest,
  UpdateOntologyPropertyRequest,
} from "@/types/ontology";

// ============ Ontology Types ============

export function useOntologyTypes() {
  return useQuery({
    queryKey: ["ontologyTypes"],
    queryFn: () => api.get<OntologyTypeList>("/api/ontology/types"),
  });
}

export function useOntologyType(id: string) {
  return useQuery({
    queryKey: ["ontologyType", id],
    queryFn: () => api.get<OntologyType>(`/api/ontology/types/${id}`),
    enabled: !!id,
  });
}

export function useCreateOntologyType() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateOntologyTypeRequest) =>
      api.post<OntologyType>("/api/ontology/types", data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["ontologyTypes"] });
    },
  });
}

export function useUpdateOntologyType() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateOntologyTypeRequest }) =>
      api.patch<OntologyType>(`/api/ontology/types/${id}`, data),
    onSuccess: (_, { id }) => {
      queryClient.invalidateQueries({ queryKey: ["ontologyTypes"] });
      queryClient.invalidateQueries({ queryKey: ["ontologyType", id] });
    },
  });
}

export function useDeleteOntologyType() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/ontology/types/${id}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["ontologyTypes"] });
    },
  });
}

// ============ Ontology Properties ============

export function useOntologyProperties(typeId?: string) {
  return useQuery({
    queryKey: ["ontologyProperties", typeId],
    queryFn: () => {
      const url = typeId
        ? `/api/ontology/properties?type_id=${typeId}`
        : "/api/ontology/properties";
      return api.get<OntologyPropertyList>(url);
    },
  });
}

export function useOntologyProperty(id: string) {
  return useQuery({
    queryKey: ["ontologyProperty", id],
    queryFn: () => api.get<OntologyProperty>(`/api/ontology/properties/${id}`),
    enabled: !!id,
  });
}

export function useCreateOntologyProperty() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateOntologyPropertyRequest) =>
      api.post<OntologyProperty>("/api/ontology/properties", data),
    onSuccess: (_, data) => {
      queryClient.invalidateQueries({ queryKey: ["ontologyProperties"] });
      queryClient.invalidateQueries({ queryKey: ["ontologyType", data.type_id] });
    },
  });
}

export function useUpdateOntologyProperty() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateOntologyPropertyRequest }) =>
      api.patch<OntologyProperty>(`/api/ontology/properties/${id}`, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["ontologyProperties"] });
      queryClient.invalidateQueries({ queryKey: ["ontologyTypes"] });
    },
  });
}

export function useDeleteOntologyProperty() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/ontology/properties/${id}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["ontologyProperties"] });
      queryClient.invalidateQueries({ queryKey: ["ontologyTypes"] });
    },
  });
}
