"use client";

import { use, useEffect } from "react";
import { useSearchParams } from "next/navigation";
import Link from "next/link";
import { motion } from "framer-motion";
import {
  ArrowLeft,
  Box,
  Edit,
  Loader2,
  XCircle,
} from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Badge } from "@/components/ui/Badge";
import { Modal } from "@/components/ui/Modal";
import { PropertyList } from "@/components/ontology/PropertyList";
import { OntologyTypeForm } from "@/components/ontology/OntologyTypeForm";
import { useOntologyType } from "@/hooks/useOntology";
import { useState } from "react";

interface PageProps {
  params: Promise<{ id: string }>;
}

export default function OntologyDetailPage({ params }: PageProps) {
  const { id } = use(params);
  const searchParams = useSearchParams();
  const { data: type, isLoading, error, refetch } = useOntologyType(id);
  const [isEditModalOpen, setIsEditModalOpen] = useState(false);

  // Open edit modal if ?edit=true in URL
  useEffect(() => {
    if (searchParams.get("edit") === "true" && type) {
      setIsEditModalOpen(true);
    }
  }, [searchParams, type]);

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 animate-spin text-[var(--primary)]" />
      </div>
    );
  }

  if (error || !type) {
    return (
      <div className="flex flex-col items-center justify-center h-64">
        <XCircle className="w-12 h-12 text-[var(--error)] mb-4" />
        <h2 className="text-lg font-semibold text-[var(--foreground)]">
          객체 타입을 찾을 수 없습니다
        </h2>
        <p className="text-[var(--muted-foreground)] mt-2">
          요청한 객체 타입이 존재하지 않거나 삭제되었습니다.
        </p>
        <Link href="/ontology">
          <Button variant="secondary" className="mt-4">
            <ArrowLeft className="w-4 h-4 mr-2" />
            목록으로 돌아가기
          </Button>
        </Link>
      </div>
    );
  }

  const color = type.color || "#3B82F6";

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
      <div className="mb-6">
        <Link
          href="/ontology"
          className="inline-flex items-center text-sm text-[var(--muted-foreground)] hover:text-[var(--foreground)] mb-4"
        >
          <ArrowLeft className="w-4 h-4 mr-1" />
          온톨로지 목록
        </Link>

        <motion.div
          initial={{ opacity: 0, y: 10 }}
          animate={{ opacity: 1, y: 0 }}
          className="bg-[var(--card)] rounded-xl border border-[var(--border)] p-6"
        >
          <div className="flex items-start justify-between">
            <div className="flex items-center gap-4">
              <div
                className="w-12 h-12 rounded-xl flex items-center justify-center"
                style={{ backgroundColor: `${color}20` }}
              >
                <Box className="w-6 h-6" style={{ color }} />
              </div>
              <div>
                <h1 className="text-xl font-bold text-[var(--foreground)]">
                  {type.display_name}
                </h1>
                <p className="text-sm text-[var(--muted-foreground)] font-mono mt-1">
                  {type.name}
                </p>
              </div>
            </div>

            <div className="flex items-center gap-2">
              <Badge variant={type.is_active ? "success" : "error"}>
                {type.is_active ? "활성" : "비활성"}
              </Badge>
              <Button
                size="sm"
                variant="secondary"
                onClick={() => setIsEditModalOpen(true)}
              >
                <Edit className="w-4 h-4 mr-1" />
                수정
              </Button>
            </div>
          </div>

          {type.description && (
            <p className="mt-4 text-[var(--muted-foreground)]">
              {type.description}
            </p>
          )}

          <div className="mt-4 flex items-center gap-4 text-sm text-[var(--muted-foreground)]">
            <span>
              속성 {type.properties?.length || 0}개
            </span>
            <span>
              생성일: {new Date(type.created_at).toLocaleDateString("ko-KR")}
            </span>
          </div>
        </motion.div>
      </div>

      {/* Property List */}
      <motion.div
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ delay: 0.1 }}
        className="flex-1 bg-[var(--card)] rounded-xl border border-[var(--border)] p-6"
      >
        <PropertyList type={type} onUpdate={refetch} />
      </motion.div>

      {/* Edit Modal */}
      <Modal
        isOpen={isEditModalOpen}
        onClose={() => setIsEditModalOpen(false)}
        title="객체 타입 수정"
        size="lg"
      >
        <OntologyTypeForm
          initialData={type}
          onSuccess={() => {
            setIsEditModalOpen(false);
            refetch();
          }}
          onCancel={() => setIsEditModalOpen(false)}
        />
      </Modal>
    </div>
  );
}
