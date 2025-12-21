"use client";

import { useRouter } from "next/navigation";
import { motion } from "framer-motion";
import {
  Database,
  MoreVertical,
  Trash2,
  Zap,
  Clock,
  Server,
  ExternalLink,
} from "lucide-react";
import { useState } from "react";
import { Badge } from "@/components/ui/Badge";
import { Button } from "@/components/ui/Button";
import type { SourceConnection } from "@/types/source";
import { DB_TYPE_CONFIG } from "@/types/source";
import {
  useDeleteSourceConnection,
  useTestConnection,
} from "@/hooks/useSourceConnections";

interface SourceCardProps {
  source: SourceConnection;
}

export function SourceCard({ source }: SourceCardProps) {
  const router = useRouter();
  const [showMenu, setShowMenu] = useState(false);
  const config = DB_TYPE_CONFIG[source.db_type];
  const deleteMutation = useDeleteSourceConnection();
  const testMutation = useTestConnection();

  const handleCardClick = () => {
    router.push(`/sources/${source.id}`);
  };

  const handleDelete = async () => {
    if (confirm("정말로 이 연결을 삭제하시겠습니까?")) {
      await deleteMutation.mutateAsync(source.id);
    }
    setShowMenu(false);
  };

  const handleTest = async () => {
    try {
      await testMutation.mutateAsync(source.id);
      alert("연결 테스트 성공!");
    } catch {
      alert("연결 테스트 실패");
    }
  };

  const formatDate = (dateStr: string | null) => {
    if (!dateStr) return "없음";
    return new Date(dateStr).toLocaleString("ko-KR", {
      year: "numeric",
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  };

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
            style={{ backgroundColor: `${config.color}15` }}
          >
            <Database className="w-5 h-5" style={{ color: config.color }} />
          </div>
          <div>
            <h3 className="font-semibold text-[var(--foreground)]">
              {source.name}
            </h3>
            <p className="text-sm text-[var(--muted-foreground)]">
              {config.label}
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
                  onClick={handleDelete}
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
      {source.description && (
        <p className="text-sm text-[var(--muted-foreground)] mb-4 line-clamp-2">
          {source.description}
        </p>
      )}

      {/* Connection Info */}
      <div className="space-y-2 mb-4">
        <div className="flex items-center gap-2 text-sm">
          <Server className="w-4 h-4 text-[var(--muted-foreground)]" />
          <span className="text-[var(--muted-foreground)]">Host:</span>
          <span className="font-mono text-[var(--foreground)]">
            {source.host}:{source.port}
          </span>
        </div>
        {source.database_name && (
          <div className="flex items-center gap-2 text-sm">
            <Database className="w-4 h-4 text-[var(--muted-foreground)]" />
            <span className="text-[var(--muted-foreground)]">DB:</span>
            <span className="font-mono text-[var(--foreground)]">
              {source.database_name}
            </span>
          </div>
        )}
        <div className="flex items-center gap-2 text-sm">
          <Clock className="w-4 h-4 text-[var(--muted-foreground)]" />
          <span className="text-[var(--muted-foreground)]">최근 연결:</span>
          <span className="text-[var(--foreground)]">
            {formatDate(source.last_connected_at)}
          </span>
        </div>
      </div>

      {/* Footer */}
      <div className="flex items-center justify-between pt-4 border-t border-[var(--border)]">
        <Badge variant={source.is_active ? "success" : "error"}>
          {source.is_active ? "활성" : "비활성"}
        </Badge>

        <div className="flex items-center gap-2">
          <Button
            size="sm"
            variant="ghost"
            onClick={(e) => {
              e.stopPropagation();
              handleTest();
            }}
            isLoading={testMutation.isPending}
          >
            <Zap className="w-3.5 h-3.5 mr-1.5" />
            테스트
          </Button>
          <Button
            size="sm"
            variant="secondary"
            onClick={(e) => {
              e.stopPropagation();
              handleCardClick();
            }}
          >
            <ExternalLink className="w-3.5 h-3.5 mr-1.5" />
            스키마
          </Button>
        </div>
      </div>
    </motion.div>
  );
}
