"use client";

import { useState } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { Plus, Box, RefreshCw, Search } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/Input";
import { Modal } from "@/components/ui/Modal";
import { OntologyCard } from "./OntologyCard";
import { OntologyTypeForm } from "./OntologyTypeForm";
import { useOntologyTypes } from "@/hooks/useOntology";

export function OntologyList() {
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState("");
  const { data, isLoading, error, refetch } = useOntologyTypes();

  const filteredTypes =
    data?.items.filter(
      (type) =>
        type.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
        type.display_name.toLowerCase().includes(searchQuery.toLowerCase()) ||
        type.description?.toLowerCase().includes(searchQuery.toLowerCase())
    ) || [];

  if (error) {
    return (
      <div className="flex flex-col items-center justify-center py-16">
        <div className="w-16 h-16 bg-red-100 dark:bg-red-900/30 rounded-full flex items-center justify-center mb-4">
          <Box className="w-8 h-8 text-[var(--error)]" />
        </div>
        <h3 className="text-lg font-medium text-[var(--foreground)] mb-2">
          데이터를 불러올 수 없습니다
        </h3>
        <p className="text-[var(--muted-foreground)] mb-4">
          백엔드 서버가 실행 중인지 확인해주세요
        </p>
        <Button onClick={() => refetch()} variant="secondary">
          <RefreshCw className="w-4 h-4 mr-2" />
          다시 시도
        </Button>
      </div>
    );
  }

  return (
    <div>
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-8">
        <div>
          <h1 className="text-2xl font-bold text-[var(--foreground)]">
            온톨로지 정의
          </h1>
          <p className="text-[var(--muted-foreground)] mt-1">
            비즈니스 객체 타입과 속성을 정의합니다
          </p>
        </div>

        <Button onClick={() => setIsModalOpen(true)}>
          <Plus className="w-4 h-4 mr-2" />
          새 객체 타입
        </Button>
      </div>

      {/* Search & Stats */}
      <div className="flex flex-col sm:flex-row gap-4 mb-6">
        <div className="relative flex-1 max-w-md">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-[var(--muted-foreground)]" />
          <Input
            placeholder="이름, 설명으로 검색..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="pl-10"
          />
        </div>

        <div className="flex items-center gap-4 text-sm text-[var(--muted-foreground)]">
          <span>전체 {data?.total || 0}개</span>
          <Button
            size="sm"
            variant="ghost"
            onClick={() => refetch()}
            isLoading={isLoading}
          >
            <RefreshCw className="w-4 h-4" />
          </Button>
        </div>
      </div>

      {/* Loading State */}
      {isLoading && (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {[1, 2, 3].map((i) => (
            <div
              key={i}
              className="bg-[var(--card)] rounded-xl border border-[var(--border)] p-5 animate-pulse"
            >
              <div className="flex items-center gap-3 mb-4">
                <div className="w-10 h-10 bg-[var(--muted)] rounded-lg" />
                <div className="space-y-2">
                  <div className="w-32 h-4 bg-[var(--muted)] rounded" />
                  <div className="w-20 h-3 bg-[var(--muted)] rounded" />
                </div>
              </div>
              <div className="space-y-2">
                <div className="w-full h-3 bg-[var(--muted)] rounded" />
                <div className="w-3/4 h-3 bg-[var(--muted)] rounded" />
              </div>
            </div>
          ))}
        </div>
      )}

      {/* Empty State */}
      {!isLoading && filteredTypes.length === 0 && (
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          className="flex flex-col items-center justify-center py-16 bg-[var(--card)] rounded-xl border border-dashed border-[var(--border)]"
        >
          <div className="w-16 h-16 bg-[var(--accent)] rounded-full flex items-center justify-center mb-4">
            <Box className="w-8 h-8 text-[var(--primary)]" />
          </div>
          <h3 className="text-lg font-medium text-[var(--foreground)] mb-2">
            {searchQuery ? "검색 결과가 없습니다" : "정의된 객체 타입이 없습니다"}
          </h3>
          <p className="text-[var(--muted-foreground)] mb-4 text-center max-w-md">
            {searchQuery
              ? "다른 검색어로 시도해보세요"
              : "새 객체 타입을 추가하여 비즈니스 객체를 정의하세요"}
          </p>
          {!searchQuery && (
            <Button onClick={() => setIsModalOpen(true)}>
              <Plus className="w-4 h-4 mr-2" />
              첫 번째 객체 타입 추가
            </Button>
          )}
        </motion.div>
      )}

      {/* Ontology Cards Grid */}
      <AnimatePresence mode="popLayout">
        {!isLoading && filteredTypes.length > 0 && (
          <motion.div
            layout
            className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6"
          >
            {filteredTypes.map((type) => (
              <OntologyCard key={type.id} type={type} />
            ))}
          </motion.div>
        )}
      </AnimatePresence>

      {/* Add Modal */}
      <Modal
        isOpen={isModalOpen}
        onClose={() => setIsModalOpen(false)}
        title="새 객체 타입 정의"
        size="lg"
      >
        <OntologyTypeForm
          onSuccess={() => setIsModalOpen(false)}
          onCancel={() => setIsModalOpen(false)}
        />
      </Modal>
    </div>
  );
}
