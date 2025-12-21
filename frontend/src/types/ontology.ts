// Ontology Type definitions

export type PropertyDataType =
  | "string"
  | "integer"
  | "float"
  | "boolean"
  | "date"
  | "datetime"
  | "json";

export interface OntologyProperty {
  id: string;
  type_id: string;
  property_key: string;
  display_name: string;
  data_type: PropertyDataType;
  is_primary_key: boolean;
  is_required: boolean;
  is_searchable: boolean;
  description: string | null;
  default_value: string | null;
  ordinal_position: number;
  created_at: string;
  updated_at: string;
}

export interface OntologyType {
  id: string;
  name: string;
  display_name: string;
  description: string | null;
  icon_name: string | null;
  color: string | null;
  is_active: boolean;
  properties?: OntologyProperty[];
  created_at: string;
  updated_at: string;
}

export interface OntologyTypeList {
  total: number;
  items: OntologyType[];
}

export interface OntologyPropertyList {
  total: number;
  items: OntologyProperty[];
}

// Request DTOs
export interface CreateOntologyTypeRequest {
  name: string;
  display_name: string;
  description?: string;
  icon_name?: string;
  color?: string;
}

export interface UpdateOntologyTypeRequest {
  name?: string;
  display_name?: string;
  description?: string;
  icon_name?: string;
  color?: string;
  is_active?: boolean;
}

export interface CreateOntologyPropertyRequest {
  type_id: string;
  property_key: string;
  display_name: string;
  data_type: PropertyDataType;
  is_primary_key?: boolean;
  is_required?: boolean;
  is_searchable?: boolean;
  description?: string;
  default_value?: string;
  ordinal_position?: number;
}

export interface UpdateOntologyPropertyRequest {
  property_key?: string;
  display_name?: string;
  data_type?: PropertyDataType;
  is_primary_key?: boolean;
  is_required?: boolean;
  is_searchable?: boolean;
  description?: string;
  default_value?: string;
  ordinal_position?: number;
}

// UI Helper constants
export const PROPERTY_DATA_TYPES: { value: PropertyDataType; label: string }[] = [
  { value: "string", label: "문자열" },
  { value: "integer", label: "정수" },
  { value: "float", label: "실수" },
  { value: "boolean", label: "불리언" },
  { value: "date", label: "날짜" },
  { value: "datetime", label: "일시" },
  { value: "json", label: "JSON" },
];

export const ONTOLOGY_COLORS = [
  "#3B82F6", // blue
  "#10B981", // emerald
  "#8B5CF6", // violet
  "#F59E0B", // amber
  "#EF4444", // red
  "#EC4899", // pink
  "#06B6D4", // cyan
  "#84CC16", // lime
];

export const ONTOLOGY_ICONS = [
  "box",
  "plane",
  "factory",
  "users",
  "truck",
  "package",
  "settings",
  "database",
  "file-text",
  "calendar",
];
