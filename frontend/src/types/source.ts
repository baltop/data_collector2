export type DBType = "oracle" | "mysql" | "postgres" | "mongodb" | "rest_api";

export interface SourceConnection {
  id: string;
  name: string;
  description: string | null;
  db_type: DBType;
  host: string;
  port: number;
  database_name: string | null;
  username: string | null;
  additional_params: Record<string, unknown>;
  is_active: boolean;
  last_connected_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface SourceConnectionCreate {
  name: string;
  description?: string;
  db_type: DBType;
  host: string;
  port: number;
  database_name?: string;
  username?: string;
  password?: string;
  additional_params?: Record<string, unknown>;
}

export interface SourceConnectionList {
  total: number;
  items: SourceConnection[];
}

// Schema Types
export interface SourceColumn {
  id: string;
  table_id: string;
  column_name: string;
  data_type: string;
  is_primary_key: boolean;
  is_nullable: boolean;
  comment: string | null;
  ordinal_position: number;
  created_at: string;
  updated_at: string;
}

export interface SourceTable {
  id: string;
  connection_id: string;
  schema_name: string;
  table_name: string;
  comment: string | null;
  row_count: number | null;
  columns: SourceColumn[];
  created_at: string;
  updated_at: string;
}

export interface SourceTableList {
  total: number;
  items: SourceTable[];
}

export interface CrawlResult {
  success: boolean;
  message: string;
  tables_created: number;
  tables_updated: number;
  columns_created: number;
  columns_updated: number;
}

export const DB_TYPE_CONFIG: Record<
  DBType,
  { label: string; icon: string; defaultPort: number; color: string }
> = {
  oracle: {
    label: "Oracle",
    icon: "database",
    defaultPort: 1521,
    color: "#F80000",
  },
  mysql: {
    label: "MySQL",
    icon: "database",
    defaultPort: 3306,
    color: "#00758F",
  },
  postgres: {
    label: "PostgreSQL",
    icon: "database",
    defaultPort: 5432,
    color: "#336791",
  },
  mongodb: {
    label: "MongoDB",
    icon: "database",
    defaultPort: 27017,
    color: "#47A248",
  },
  rest_api: {
    label: "REST API",
    icon: "globe",
    defaultPort: 443,
    color: "#6366F1",
  },
};
