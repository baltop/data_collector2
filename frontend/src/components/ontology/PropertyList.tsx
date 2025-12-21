"use client";

import { useState } from "react";
import { motion, AnimatePresence } from "framer-motion";
import {
  Plus,
  Key,
  Hash,
  Trash2,
  Edit,
  GripVertical,
  AlertCircle,
} from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Badge } from "@/components/ui/Badge";
import { Modal } from "@/components/ui/Modal";
import { PropertyForm } from "./PropertyForm";
import { useDeleteOntologyProperty } from "@/hooks/useOntology";
import { PROPERTY_DATA_TYPES } from "@/types/ontology";
import type { OntologyProperty, OntologyType } from "@/types/ontology";

interface PropertyListProps {
  type: OntologyType;
  onUpdate: () => void;
}

export function PropertyList({ type, onUpdate }: PropertyListProps) {
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [editingProperty, setEditingProperty] = useState<OntologyProperty | null>(
    null
  );
  const deleteMutation = useDeleteOntologyProperty();

  const properties = type.properties || [];

  const handleDelete = async (property: OntologyProperty) => {
    if (confirm(`"${property.display_name}" 속성을 삭제하시겠습니까?`)) {
      await deleteMutation.mutateAsync(property.id);
      onUpdate();
    }
  };

  const handleEdit = (property: OntologyProperty) => {
    setEditingProperty(property);
    setIsModalOpen(true);
  };

  const handleAddNew = () => {
    setEditingProperty(null);
    setIsModalOpen(true);
  };

  const handleFormSuccess = () => {
    setIsModalOpen(false);
    setEditingProperty(null);
    onUpdate();
  };

  const getDataTypeLabel = (dataType: string) => {
    return (
      PROPERTY_DATA_TYPES.find((t) => t.value === dataType)?.label || dataType
    );
  };

  return (
    <div>
      {/* Header */}
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-lg font-semibold text-[var(--foreground)]">
          속성 정의
        </h3>
        <Button size="sm" onClick={handleAddNew}>
          <Plus className="w-4 h-4 mr-1" />
          속성 추가
        </Button>
      </div>

      {/* Empty State */}
      {properties.length === 0 && (
        <div className="flex flex-col items-center justify-center py-12 bg-[var(--accent)] rounded-lg border border-dashed border-[var(--border)]">
          <AlertCircle className="w-8 h-8 text-[var(--muted-foreground)] mb-2" />
          <p className="text-[var(--muted-foreground)] mb-4">
            정의된 속성이 없습니다
          </p>
          <Button size="sm" onClick={handleAddNew}>
            <Plus className="w-4 h-4 mr-1" />
            첫 번째 속성 추가
          </Button>
        </div>
      )}

      {/* Property List */}
      <AnimatePresence mode="popLayout">
        {properties.length > 0 && (
          <motion.div layout className="space-y-2">
            {properties
              .sort((a, b) => a.ordinal_position - b.ordinal_position)
              .map((property) => (
                <motion.div
                  key={property.id}
                  layout
                  initial={{ opacity: 0, y: 10 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={{ opacity: 0, y: -10 }}
                  className="flex items-center gap-3 p-4 bg-[var(--card)] rounded-lg border border-[var(--border)] hover:border-[var(--primary)] transition-colors group"
                >
                  {/* Drag Handle */}
                  <div className="text-[var(--muted-foreground)] cursor-grab opacity-0 group-hover:opacity-100 transition-opacity">
                    <GripVertical className="w-4 h-4" />
                  </div>

                  {/* Icon */}
                  {property.is_primary_key ? (
                    <Key className="w-5 h-5 text-yellow-500 flex-shrink-0" />
                  ) : (
                    <Hash className="w-5 h-5 text-[var(--muted-foreground)] flex-shrink-0" />
                  )}

                  {/* Property Info */}
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center gap-2">
                      <span className="font-medium text-[var(--foreground)]">
                        {property.display_name}
                      </span>
                      <span className="text-sm font-mono text-[var(--muted-foreground)]">
                        {property.property_key}
                      </span>
                    </div>
                    {property.description && (
                      <p className="text-sm text-[var(--muted-foreground)] truncate">
                        {property.description}
                      </p>
                    )}
                  </div>

                  {/* Badges */}
                  <div className="flex items-center gap-2 flex-shrink-0">
                    <Badge variant="outline" className="font-mono text-xs">
                      {getDataTypeLabel(property.data_type)}
                    </Badge>
                    {property.is_primary_key && (
                      <Badge variant="warning" className="text-xs">
                        PK
                      </Badge>
                    )}
                    {property.is_required && (
                      <Badge variant="destructive" className="text-xs">
                        필수
                      </Badge>
                    )}
                  </div>

                  {/* Actions */}
                  <div className="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                    <button
                      onClick={() => handleEdit(property)}
                      className="p-1.5 rounded-lg text-[var(--muted-foreground)] hover:text-[var(--foreground)] hover:bg-[var(--accent)] transition-colors"
                    >
                      <Edit className="w-4 h-4" />
                    </button>
                    <button
                      onClick={() => handleDelete(property)}
                      disabled={deleteMutation.isPending}
                      className="p-1.5 rounded-lg text-[var(--muted-foreground)] hover:text-[var(--error)] hover:bg-red-50 dark:hover:bg-red-900/20 transition-colors"
                    >
                      <Trash2 className="w-4 h-4" />
                    </button>
                  </div>
                </motion.div>
              ))}
          </motion.div>
        )}
      </AnimatePresence>

      {/* Add/Edit Modal */}
      <Modal
        isOpen={isModalOpen}
        onClose={() => {
          setIsModalOpen(false);
          setEditingProperty(null);
        }}
        title={editingProperty ? "속성 수정" : "새 속성 추가"}
      >
        <PropertyForm
          typeId={type.id}
          initialData={editingProperty || undefined}
          onSuccess={handleFormSuccess}
          onCancel={() => {
            setIsModalOpen(false);
            setEditingProperty(null);
          }}
        />
      </Modal>
    </div>
  );
}
