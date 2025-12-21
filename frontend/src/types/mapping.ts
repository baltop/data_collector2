// Mapping Rule types

export interface MappingRule {
  id: string;
  source_column_id: string;
  ontology_property_id: string;
  transform_expression: string | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface MappingRuleDetail {
  id: string;
  source_column: {
    id: string;
    table_id: string;
    column_name: string;
    data_type: string;
    is_primary_key: boolean;
    is_nullable: boolean;
    comment: string | null;
  };
  ontology_property: {
    id: string;
    type_id: string;
    property_key: string;
    display_name: string;
    data_type: string;
    is_primary_key: boolean;
    is_required: boolean;
  };
  transform_expression: string | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface MappingRuleList {
  total: number;
  items: MappingRule[];
}

export interface CreateMappingRuleRequest {
  source_column_id: string;
  ontology_property_id: string;
  transform_expression?: string;
}

export interface UpdateMappingRuleRequest {
  transform_expression?: string;
  is_active?: boolean;
}

// React Flow node types
export interface SourceColumnNode {
  id: string;
  type: "sourceColumn";
  position: { x: number; y: number };
  data: {
    columnId: string;
    columnName: string;
    dataType: string;
    tableName: string;
    isPrimaryKey: boolean;
    comment: string | null;
  };
}

export interface PropertyNode {
  id: string;
  type: "property";
  position: { x: number; y: number };
  data: {
    propertyId: string;
    propertyKey: string;
    displayName: string;
    dataType: string;
    typeName: string;
    isPrimaryKey: boolean;
    isRequired: boolean;
  };
}

export type MappingNode = SourceColumnNode | PropertyNode;

export interface MappingEdge {
  id: string;
  source: string;
  target: string;
  sourceHandle?: string;
  targetHandle?: string;
  data?: {
    mappingId: string;
    transformExpression: string | null;
  };
}
