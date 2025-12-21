"use client";

import { useRouter } from "next/navigation";
import { motion } from "framer-motion";
import {
  Box,
  MoreVertical,
  Trash2,
  Edit,
  Hash,
  Key,
} from "lucide-react";
import { useState } from "react";
import { Badge } from "@/components/ui/Badge";
import { useDeleteOntologyType } from "@/hooks/useOntology";
import type { OntologyType } from "@/types/ontology";

interface OntologyCardProps {
  type: OntologyType;
}

export function OntologyCard({ type }: OntologyCardProps) {
  const router = useRouter();
  const [showMenu, setShowMenu] = useState(false);
  const deleteMutation = useDeleteOntologyType();

  const handleCardClick = () => {
    router.push(`/ontology/${type.id}`);
  };

  const handleDelete = async () => {
    if (confirm(`"${type.display_name}" 객체 타입을 삭제하시겠습니까?`)) {
      await deleteMutation.mutateAsync(type.id);
    }
    setShowMenu(false);
  };

  const color = type.color || "#3B82F6";
  const propertyCount = type.properties?.length || 0;
  const pkCount = type.properties?.filter((p) => p.is_primary_key).length || 0;

  return (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -20 }}
      whileHover={{ y: -4 }}
      transition={{ duration: 0.2 }}
      onClick={handleCardClick}
      className="relative bg-[var(--card)] rounded-xl border border-[var(--border)] p-5 shadow-sm hover:shadow-lg transition-shadow cursor-pointer"
    >
      {/* Header */}
      <div className="flex items-start justify-between mb-4">
        <div className="flex items-center gap-3">
          <div
            className="p-2.5 rounded-lg"
            style={{ backgroundColor: `${color}15` }}
          >
            <Box className="w-5 h-5" style={{ color }} />
          </div>
          <div>
            <h3 className="font-semibold text-[var(--foreground)]">
              {type.display_name}
            </h3>
            <p className="text-sm text-[var(--muted-foreground)] font-mono">
              {type.name}
            </p>
          </div>
        </div>

        <div className="relative">
          <button
            onClick={(e) => {
              e.stopPropagation();
              setShowMenu(!showMenu);
            }}
            className="p-1.5 rounded-lg text-[var(--muted-foreground)] hover:text-[var(--foreground)] hover:bg-[var(--secondary)] transition-colors"
          >
            <MoreVertical className="w-4 h-4" />
          </button>

          {showMenu && (
            <>
              <div
                className="fixed inset-0 z-10"
                onClick={() => setShowMenu(false)}
              />
              <motion.div
                initial={{ opacity: 0, scale: 0.95 }}
                animate={{ opacity: 1, scale: 1 }}
                className="absolute right-0 mt-1 w-36 bg-[var(--card)] rounded-lg border border-[var(--border)] shadow-lg z-20 overflow-hidden"
              >
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    router.push(`/ontology/${type.id}?edit=true`);
                    setShowMenu(false);
                  }}
                  className="w-full flex items-center gap-2 px-3 py-2 text-sm text-[var(--foreground)] hover:bg-[var(--accent)] transition-colors"
                >
                  <Edit className="w-4 h-4" />
                  수정
                </button>
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    handleDelete();
                  }}
                  disabled={deleteMutation.isPending}
                  className="w-full flex items-center gap-2 px-3 py-2 text-sm text-[var(--error)] hover:bg-red-50 dark:hover:bg-red-900/20 transition-colors"
                >
                  <Trash2 className="w-4 h-4" />
                  삭제
                </button>
              </motion.div>
            </>
          )}
        </div>
      </div>

      {/* Description */}
      {type.description && (
        <p className="text-sm text-[var(--muted-foreground)] mb-4 line-clamp-2">
          {type.description}
        </p>
      )}

      {/* Property Stats */}
      <div className="flex items-center gap-4 mb-4">
        <div className="flex items-center gap-2 text-sm">
          <Hash className="w-4 h-4 text-[var(--muted-foreground)]" />
          <span className="text-[var(--muted-foreground)]">속성:</span>
          <span className="font-medium text-[var(--foreground)]">
            {propertyCount}개
          </span>
        </div>
        {pkCount > 0 && (
          <div className="flex items-center gap-2 text-sm">
            <Key className="w-4 h-4 text-yellow-500" />
            <span className="text-[var(--muted-foreground)]">PK:</span>
            <span className="font-medium text-[var(--foreground)]">
              {pkCount}개
            </span>
          </div>
        )}
      </div>

      {/* Footer */}
      <div className="flex items-center justify-between pt-4 border-t border-[var(--border)]">
        <Badge variant={type.is_active ? "success" : "error"}>
          {type.is_active ? "활성" : "비활성"}
        </Badge>

        <span className="text-xs text-[var(--muted-foreground)]">
          {new Date(type.created_at).toLocaleDateString("ko-KR")}
        </span>
      </div>
    </motion.div>
  );
}
