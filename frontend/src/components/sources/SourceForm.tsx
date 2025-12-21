"use client";

import { useState } from "react";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/Input";
import { Select } from "@/components/ui/Select";
import { useCreateSourceConnection, useCheckConnection } from "@/hooks/useSourceConnections";
import type { DBType, SourceConnectionCreate } from "@/types/source";
import { DB_TYPE_CONFIG } from "@/types/source";
import { Play, CheckCircle, AlertCircle } from "lucide-react";

interface SourceFormProps {
  onSuccess: () => void;
  onCancel: () => void;
}

export function SourceForm({ onSuccess, onCancel }: SourceFormProps) {
  const createMutation = useCreateSourceConnection();
  const checkMutation = useCheckConnection();

  const [formData, setFormData] = useState<SourceConnectionCreate>({
    name: "",
    description: "",
    db_type: "postgres",
    host: "",
    port: 5432,
    database_name: "",
    username: "",
    password: "",
  });

  const [errors, setErrors] = useState<Record<string, string>>({});
  const [testResult, setTestResult] = useState<{ success: boolean; message: string } | null>(null);

  const dbTypeOptions = Object.entries(DB_TYPE_CONFIG).map(([value, config]) => ({
    value,
    label: config.label,
  }));

  const handleDbTypeChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    const dbType = e.target.value as DBType;
    setFormData({
      ...formData,
      db_type: dbType,
      port: DB_TYPE_CONFIG[dbType].defaultPort,
    });
    setTestResult(null);
  };

  const validate = () => {
    const newErrors: Record<string, string> = {};

    if (!formData.name.trim()) {
      newErrors.name = "연결 이름을 입력해주세요";
    }
    if (!formData.host.trim()) {
      newErrors.host = "호스트 주소를 입력해주세요";
    }
    if (!formData.port || formData.port < 1 || formData.port > 65535) {
      newErrors.port = "유효한 포트 번호를 입력해주세요 (1-65535)";
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleTestConnection = async () => {
    setTestResult(null);
    if (!validate()) return;

    try {
      // Ensure port is an integer
      const payload = {
        ...formData,
        port: typeof formData.port === 'string' ? parseInt(formData.port, 10) : formData.port
      };
      const result = await checkMutation.mutateAsync(payload);
      setTestResult({ success: true, message: "연결 성공!" });
    } catch (err) {
      // Error response from API usually contains { success: false, error: "..." }
      // But axios/fetch wrapper might throw.
      setTestResult({ success: false, message: "연결 실패: 정보를 확인해주세요" });
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setTestResult(null);

    if (!validate()) return;

    try {
      await createMutation.mutateAsync(formData);
      onSuccess();
    } catch (err) {
      setErrors({ submit: err instanceof Error ? err.message : "등록에 실패했습니다" });
    }
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-5">
      <Input
        label="연결 이름 *"
        id="name"
        placeholder="예: Production ERP Database"
        value={formData.name}
        onChange={(e) => setFormData({ ...formData, name: e.target.value })}
        error={errors.name}
      />

      <Input
        label="설명"
        id="description"
        placeholder="이 데이터 소스에 대한 설명"
        value={formData.description}
        onChange={(e) =>
          setFormData({ ...formData, description: e.target.value })
        }
      />

      <Select
        label="데이터베이스 타입 *"
        id="db_type"
        value={formData.db_type}
        onChange={handleDbTypeChange}
        options={dbTypeOptions}
      />

      <div className="grid grid-cols-2 gap-4">
        <Input
          label="호스트 *"
          id="host"
          placeholder="예: db.company.com"
          value={formData.host}
          onChange={(e) => setFormData({ ...formData, host: e.target.value })}
          error={errors.host}
        />

        <Input
          label="포트 *"
          id="port"
          type="number"
          placeholder="5432"
          value={formData.port}
          onChange={(e) =>
            setFormData({ ...formData, port: parseInt(e.target.value) || 0 })
          }
          error={errors.port}
        />
      </div>

      <Input
        label="데이터베이스 이름"
        id="database_name"
        placeholder="예: production_db"
        value={formData.database_name}
        onChange={(e) =>
          setFormData({ ...formData, database_name: e.target.value })
        }
      />

      <div className="grid grid-cols-2 gap-4">
        <Input
          label="사용자명"
          id="username"
          placeholder="db_user"
          value={formData.username}
          onChange={(e) =>
            setFormData({ ...formData, username: e.target.value })
          }
        />

        <Input
          label="비밀번호"
          id="password"
          type="password"
          placeholder="••••••••"
          value={formData.password}
          onChange={(e) =>
            setFormData({ ...formData, password: e.target.value })
          }
        />
      </div>

      {/* Test Result Message */}
      {testResult && (
        <div className={`flex items-center gap-2 p-3 rounded-lg text-sm ${testResult.success ? 'bg-green-50 text-green-700 dark:bg-green-900/20' : 'bg-red-50 text-red-700 dark:bg-red-900/20'}`}>
          {testResult.success ? <CheckCircle className="w-4 h-4" /> : <AlertCircle className="w-4 h-4" />}
          {testResult.message}
        </div>
      )}

      {errors.submit && (
        <p className="text-sm text-[var(--error)] bg-red-50 dark:bg-red-900/20 p-3 rounded-lg">
          {errors.submit}
        </p>
      )}

      <div className="flex gap-3 pt-4 border-t border-[var(--border)]">
        <Button
          type="button"
          variant="secondary"
          onClick={onCancel}
          className="w-24"
        >
          취소
        </Button>

        <div className="flex-1" />

        <Button
          type="button"
          variant="secondary"
          onClick={handleTestConnection}
          isLoading={checkMutation.isPending}
          disabled={createMutation.isPending}
        >
          <Play className="w-4 h-4 mr-2" />
          연결 테스트
        </Button>

        <Button
          type="submit"
          variant="primary"
          className="w-32"
          isLoading={createMutation.isPending}
          disabled={checkMutation.isPending}
        >
          연결 등록
        </Button>
      </div>
    </form>
  );
}
