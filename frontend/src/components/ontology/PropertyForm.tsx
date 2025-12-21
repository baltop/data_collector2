"use client";

import { useState } from "react";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/Input";
import {
  useCreateOntologyProperty,
  useUpdateOntologyProperty,
} from "@/hooks/useOntology";
import { PROPERTY_DATA_TYPES } from "@/types/ontology";
import type {
  OntologyProperty,
  CreateOntologyPropertyRequest,
  PropertyDataType,
} from "@/types/ontology";

interface PropertyFormProps {
  typeId: string;
  initialData?: OntologyProperty;
  onSuccess: () => void;
  onCancel: () => void;
}

export function PropertyForm({
  typeId,
  initialData,
  onSuccess,
  onCancel,
}: PropertyFormProps) {
  const isEditing = !!initialData;

  const [formData, setFormData] = useState<CreateOntologyPropertyRequest>({
    type_id: typeId,
    property_key: initialData?.property_key || "",
    display_name: initialData?.display_name || "",
    data_type: initialData?.data_type || "string",
    is_primary_key: initialData?.is_primary_key || false,
    is_required: initialData?.is_required || false,
    is_searchable: initialData?.is_searchable ?? true,
    description: initialData?.description || "",
    default_value: initialData?.default_value || "",
    ordinal_position: initialData?.ordinal_position || 0,
  });

  const [errors, setErrors] = useState<Record<string, string>>({});

  const createMutation = useCreateOntologyProperty();
  const updateMutation = useUpdateOntologyProperty();

  const validateForm = (): boolean => {
    const newErrors: Record<string, string> = {};

    if (!formData.property_key.trim()) {
      newErrors.property_key = "속성 키는 필수입니다";
    } else if (!/^[a-z][a-z0-9_]*$/.test(formData.property_key)) {
      newErrors.property_key = "소문자, 숫자, 밑줄만 사용 가능 (소문자로 시작)";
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
      if (isEditing && initialData) {
        await updateMutation.mutateAsync({
          id: initialData.id,
          data: {
            property_key: formData.property_key,
            display_name: formData.display_name,
            data_type: formData.data_type,
            is_primary_key: formData.is_primary_key,
            is_required: formData.is_required,
            is_searchable: formData.is_searchable,
            description: formData.description,
            default_value: formData.default_value,
            ordinal_position: formData.ordinal_position,
          },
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
    <form onSubmit={handleSubmit} className="space-y-5">
      {/* Property Key */}
      <div>
        <label
          htmlFor="property_key"
          className="block text-sm font-medium text-[var(--foreground)] mb-2"
        >
          속성 키 (영문) <span className="text-[var(--error)]">*</span>
        </label>
        <Input
          id="property_key"
          value={formData.property_key}
          onChange={(e) =>
            setFormData((prev) => ({
              ...prev,
              property_key: e.target.value.toLowerCase(),
            }))
          }
          placeholder="registration_no"
        />
        {errors.property_key && (
          <p className="mt-1 text-sm text-[var(--error)]">{errors.property_key}</p>
        )}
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
          placeholder="등록번호"
        />
        {errors.display_name && (
          <p className="mt-1 text-sm text-[var(--error)]">{errors.display_name}</p>
        )}
      </div>

      {/* Data Type */}
      <div>
        <label
          htmlFor="data_type"
          className="block text-sm font-medium text-[var(--foreground)] mb-2"
        >
          데이터 타입 <span className="text-[var(--error)]">*</span>
        </label>
        <select
          id="data_type"
          value={formData.data_type}
          onChange={(e) =>
            setFormData((prev) => ({
              ...prev,
              data_type: e.target.value as PropertyDataType,
            }))
          }
          className="w-full px-4 py-2 rounded-lg border border-[var(--border)] bg-[var(--background)] text-[var(--foreground)] focus:outline-none focus:ring-2 focus:ring-[var(--primary)] focus:border-transparent"
        >
          {PROPERTY_DATA_TYPES.map((type) => (
            <option key={type.value} value={type.value}>
              {type.label}
            </option>
          ))}
        </select>
      </div>

      {/* Checkboxes */}
      <div className="grid grid-cols-3 gap-4">
        <label className="flex items-center gap-2 cursor-pointer">
          <input
            type="checkbox"
            checked={formData.is_primary_key}
            onChange={(e) =>
              setFormData((prev) => ({
                ...prev,
                is_primary_key: e.target.checked,
              }))
            }
            className="w-4 h-4 rounded border-[var(--border)] text-[var(--primary)] focus:ring-[var(--primary)]"
          />
          <span className="text-sm text-[var(--foreground)]">기본 키 (PK)</span>
        </label>

        <label className="flex items-center gap-2 cursor-pointer">
          <input
            type="checkbox"
            checked={formData.is_required}
            onChange={(e) =>
              setFormData((prev) => ({
                ...prev,
                is_required: e.target.checked,
              }))
            }
            className="w-4 h-4 rounded border-[var(--border)] text-[var(--primary)] focus:ring-[var(--primary)]"
          />
          <span className="text-sm text-[var(--foreground)]">필수</span>
        </label>

        <label className="flex items-center gap-2 cursor-pointer">
          <input
            type="checkbox"
            checked={formData.is_searchable}
            onChange={(e) =>
              setFormData((prev) => ({
                ...prev,
                is_searchable: e.target.checked,
              }))
            }
            className="w-4 h-4 rounded border-[var(--border)] text-[var(--primary)] focus:ring-[var(--primary)]"
          />
          <span className="text-sm text-[var(--foreground)]">검색 가능</span>
        </label>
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
          placeholder="이 속성에 대한 설명"
          rows={2}
          className="w-full px-4 py-2 rounded-lg border border-[var(--border)] bg-[var(--background)] text-[var(--foreground)] focus:outline-none focus:ring-2 focus:ring-[var(--primary)] focus:border-transparent resize-none"
        />
      </div>

      {/* Default Value */}
      <div>
        <label
          htmlFor="default_value"
          className="block text-sm font-medium text-[var(--foreground)] mb-2"
        >
          기본값
        </label>
        <Input
          id="default_value"
          value={formData.default_value || ""}
          onChange={(e) =>
            setFormData((prev) => ({ ...prev, default_value: e.target.value }))
          }
          placeholder="기본값 (선택사항)"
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
          {isEditing ? "수정" : "추가"}
        </Button>
      </div>
    </form>
  );
}
