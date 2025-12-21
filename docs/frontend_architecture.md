# Frontend Architecture Guide

이 문서는 O-OS 프론트엔드의 아키텍처와 개발 패턴을 설명합니다.

## Tech Stack

| 기술 | 버전 | 용도 |
|------|------|------|
| Next.js | 15.x | React 프레임워크 (App Router) |
| React | 19.x | UI 라이브러리 |
| TypeScript | 5.x | 타입 안전성 |
| TanStack Query | 5.x | 서버 상태 관리 |
| Tailwind CSS | 4.x | 스타일링 |
| Framer Motion | - | 애니메이션 |
| @xyflow/react | 12.x | 매핑 에디터 (React Flow) |
| Lucide React | - | 아이콘 |

## Directory Structure

```
frontend/src/
├── app/                          # Next.js App Router 페이지
│   ├── layout.tsx               # 루트 레이아웃 (Header, Sidebar)
│   ├── page.tsx                 # 대시보드 (준비중)
│   ├── sources/
│   │   ├── page.tsx             # 소스 연결 목록
│   │   └── [id]/page.tsx        # 소스 상세 + 스키마 브라우저
│   ├── ontology/
│   │   ├── page.tsx             # 온톨로지 타입 목록
│   │   └── [id]/page.tsx        # 타입 상세 + 속성 관리
│   └── mapping/
│       └── page.tsx             # 매핑 에디터 (React Flow)
│
├── components/
│   ├── ui/                      # 재사용 UI 컴포넌트
│   │   ├── Button.tsx
│   │   ├── Input.tsx
│   │   ├── Modal.tsx
│   │   └── ...
│   ├── layout/                  # 레이아웃 컴포넌트
│   │   ├── Header.tsx
│   │   └── Sidebar.tsx
│   ├── sources/                 # 소스 관련 컴포넌트
│   │   ├── SourceList.tsx
│   │   ├── SourceCard.tsx
│   │   └── SourceForm.tsx
│   ├── schema/                  # 스키마 브라우저
│   │   └── SchemaBrowser.tsx
│   ├── ontology/                # 온톨로지 컴포넌트
│   │   ├── index.ts
│   │   ├── OntologyList.tsx
│   │   ├── OntologyCard.tsx
│   │   ├── OntologyTypeForm.tsx
│   │   ├── PropertyList.tsx
│   │   └── PropertyForm.tsx
│   └── mapping/                 # 매핑 에디터 컴포넌트
│       ├── index.ts
│       ├── MappingEditor.tsx
│       ├── SourceColumnNode.tsx
│       └── PropertyNode.tsx
│
├── hooks/                       # React Query 훅
│   ├── useSourceConnections.ts  # 소스 연결 CRUD
│   ├── useSourceTables.ts       # 스키마 테이블/컬럼
│   ├── useOntology.ts           # 온톨로지 CRUD
│   └── useMapping.ts            # 매핑 규칙 CRUD
│
├── types/                       # TypeScript 타입 정의
│   ├── source.ts
│   ├── ontology.ts
│   └── mapping.ts
│
└── lib/
    └── utils.ts                 # 유틸리티 함수 (cn 등)
```

## Component Patterns

### 1. List/Card 패턴

목록 페이지는 `*List` + `*Card` 조합으로 구성됩니다:

```tsx
// 목록 컴포넌트 예시
export function OntologyList() {
  const { data, isLoading } = useOntologyTypes();

  if (isLoading) return <LoadingState />;
  if (!data?.items?.length) return <EmptyState />;

  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      {data.items.map(item => (
        <OntologyCard key={item.id} item={item} />
      ))}
    </div>
  );
}
```

### 2. Form Modal 패턴

생성/수정은 모달 폼으로 처리합니다:

```tsx
export function OntologyTypeForm({ isOpen, onClose, editData }) {
  const createMutation = useCreateOntologyType();
  const updateMutation = useUpdateOntologyType();

  const handleSubmit = async (data) => {
    if (editData) {
      await updateMutation.mutateAsync({ id: editData.id, ...data });
    } else {
      await createMutation.mutateAsync(data);
    }
    onClose();
  };

  return <Modal isOpen={isOpen} onClose={onClose}>...</Modal>;
}
```

### 3. React Query Hook 패턴

모든 API 호출은 React Query 훅으로 래핑합니다:

```tsx
// hooks/useOntology.ts
export function useOntologyTypes() {
  return useQuery({
    queryKey: ['ontology-types'],
    queryFn: async () => {
      const res = await fetch('/api/ontology/types');
      return res.json();
    },
  });
}

export function useCreateOntologyType() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateOntologyTypeRequest) => {
      const res = await fetch('/api/ontology/types', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data),
      });
      return res.json();
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ontology-types'] });
    },
  });
}
```

## Type Definitions

### Source Types (`types/source.ts`)

```typescript
interface SourceConnection {
  id: string;
  name: string;
  db_type: 'postgresql' | 'mysql' | 'oracle' | 'mongodb';
  host: string;
  port: number;
  database: string;
  username: string;
  status: 'active' | 'inactive' | 'error';
  last_crawled_at?: string;
}

interface SourceTable {
  id: string;
  source_connection_id: string;
  schema_name: string;
  table_name: string;
  table_type: string;
  columns?: SourceColumn[];
}

interface SourceColumn {
  id: string;
  column_name: string;
  data_type: string;
  is_nullable: boolean;
  is_primary_key: boolean;
  comment?: string;
}
```

### Ontology Types (`types/ontology.ts`)

```typescript
interface OntologyType {
  id: string;
  name: string;           // 영문 식별자 (예: aircraft)
  display_name: string;   // 표시명 (예: 항공기)
  description?: string;
  color?: string;         // HEX 색상 코드
  properties?: OntologyProperty[];
}

interface OntologyProperty {
  id: string;
  ontology_type_id: string;
  property_key: string;
  display_name: string;
  data_type: PropertyDataType;
  is_primary_key: boolean;
  is_required: boolean;
  is_searchable: boolean;
}

type PropertyDataType =
  | 'string' | 'integer' | 'float'
  | 'boolean' | 'date' | 'datetime' | 'json';
```

### Mapping Types (`types/mapping.ts`)

```typescript
interface MappingRule {
  id: string;
  source_column_id: string;
  ontology_property_id: string;
  transform_expression?: string;  // 변환 표현식 (P2)
  is_active: boolean;
}
```

## Mapping Editor (React Flow)

매핑 에디터는 `@xyflow/react`를 사용하여 시각적 매핑을 제공합니다.

### 구조

```
MappingEditor
├── Table Selector (드롭다운)
├── ReactFlow Canvas
│   ├── SourceColumnNode[] (좌측)
│   ├── PropertyNode[] (우측)
│   └── Edges (매핑 연결선)
└── Instructions (사용법 안내)
```

### Custom Node 구현

```tsx
// SourceColumnNode.tsx
function SourceColumnNodeComponent({ data, selected }) {
  return (
    <div className={`mapping-node ${selected ? 'selected' : ''}`}>
      <Handle type="source" position={Position.Right} />
      <div className="node-content">
        <span className="column-name">{data.columnName}</span>
        <span className="data-type">{data.dataType}</span>
      </div>
    </div>
  );
}

export const SourceColumnNode = memo(SourceColumnNodeComponent);
```

### Edge Creation Flow

1. 사용자가 소스 노드의 핸들을 드래그
2. 대상 속성 노드에 드롭
3. `onConnect` 콜백 실행
4. API 호출 (`POST /api/mappings`)
5. 성공 시 Edge 추가 및 피드백 표시

```tsx
const onConnect = useCallback(async (connection) => {
  const sourceColumnId = connection.source.replace('col-', '');
  const propertyId = connection.target.replace('prop-', '');

  const result = await createMutation.mutateAsync({
    source_column_id: sourceColumnId,
    ontology_property_id: propertyId,
  });

  setEdges(eds => addEdge({
    ...connection,
    id: `edge-${result.id}`,
    data: { mappingId: result.id },
    style: { stroke: '#10B981', strokeWidth: 2 },
    animated: true,
  }, eds));
}, [createMutation, setEdges]);
```

## Styling Guidelines

### CSS Variables

Tailwind CSS v4와 CSS 변수를 함께 사용합니다:

```css
/* 주요 색상 변수 */
--foreground: 텍스트 색상
--background: 배경 색상
--card: 카드 배경
--border: 테두리 색상
--primary: 주요 액션 색상
--muted-foreground: 보조 텍스트
--error: 에러 색상
```

### 컴포넌트 스타일 패턴

```tsx
// 조건부 클래스 적용 (cn 유틸리티 사용)
import { cn } from '@/lib/utils';

<div className={cn(
  "base-classes",
  isActive && "active-classes",
  variant === "primary" && "primary-classes"
)} />
```

## API Integration

### Base URL Configuration

개발 환경에서는 Next.js rewrites를 통해 백엔드로 프록시됩니다:

```js
// next.config.ts
async rewrites() {
  return [
    {
      source: '/api/:path*',
      destination: 'http://localhost:8000/api/:path*',
    },
  ];
}
```

### Error Handling

```tsx
const mutation = useMutation({
  mutationFn: async (data) => {
    const res = await fetch('/api/endpoint', { ... });
    if (!res.ok) {
      const error = await res.json();
      throw new Error(error.error || 'Request failed');
    }
    return res.json();
  },
  onError: (error) => {
    // 에러 토스트 또는 메시지 표시
    setMessage({ type: 'error', text: error.message });
  },
});
```

## Adding New Features

### 1. 새 도메인 추가 체크리스트

1. `types/` - TypeScript 인터페이스 정의
2. `hooks/` - React Query 훅 작성
3. `components/` - UI 컴포넌트 작성
4. `app/` - 페이지 작성
5. `Sidebar.tsx` - 네비게이션 추가

### 2. 새 컴포넌트 파일 구조

```
components/new-feature/
├── index.ts              # 배럴 익스포트
├── NewFeatureList.tsx    # 목록 컴포넌트
├── NewFeatureCard.tsx    # 카드 컴포넌트
└── NewFeatureForm.tsx    # 폼 컴포넌트
```

### 3. index.ts 배럴 익스포트

```tsx
// components/new-feature/index.ts
export { NewFeatureList } from './NewFeatureList';
export { NewFeatureCard } from './NewFeatureCard';
export { NewFeatureForm } from './NewFeatureForm';
```

---

*Last Updated: 2025-12-19*
