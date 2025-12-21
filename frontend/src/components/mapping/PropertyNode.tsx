"use client";

import { memo } from "react";
import { Handle, Position } from "@xyflow/react";
import { Hash, Key } from "lucide-react";
import { Badge } from "@/components/ui/Badge";

interface PropertyNodeProps {
  data: {
    propertyId: string;
    propertyKey: string;
    displayName: string;
    dataType: string;
    typeName: string;
    typeColor: string;
    isPrimaryKey: boolean;
    isRequired: boolean;
  };
  selected?: boolean;
}

function PropertyNodeComponent({ data, selected }: PropertyNodeProps) {
  return (
    <div
      className={`px-4 py-3 bg-[var(--card)] rounded-lg border-2 transition-all min-w-[200px] ${
        selected
          ? "border-green-500 shadow-lg"
          : "border-[var(--border)] hover:border-green-300"
      }`}
    >
      <Handle
        type="target"
        position={Position.Left}
        className="!w-3 !h-3 !bg-green-500 !border-2 !border-white"
      />
      <div className="flex items-center gap-2 mb-1">
        {data.isPrimaryKey ? (
          <Key className="w-4 h-4 text-yellow-500" />
        ) : (
          <Hash className="w-4 h-4 text-[var(--muted-foreground)]" />
        )}
        <span className="font-medium text-sm text-[var(--foreground)]">
          {data.displayName}
        </span>
        {data.isRequired && (
          <span className="text-xs text-[var(--error)]">*</span>
        )}
      </div>
      <div className="flex items-center gap-2">
        <Badge variant="outline" className="text-xs font-mono">
          {data.dataType}
        </Badge>
        <span
          className="text-xs px-1.5 py-0.5 rounded"
          style={{
            backgroundColor: `${data.typeColor}20`,
            color: data.typeColor,
          }}
        >
          {data.typeName}
        </span>
      </div>
      <div className="mt-1 text-xs text-[var(--muted-foreground)] font-mono">
        {data.propertyKey}
      </div>
    </div>
  );
}

export const PropertyNode = memo(PropertyNodeComponent);
