"use client";

import { useState } from "react";
import { motion } from "framer-motion";
import { GitBranch, Database, Box, ArrowRight } from "lucide-react";
import { MappingEditor } from "@/components/mapping/MappingEditor";
import { useSourceConnections } from "@/hooks/useSourceConnections";
import { useOntologyTypes } from "@/hooks/useOntology";

export default function MappingPage() {
  const [selectedSource, setSelectedSource] = useState<string | null>(null);
  const [selectedOntology, setSelectedOntology] = useState<string | null>(null);

  const { data: sourcesData, isLoading: sourcesLoading } = useSourceConnections();
  const { data: ontologyData, isLoading: ontologyLoading } = useOntologyTypes();

  const sources = sourcesData?.items || [];
  const ontologyTypes = ontologyData?.items || [];

  const showEditor = selectedSource && selectedOntology;

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-[var(--foreground)]">
          매핑 에디터
        </h1>
        <p className="text-[var(--muted-foreground)] mt-1">
          소스 테이블 컬럼을 온톨로지 속성에 매핑합니다
        </p>
      </div>

      {/* Selection Panel */}
      <motion.div
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: 1, y: 0 }}
        className="bg-[var(--card)] rounded-xl border border-[var(--border)] p-6 mb-6"
      >
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6 items-center">
          {/* Source Selection */}
          <div>
            <label className="flex items-center gap-2 text-sm font-medium text-[var(--foreground)] mb-2">
              <Database className="w-4 h-4" />
              데이터 소스
            </label>
            <select
              value={selectedSource || ""}
              onChange={(e) => setSelectedSource(e.target.value || null)}
              disabled={sourcesLoading}
              className="w-full px-4 py-2 rounded-lg border border-[var(--border)] bg-[var(--background)] text-[var(--foreground)] focus:outline-none focus:ring-2 focus:ring-[var(--primary)]"
            >
              <option value="">소스 선택...</option>
              {sources.map((source) => (
                <option key={source.id} value={source.id}>
                  {source.name} ({source.db_type})
                </option>
              ))}
            </select>
          </div>

          {/* Arrow */}
          <div className="hidden md:flex justify-center">
            <ArrowRight className="w-8 h-8 text-[var(--muted-foreground)]" />
          </div>

          {/* Ontology Selection */}
          <div>
            <label className="flex items-center gap-2 text-sm font-medium text-[var(--foreground)] mb-2">
              <Box className="w-4 h-4" />
              온톨로지 타입
            </label>
            <select
              value={selectedOntology || ""}
              onChange={(e) => setSelectedOntology(e.target.value || null)}
              disabled={ontologyLoading}
              className="w-full px-4 py-2 rounded-lg border border-[var(--border)] bg-[var(--background)] text-[var(--foreground)] focus:outline-none focus:ring-2 focus:ring-[var(--primary)]"
            >
              <option value="">온톨로지 타입 선택...</option>
              {ontologyTypes.map((type) => (
                <option key={type.id} value={type.id}>
                  {type.display_name} ({type.properties?.length || 0} 속성)
                </option>
              ))}
            </select>
          </div>
        </div>
      </motion.div>

      {/* Editor or Empty State */}
      <motion.div
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ delay: 0.1 }}
        className="flex-1 bg-[var(--card)] rounded-xl border border-[var(--border)] overflow-hidden min-h-[600px]"
      >
        {showEditor ? (
          <MappingEditor
            sourceConnectionId={selectedSource}
            ontologyTypeId={selectedOntology}
          />
        ) : (
          <div className="flex flex-col items-center justify-center h-full text-[var(--muted-foreground)]">
            <GitBranch className="w-16 h-16 mb-4 opacity-30" />
            <h3 className="text-lg font-medium text-[var(--foreground)] mb-2">
              매핑을 시작하려면
            </h3>
            <p className="text-center max-w-md">
              위에서 데이터 소스와 온톨로지 타입을 선택하세요.
              <br />
              소스 컬럼과 온톨로지 속성을 드래그 앤 드롭으로 연결할 수 있습니다.
            </p>
          </div>
        )}
      </motion.div>
    </div>
  );
}
