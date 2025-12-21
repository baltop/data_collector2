"use client";

import { useState } from "react";
import { Box, Check } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/Input";
import { useCreateOntologyType, useUpdateOntologyType } from "@/hooks/useOntology";
import { ONTOLOGY_COLORS } from "@/types/ontology";
import type { OntologyType, CreateOntologyTypeRequest } from "@/types/ontology";

interface OntologyTypeFormProps {
  initialData?: OntologyType;
  onSuccess: () => void;
  onCancel: () => void;
}

export function OntologyTypeForm({
  initialData,
  onSuccess,
  onCancel,
}: OntologyTypeFormProps) {
  const isEditing = !!initialData;

  const [formData, setFormData] = useState<CreateOntologyTypeRequest>({
    name: initialData?.name || "",
    display_name: initialData?.display_name || "",
    description: initialData?.description || "",
    color: initialData?.color || ONTOLOGY_COLORS[0],
  });

  const [errors, setErrors] = useState<Record<string, string>>({});

  const createMutation = useCreateOntologyType();
  const updateMutation = useUpdateOntologyType();

  const validateForm = (): boolean => {
    const newErrors: Record<string, string> = {};

    if (!formData.name.trim()) {
      newErrors.name = "식별자는 필수입니다";
    } else if (!/^[a-z][a-z0-9_]*$/.test(formData.name)) {
      newErrors.name = "소문자, 숫자, 밑줄만 사용 가능 (소문자로 시작)";
    }

    if (!formData.display_name.trim()) {
      newErrors.display_name = "표시명은 필수입니다";
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!validateForm()) return;

    try {
      if (isEditing) {
        await updateMutation.mutateAsync({
          id: initialData.id,
          data: formData,
        });
      } else {
        await createMutation.mutateAsync(formData);
      }
      onSuccess();
    } catch (error) {
      if (error instanceof Error) {
        setErrors({ submit: error.message });
      }
    }
  };

  const isLoading = createMutation.isPending || updateMutation.isPending;

  return (
    <form onSubmit={handleSubmit} className="space-y-6">
      {/* Color Selection */}
      <div>
        <label className="block text-sm font-medium text-[var(--foreground)] mb-2">
          색상
        </label>
        <div className="flex items-center gap-2 flex-wrap">
          {ONTOLOGY_COLORS.map((color) => (
            <button
              key={color}
              type="button"
              onClick={() => setFormData((prev) => ({ ...prev, color }))}
              className="w-8 h-8 rounded-lg flex items-center justify-center transition-transform hover:scale-110"
              style={{ backgroundColor: color }}
            >
              {formData.color === color && (
                <Check className="w-4 h-4 text-white" />
              )}
            </button>
          ))}
        </div>
      </div>

      {/* Preview */}
      <div className="p-4 bg-[var(--accent)] rounded-lg">
        <div className="flex items-center gap-3">
          <div
            className="p-2.5 rounded-lg"
            style={{ backgroundColor: `${formData.color}15` }}
          >
            <Box className="w-5 h-5" style={{ color: formData.color }} />
          </div>
          <div>
            <div className="font-semibold text-[var(--foreground)]">
              {formData.display_name || "표시명"}
            </div>
            <div className="text-sm text-[var(--muted-foreground)] font-mono">
              {formData.name || "identifier"}
            </div>
          </div>
        </div>
      </div>

      {/* Name (identifier) */}
      <div>
        <label
          htmlFor="name"
          className="block text-sm font-medium text-[var(--foreground)] mb-2"
        >
          식별자 (영문) <span className="text-[var(--error)]">*</span>
        </label>
        <Input
          id="name"
          value={formData.name}
          onChange={(e) =>
            setFormData((prev) => ({ ...prev, name: e.target.value.toLowerCase() }))
          }
          placeholder="aircraft"
          disabled={isEditing}
        />
        {errors.name && (
          <p className="mt-1 text-sm text-[var(--error)]">{errors.name}</p>
        )}
        <p className="mt-1 text-xs text-[var(--muted-foreground)]">
          소문자, 숫자, 밑줄(_)만 사용 가능. 예: aircraft, production_line
        </p>
      </div>

      {/* Display Name */}
      <div>
        <label
          htmlFor="display_name"
          className="block text-sm font-medium text-[var(--foreground)] mb-2"
        >
          표시명 <span className="text-[var(--error)]">*</span>
        </label>
        <Input
          id="display_name"
          value={formData.display_name}
          onChange={(e) =>
            setFormData((prev) => ({ ...prev, display_name: e.target.value }))
          }
          placeholder="항공기"
        />
        {errors.display_name && (
          <p className="mt-1 text-sm text-[var(--error)]">{errors.display_name}</p>
        )}
      </div>

      {/* Description */}
      <div>
        <label
          htmlFor="description"
          className="block text-sm font-medium text-[var(--foreground)] mb-2"
        >
          설명
        </label>
        <textarea
          id="description"
          value={formData.description || ""}
          onChange={(e) =>
            setFormData((prev) => ({ ...prev, description: e.target.value }))
          }
          placeholder="이 객체 타입에 대한 설명을 입력하세요"
          rows={3}
          className="w-full px-4 py-2 rounded-lg border border-[var(--border)] bg-[var(--background)] text-[var(--foreground)] focus:outline-none focus:ring-2 focus:ring-[var(--primary)] focus:border-transparent resize-none"
        />
      </div>

      {/* Error Message */}
      {errors.submit && (
        <div className="p-3 rounded-lg bg-red-50 dark:bg-red-900/20 text-[var(--error)] text-sm">
          {errors.submit}
        </div>
      )}

      {/* Actions */}
      <div className="flex justify-end gap-3 pt-4 border-t border-[var(--border)]">
        <Button type="button" variant="secondary" onClick={onCancel}>
          취소
        </Button>
        <Button type="submit" isLoading={isLoading}>
          {isEditing ? "수정" : "생성"}
        </Button>
      </div>
    </form>
  );
}
