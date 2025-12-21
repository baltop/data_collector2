"use client";

import { memo } from "react";
import { Handle, Position } from "@xyflow/react";
import { Hash, Key } from "lucide-react";
import { Badge } from "@/components/ui/Badge";

interface SourceColumnNodeProps {
  data: {
    columnId: string;
    columnName: string;
    dataType: string;
    tableName: string;
    isPrimaryKey: boolean;
    comment: string | null;
  };
  selected?: boolean;
}

function SourceColumnNodeComponent({ data, selected }: SourceColumnNodeProps) {
  return (
    <div
      className={`px-4 py-3 bg-[var(--card)] rounded-lg border-2 transition-all min-w-[200px] ${
        selected
          ? "border-blue-500 shadow-lg"
          : "border-[var(--border)] hover:border-blue-300"
      }`}
    >
      <div className="flex items-center gap-2 mb-1">
        {data.isPrimaryKey ? (
          <Key className="w-4 h-4 text-yellow-500" />
        ) : (
          <Hash className="w-4 h-4 text-[var(--muted-foreground)]" />
        )}
        <span className="font-medium text-sm text-[var(--foreground)]">
          {data.columnName}
        </span>
      </div>
      <div className="flex items-center gap-2">
        <Badge variant="outline" className="text-xs font-mono">
          {data.dataType}
        </Badge>
        <span className="text-xs text-[var(--muted-foreground)] truncate max-w-[120px]">
          {data.tableName}
        </span>
      </div>
      {data.comment && (
        <div className="mt-1 text-xs text-[var(--muted-foreground)] truncate">
          {data.comment}
        </div>
      )}
      <Handle
        type="source"
        position={Position.Right}
        className="!w-3 !h-3 !bg-blue-500 !border-2 !border-white"
      />
    </div>
  );
}

export const SourceColumnNode = memo(SourceColumnNodeComponent);
