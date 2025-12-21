"use client";

import { useState } from "react";
import { motion, AnimatePresence } from "framer-motion";
import {
  Table2,
  RefreshCw,
  ChevronRight,
  Database,
  Key,
  Hash,
  AlertCircle,
  CheckCircle2,
  Loader2,
} from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Badge } from "@/components/ui/Badge";
import { useSourceTables, useCrawlSchema } from "@/hooks/useSourceTables";
import type { SourceTable, SourceColumn } from "@/types/source";

interface SchemaBrowserProps {
  connectionId: string;
}

export function SchemaBrowser({ connectionId }: SchemaBrowserProps) {
  const [selectedTable, setSelectedTable] = useState<SourceTable | null>(null);
  const [crawlMessage, setCrawlMessage] = useState<{
    type: "success" | "error";
    text: string;
  } | null>(null);

  const { data, isLoading, error, refetch } = useSourceTables(connectionId);
  const crawlMutation = useCrawlSchema();

  const handleCrawl = async () => {
    setCrawlMessage(null);
    try {
      const result = await crawlMutation.mutateAsync(connectionId);
      setCrawlMessage({
        type: "success",
        text: `스키마 동기화 완료: ${result.tables_created}개 테이블 생성, ${result.tables_updated}개 업데이트`,
      });
      refetch();
    } catch (err) {
      setCrawlMessage({
        type: "error",
        text: err instanceof Error ? err.message : "스키마 동기화 실패",
      });
    }
  };

  // Group tables by schema
  const tablesBySchema = data?.items.reduce((acc, table) => {
    const schema = table.schema_name || "default";
    if (!acc[schema]) acc[schema] = [];
    acc[schema].push(table);
    return acc;
  }, {} as Record<string, SourceTable[]>) || {};

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
      <div className="flex items-center justify-between mb-4">
        <div>
          <h3 className="text-lg font-semibold text-[var(--foreground)]">
            스키마 브라우저
          </h3>
          <p className="text-sm text-[var(--muted-foreground)]">
            {data?.total || 0}개의 테이블
          </p>
        </div>
        <Button
          onClick={handleCrawl}
          isLoading={crawlMutation.isPending}
          size="sm"
        >
          <RefreshCw className="w-4 h-4 mr-2" />
          스키마 동기화
        </Button>
      </div>

      {/* Crawl Message */}
      <AnimatePresence>
        {crawlMessage && (
          <motion.div
            initial={{ opacity: 0, height: 0 }}
            animate={{ opacity: 1, height: "auto" }}
            exit={{ opacity: 0, height: 0 }}
            className={`mb-4 p-3 rounded-lg flex items-center gap-2 ${
              crawlMessage.type === "success"
                ? "bg-green-50 dark:bg-green-900/20 text-green-700 dark:text-green-400"
                : "bg-red-50 dark:bg-red-900/20 text-red-700 dark:text-red-400"
            }`}
          >
            {crawlMessage.type === "success" ? (
              <CheckCircle2 className="w-4 h-4" />
            ) : (
              <AlertCircle className="w-4 h-4" />
            )}
            <span className="text-sm">{crawlMessage.text}</span>
          </motion.div>
        )}
      </AnimatePresence>

      {/* Content */}
      <div className="flex-1 flex gap-4 min-h-0">
        {/* Table List */}
        <div className="w-1/2 flex flex-col border border-[var(--border)] rounded-lg overflow-hidden">
          <div className="px-4 py-2 bg-[var(--muted)] border-b border-[var(--border)]">
            <span className="text-sm font-medium text-[var(--foreground)]">
              테이블 목록
            </span>
          </div>

          <div className="flex-1 overflow-y-auto">
            {isLoading ? (
              <div className="flex items-center justify-center h-32">
                <Loader2 className="w-6 h-6 animate-spin text-[var(--muted-foreground)]" />
              </div>
            ) : error ? (
              <div className="flex flex-col items-center justify-center h-32 text-[var(--error)]">
                <AlertCircle className="w-6 h-6 mb-2" />
                <span className="text-sm">테이블을 불러올 수 없습니다</span>
              </div>
            ) : data?.items.length === 0 ? (
              <div className="flex flex-col items-center justify-center h-32 text-[var(--muted-foreground)]">
                <Database className="w-8 h-8 mb-2" />
                <span className="text-sm">테이블이 없습니다</span>
                <span className="text-xs mt-1">스키마 동기화를 실행하세요</span>
              </div>
            ) : (
              <div className="divide-y divide-[var(--border)]">
                {Object.entries(tablesBySchema).map(([schema, tables]) => (
                  <div key={schema}>
                    <div className="px-4 py-2 bg-[var(--accent)] text-xs font-medium text-[var(--muted-foreground)] uppercase tracking-wider">
                      {schema}
                    </div>
                    {tables.map((table) => (
                      <button
                        key={table.id}
                        onClick={() => setSelectedTable(table)}
                        className={`w-full px-4 py-3 flex items-center gap-3 hover:bg-[var(--accent)] transition-colors text-left ${
                          selectedTable?.id === table.id
                            ? "bg-[var(--accent)]"
                            : ""
                        }`}
                      >
                        <Table2 className="w-4 h-4 text-[var(--muted-foreground)]" />
                        <div className="flex-1 min-w-0">
                          <div className="text-sm font-medium text-[var(--foreground)] truncate">
                            {table.table_name}
                          </div>
                          {table.comment && (
                            <div className="text-xs text-[var(--muted-foreground)] truncate">
                              {table.comment}
                            </div>
                          )}
                        </div>
                        <Badge variant="secondary" className="text-xs">
                          {table.columns?.length || 0}
                        </Badge>
                        <ChevronRight className="w-4 h-4 text-[var(--muted-foreground)]" />
                      </button>
                    ))}
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>

        {/* Column Detail */}
        <div className="w-1/2 flex flex-col border border-[var(--border)] rounded-lg overflow-hidden">
          <div className="px-4 py-2 bg-[var(--muted)] border-b border-[var(--border)]">
            <span className="text-sm font-medium text-[var(--foreground)]">
              {selectedTable ? selectedTable.table_name : "컬럼 상세"}
            </span>
          </div>

          <div className="flex-1 overflow-y-auto">
            {!selectedTable ? (
              <div className="flex flex-col items-center justify-center h-32 text-[var(--muted-foreground)]">
                <Table2 className="w-8 h-8 mb-2" />
                <span className="text-sm">테이블을 선택하세요</span>
              </div>
            ) : selectedTable.columns?.length === 0 ? (
              <div className="flex flex-col items-center justify-center h-32 text-[var(--muted-foreground)]">
                <Hash className="w-8 h-8 mb-2" />
                <span className="text-sm">컬럼이 없습니다</span>
              </div>
            ) : (
              <div className="divide-y divide-[var(--border)]">
                {selectedTable.columns?.map((column) => (
                  <ColumnRow key={column.id} column={column} />
                ))}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

function ColumnRow({ column }: { column: SourceColumn }) {
  return (
    <div className="px-4 py-3 hover:bg-[var(--accent)] transition-colors">
      <div className="flex items-center gap-2">
        {column.is_primary_key ? (
          <Key className="w-4 h-4 text-yellow-500" />
        ) : (
          <Hash className="w-4 h-4 text-[var(--muted-foreground)]" />
        )}
        <span className="text-sm font-medium text-[var(--foreground)]">
          {column.column_name}
        </span>
        {column.is_primary_key && (
          <Badge variant="warning" className="text-xs">
            PK
          </Badge>
        )}
        {!column.is_nullable && (
          <Badge variant="destructive" className="text-xs">
            NOT NULL
          </Badge>
        )}
      </div>
      <div className="mt-1 ml-6 flex items-center gap-2">
        <Badge variant="outline" className="text-xs font-mono">
          {column.data_type}
        </Badge>
        {column.comment && (
          <span className="text-xs text-[var(--muted-foreground)]">
            {column.comment}
          </span>
        )}
      </div>
    </div>
  );
}
