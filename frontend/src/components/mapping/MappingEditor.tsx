"use client";

import { useState, useCallback, useMemo, useEffect } from "react";
import {
  ReactFlow,
  Controls,
  Background,
  useNodesState,
  useEdgesState,
  addEdge,
  Connection,
  Edge,
  BackgroundVariant,
  Node,
} from "@xyflow/react";
import "@xyflow/react/dist/style.css";
import { Save, Trash2, AlertCircle, CheckCircle2, Loader2 } from "lucide-react";
import { motion, AnimatePresence } from "framer-motion";
import { Button } from "@/components/ui/Button";
import { SourceColumnNode } from "./SourceColumnNode";
import { PropertyNode } from "./PropertyNode";
import { useSourceTables } from "@/hooks/useSourceTables";
import { useOntologyType } from "@/hooks/useOntology";
import {
  useMappingRules,
  useCreateMappingRule,
  useDeleteMappingRule,
} from "@/hooks/useMapping";
import type { SourceTable, SourceColumn } from "@/types/source";
import type { OntologyType, OntologyProperty } from "@/types/ontology";

const nodeTypes = {
  sourceColumn: SourceColumnNode,
  property: PropertyNode,
};

interface MappingEditorProps {
  sourceConnectionId: string;
  ontologyTypeId: string;
}

export function MappingEditor({
  sourceConnectionId,
  ontologyTypeId,
}: MappingEditorProps) {
  const [nodes, setNodes, onNodesChange] = useNodesState<Node>([]);
  const [edges, setEdges, onEdgesChange] = useEdgesState<Edge>([]);
  const [selectedTable, setSelectedTable] = useState<string | null>(null);
  const [message, setMessage] = useState<{
    type: "success" | "error";
    text: string;
  } | null>(null);
  const [isSaving, setIsSaving] = useState(false);

  const { data: tablesData } = useSourceTables(sourceConnectionId);
  const { data: ontologyType } = useOntologyType(ontologyTypeId);
  const { data: existingMappings, refetch: refetchMappings } = useMappingRules();

  const createMutation = useCreateMappingRule();
  const deleteMutation = useDeleteMappingRule();

  const tables = tablesData?.items || [];
  const currentTable = tables.find((t) => t.id === selectedTable);
  const properties = ontologyType?.properties || [];

  // Build nodes when table or ontology changes
  useEffect(() => {
    if (!currentTable || !ontologyType) return;

    const columns = currentTable.columns || [];
    const sourceNodes: Node[] = columns.map((col, idx) => ({
      id: `col-${col.id}`,
      type: "sourceColumn",
      position: { x: 50, y: 50 + idx * 100 },
      data: {
        columnId: col.id,
        columnName: col.column_name,
        dataType: col.data_type,
        tableName: currentTable.table_name,
        isPrimaryKey: col.is_primary_key,
        comment: col.comment,
      },
    }));

    const propertyNodes: Node[] = properties.map((prop, idx) => ({
      id: `prop-${prop.id}`,
      type: "property",
      position: { x: 450, y: 50 + idx * 100 },
      data: {
        propertyId: prop.id,
        propertyKey: prop.property_key,
        displayName: prop.display_name,
        dataType: prop.data_type,
        typeName: ontologyType.display_name,
        typeColor: ontologyType.color || "#3B82F6",
        isPrimaryKey: prop.is_primary_key,
        isRequired: prop.is_required,
      },
    }));

    setNodes([...sourceNodes, ...propertyNodes]);

    // Load existing mappings as edges
    if (existingMappings?.items) {
      const mappingEdges: Edge[] = existingMappings.items
        .filter((m) => {
          const colNode = sourceNodes.find(
            (n) => n.data.columnId === m.source_column_id
          );
          const propNode = propertyNodes.find(
            (n) => n.data.propertyId === m.ontology_property_id
          );
          return colNode && propNode;
        })
        .map((m) => ({
          id: `edge-${m.id}`,
          source: `col-${m.source_column_id}`,
          target: `prop-${m.ontology_property_id}`,
          data: { mappingId: m.id },
          style: { stroke: "#10B981", strokeWidth: 2 },
          animated: true,
        }));
      setEdges(mappingEdges);
    }
  }, [currentTable, ontologyType, properties, existingMappings, setNodes, setEdges]);

  const onConnect = useCallback(
    async (connection: Connection) => {
      if (!connection.source || !connection.target) return;

      const sourceColumnId = connection.source.replace("col-", "");
      const propertyId = connection.target.replace("prop-", "");

      setIsSaving(true);
      try {
        const result = await createMutation.mutateAsync({
          source_column_id: sourceColumnId,
          ontology_property_id: propertyId,
        });

        setEdges((eds) =>
          addEdge(
            {
              ...connection,
              id: `edge-${result.id}`,
              data: { mappingId: result.id },
              style: { stroke: "#10B981", strokeWidth: 2 },
              animated: true,
            },
            eds
          )
        );

        setMessage({ type: "success", text: "✓ 매핑이 자동 저장되었습니다" });
        setTimeout(() => setMessage(null), 5000);
      } catch (error) {
        setMessage({
          type: "error",
          text: error instanceof Error ? error.message : "매핑 저장 실패",
        });
        setTimeout(() => setMessage(null), 5000);
      } finally {
        setIsSaving(false);
      }
    },
    [createMutation, setEdges]
  );

  const onEdgeDelete = useCallback(
    async (edgesToDelete: Edge[]) => {
      setIsSaving(true);
      for (const edge of edgesToDelete) {
        const mappingId = edge.data?.mappingId;
        if (mappingId) {
          try {
            await deleteMutation.mutateAsync(mappingId as string);
            setMessage({ type: "success", text: "✓ 매핑이 삭제되고 저장되었습니다" });
            setTimeout(() => setMessage(null), 5000);
          } catch (error) {
            setMessage({
              type: "error",
              text: "매핑 삭제 실패",
            });
            setTimeout(() => setMessage(null), 5000);
          }
        }
      }
      setIsSaving(false);
    },
    [deleteMutation]
  );

  const handleEdgesChange = useCallback(
    (changes: any) => {
      const removeChanges = changes.filter((c: any) => c.type === "remove");
      if (removeChanges.length > 0) {
        const edgesToRemove = removeChanges.map((c: any) =>
          edges.find((e) => e.id === c.id)
        ).filter(Boolean);
        onEdgeDelete(edgesToRemove);
      }
      onEdgesChange(changes);
    },
    [edges, onEdgeDelete, onEdgesChange]
  );

  const mappingCount = edges.length;
  const unmappedRequired = properties.filter(
    (p) =>
      p.is_required &&
      !edges.some((e) => e.target === `prop-${p.id}`)
  ).length;

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
      <div className="flex items-center justify-between p-4 border-b border-[var(--border)]">
        <div className="flex items-center gap-4">
          <select
            value={selectedTable || ""}
            onChange={(e) => setSelectedTable(e.target.value || null)}
            className="px-3 py-2 rounded-lg border border-[var(--border)] bg-[var(--background)] text-[var(--foreground)] text-sm"
          >
            <option value="">소스 테이블 선택...</option>
            {tables.map((table) => (
              <option key={table.id} value={table.id}>
                {table.schema_name}.{table.table_name} ({table.columns?.length || 0} 컬럼)
              </option>
            ))}
          </select>

          <div className="text-sm text-[var(--muted-foreground)]">
            →
          </div>

          <div
            className="px-3 py-2 rounded-lg text-sm"
            style={{
              backgroundColor: `${ontologyType?.color || "#3B82F6"}20`,
              color: ontologyType?.color || "#3B82F6",
            }}
          >
            {ontologyType?.display_name || "로딩 중..."}
          </div>
        </div>

        <div className="flex items-center gap-4">
          {isSaving && (
            <div className="flex items-center gap-2 text-sm text-blue-600 dark:text-blue-400">
              <Loader2 className="w-4 h-4 animate-spin" />
              <span>저장 중...</span>
            </div>
          )}
          <div className="text-sm text-[var(--muted-foreground)]">
            매핑: <span className="font-medium text-[var(--foreground)]">{mappingCount}개</span>
            {unmappedRequired > 0 && (
              <span className="ml-2 text-[var(--error)]">
                (필수 미매핑: {unmappedRequired}개)
              </span>
            )}
          </div>
          <Button
            size="sm"
            variant="secondary"
            onClick={() => refetchMappings()}
          >
            새로고침
          </Button>
        </div>
      </div>

      {/* Message */}
      <AnimatePresence>
        {message && (
          <motion.div
            initial={{ opacity: 0, y: -10 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -10 }}
            className={`mx-4 mt-4 p-3 rounded-lg flex items-center gap-2 ${message.type === "success"
              ? "bg-green-50 dark:bg-green-900/20 text-green-700 dark:text-green-400"
              : "bg-red-50 dark:bg-red-900/20 text-red-700 dark:text-red-400"
              }`}
          >
            {message.type === "success" ? (
              <CheckCircle2 className="w-4 h-4" />
            ) : (
              <AlertCircle className="w-4 h-4" />
            )}
            <span className="text-sm">{message.text}</span>
          </motion.div>
        )}
      </AnimatePresence>

      {/* Flow Editor */}
      <div className="flex-1 min-h-[500px]">
        {!selectedTable ? (
          <div className="flex items-center justify-center h-full text-[var(--muted-foreground)]">
            <div className="text-center">
              <AlertCircle className="w-12 h-12 mx-auto mb-4 opacity-50" />
              <p>소스 테이블을 선택하세요</p>
            </div>
          </div>
        ) : (
          <ReactFlow
            nodes={nodes}
            edges={edges}
            onNodesChange={onNodesChange}
            onEdgesChange={handleEdgesChange}
            onConnect={onConnect}
            nodeTypes={nodeTypes}
            fitView
            className="bg-[var(--background)]"
          >
            <Background variant={BackgroundVariant.Dots} gap={20} size={1} />
            <Controls />
          </ReactFlow>
        )}
      </div>

      {/* Instructions */}
      <div className="p-4 border-t border-[var(--border)] bg-[var(--accent)]">
        <p className="text-sm text-[var(--muted-foreground)]">
          <strong>사용법:</strong> 좌측 소스 컬럼의 핸들(●)을 드래그하여 우측 온톨로지 속성에 연결하세요.
          연결선을 클릭하고 Delete 키로 삭제할 수 있습니다.
        </p>
        <p className="text-xs text-[var(--muted-foreground)] mt-2 opacity-75">
          💡 <strong>자동 저장:</strong> 매핑을 생성하거나 삭제하면 즉시 데이터베이스에 저장됩니다.
        </p>
      </div>
    </div>
  );
}
