"use client";

import { use } from "react";
import Link from "next/link";
import { motion } from "framer-motion";
import {
  ArrowLeft,
  Database,
  Server,
  Clock,
  CheckCircle2,
  XCircle,
  Loader2,
} from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Badge } from "@/components/ui/Badge";
import { SchemaBrowser } from "@/components/schema/SchemaBrowser";
import { useSourceConnection } from "@/hooks/useSourceTables";
import { useTestConnection } from "@/hooks/useSourceConnections";
import { DB_TYPE_CONFIG } from "@/types/source";

interface PageProps {
  params: Promise<{ id: string }>;
}

export default function SourceDetailPage({ params }: PageProps) {
  const { id } = use(params);
  const { data: source, isLoading, error } = useSourceConnection(id);
  const testMutation = useTestConnection();

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 animate-spin text-[var(--primary)]" />
      </div>
    );
  }

  if (error || !source) {
    return (
      <div className="flex flex-col items-center justify-center h-64">
        <XCircle className="w-12 h-12 text-[var(--error)] mb-4" />
        <h2 className="text-lg font-semibold text-[var(--foreground)]">
          소스를 찾을 수 없습니다
        </h2>
        <p className="text-[var(--muted-foreground)] mt-2">
          요청한 데이터 소스가 존재하지 않거나 삭제되었습니다.
        </p>
        <Link href="/sources">
          <Button variant="secondary" className="mt-4">
            <ArrowLeft className="w-4 h-4 mr-2" />
            목록으로 돌아가기
          </Button>
        </Link>
      </div>
    );
  }

  const dbConfig = DB_TYPE_CONFIG[source.db_type];

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
      <div className="mb-6">
        <Link
          href="/sources"
          className="inline-flex items-center text-sm text-[var(--muted-foreground)] hover:text-[var(--foreground)] mb-4"
        >
          <ArrowLeft className="w-4 h-4 mr-1" />
          데이터 소스 목록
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
                style={{ backgroundColor: `${dbConfig.color}20` }}
              >
                <Database className="w-6 h-6" style={{ color: dbConfig.color }} />
              </div>
              <div>
                <h1 className="text-xl font-bold text-[var(--foreground)]">
                  {source.name}
                </h1>
                <p className="text-sm text-[var(--muted-foreground)] mt-1">
                  {source.description || "설명 없음"}
                </p>
              </div>
            </div>

            <div className="flex items-center gap-2">
              <Badge variant={source.is_active ? "success" : "error"}>
                {source.is_active ? "활성" : "비활성"}
              </Badge>
              <Button
                size="sm"
                variant="secondary"
                onClick={() => testMutation.mutate(source.id)}
                isLoading={testMutation.isPending}
              >
                연결 테스트
              </Button>
            </div>
          </div>

          {/* Connection Info */}
          <div className="mt-6 grid grid-cols-2 md:grid-cols-4 gap-4">
            <InfoItem
              icon={<Database className="w-4 h-4" />}
              label="데이터베이스 유형"
              value={dbConfig.label}
            />
            <InfoItem
              icon={<Server className="w-4 h-4" />}
              label="호스트"
              value={`${source.host}:${source.port}`}
            />
            <InfoItem
              icon={<Database className="w-4 h-4" />}
              label="데이터베이스"
              value={source.database_name || "-"}
            />
            <InfoItem
              icon={<Clock className="w-4 h-4" />}
              label="마지막 연결"
              value={
                source.last_connected_at
                  ? new Date(source.last_connected_at).toLocaleDateString("ko-KR")
                  : "없음"
              }
            />
          </div>

          {/* Test Result */}
          {testMutation.isSuccess && (
            <motion.div
              initial={{ opacity: 0, height: 0 }}
              animate={{ opacity: 1, height: "auto" }}
              className="mt-4 p-3 rounded-lg bg-green-50 dark:bg-green-900/20 flex items-center gap-2"
            >
              <CheckCircle2 className="w-4 h-4 text-green-600 dark:text-green-400" />
              <span className="text-sm text-green-700 dark:text-green-400">
                연결 테스트 성공
              </span>
            </motion.div>
          )}
          {testMutation.isError && (
            <motion.div
              initial={{ opacity: 0, height: 0 }}
              animate={{ opacity: 1, height: "auto" }}
              className="mt-4 p-3 rounded-lg bg-red-50 dark:bg-red-900/20 flex items-center gap-2"
            >
              <XCircle className="w-4 h-4 text-red-600 dark:text-red-400" />
              <span className="text-sm text-red-700 dark:text-red-400">
                연결 테스트 실패: {testMutation.error.message}
              </span>
            </motion.div>
          )}
        </motion.div>
      </div>

      {/* Schema Browser */}
      <motion.div
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ delay: 0.1 }}
        className="flex-1 bg-[var(--card)] rounded-xl border border-[var(--border)] p-6 min-h-[500px]"
      >
        <SchemaBrowser connectionId={source.id} />
      </motion.div>
    </div>
  );
}

function InfoItem({
  icon,
  label,
  value,
}: {
  icon: React.ReactNode;
  label: string;
  value: string;
}) {
  return (
    <div className="flex items-start gap-2">
      <div className="text-[var(--muted-foreground)] mt-0.5">{icon}</div>
      <div>
        <div className="text-xs text-[var(--muted-foreground)]">{label}</div>
        <div className="text-sm font-medium text-[var(--foreground)]">{value}</div>
      </div>
    </div>
  );
}
