# Development Tips & Common Issues

이 문서는 개발 중 겪은 이슈와 해결 방법을 정리합니다. 같은 실수를 반복하지 않기 위해 참고하세요.

---

## Frontend Issues

### 1. Form에서 숫자 필드가 문자열로 전송되는 문제

**증상:**
```
POST /api/sources
{ "port": "5432" }  // 문자열로 전송됨
```
백엔드에서 타입 오류 또는 예상치 못한 동작 발생

**원인:**
HTML `<input type="number">` 또는 `<select>`의 값은 항상 **문자열**로 반환됨

**해결:**
```tsx
// ❌ 잘못된 방법
const handleSubmit = (e) => {
  const data = {
    port: formData.port,  // "5432" (string)
  };
};

// ✅ 올바른 방법
const handleSubmit = (e) => {
  const data = {
    port: parseInt(formData.port, 10),  // 5432 (number)
  };
};
```

**적용 위치:** `frontend/src/components/sources/SourceForm.tsx`

---

### 2. React Query 캐시 무효화 누락

**증상:**
- 데이터 생성/수정 후 목록에 반영되지 않음
- 페이지 새로고침해야 변경사항 표시

**원인:**
`useMutation`의 `onSuccess`에서 관련 쿼리 무효화 누락

**해결:**
```tsx
// ✅ 올바른 방법
export function useCreateOntologyType() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data) => { ... },
    onSuccess: () => {
      // 관련된 모든 쿼리 무효화
      queryClient.invalidateQueries({ queryKey: ['ontology-types'] });
    },
  });
}
```

---

### 3. React Flow 노드 ID 규칙

**증상:**
- 매핑 생성/삭제 시 잘못된 ID 참조
- Edge 연결이 제대로 동작하지 않음

**원인:**
노드 ID와 실제 데이터 ID 혼동

**해결:**
노드 ID에 prefix를 붙여 명확히 구분:
```tsx
// 노드 생성 시
const sourceNodes = columns.map(col => ({
  id: `col-${col.id}`,  // prefix: col-
  ...
}));

const propertyNodes = properties.map(prop => ({
  id: `prop-${prop.id}`,  // prefix: prop-
  ...
}));

// 연결 처리 시 prefix 제거
const onConnect = (connection) => {
  const columnId = connection.source.replace('col-', '');
  const propertyId = connection.target.replace('prop-', '');
  // API 호출...
};
```

---

## Backend Issues

### 4. Docker init.sql 파일 위치 문제

**증상:**
```
Error: /docker-entrypoint-initdb.d/init.sql: Is a directory
```

**원인:**
Docker volume mount 시 파일이 디렉토리로 마운트됨

**해결:**
`docker-compose.yml`에서 정확한 파일 경로 지정:
```yaml
# ❌ 잘못된 방법
volumes:
  - ./backend/init.sql:/docker-entrypoint-initdb.d/

# ✅ 올바른 방법
volumes:
  - ./backend/init.sql:/docker-entrypoint-initdb.d/init.sql
```

---

### 5. GORM 필드명과 메서드명 충돌

**증상:**
```
cannot use TableName (variable of type string) as type func() string
```

**원인:**
모델에 `TableName`이라는 필드를 정의하면 GORM의 `TableName()` 메서드와 충돌

**해결:**
```go
// ❌ 잘못된 방법
type SourceTable struct {
    TableName string `json:"table_name"`  // GORM 메서드와 충돌!
}

// ✅ 올바른 방법
type SourceTable struct {
    TblName string `json:"table_name" gorm:"column:table_name"`
}
```

---

## API/curl Issues

### 6. curl로 한글 데이터 전송 시 인코딩 문제

**증상:**
- 한글이 깨져서 저장됨
- `%ED%95%AD%EA%B3%B5%EA%B8%B0` 같은 URL 인코딩된 문자열로 표시

**해결:**
1. JSON 파일로 데이터 저장 후 전송:
```bash
# data.json 파일 생성
cat > /tmp/data.json << 'EOF'
{
  "name": "aircraft",
  "display_name": "항공기"
}
EOF

# 파일로 전송
curl -X POST http://localhost:8000/api/ontology/types \
  -H "Content-Type: application/json; charset=utf-8" \
  -d @/tmp/data.json
```

2. 또는 `--data-binary` 사용:
```bash
curl -X POST http://localhost:8000/api/ontology/types \
  -H "Content-Type: application/json; charset=utf-8" \
  --data-binary '{"name":"aircraft","display_name":"항공기"}'
```

---

### 7. curl "(23) Failed writing body" 에러

**증상:**
```
curl: (23) Failed writing body
```
하지만 데이터는 정상적으로 생성됨

**원인:**
curl 출력을 pipe로 전달할 때 버퍼 문제 (특히 `head`, `grep` 등과 함께 사용 시)

**해결:**
```bash
# ❌ 문제 발생 가능
curl ... | head -1

# ✅ 안전한 방법
curl ... > /tmp/response.json && head -1 /tmp/response.json

# 또는 -s (silent) 옵션 사용
curl -s ... | jq .
```

---

## Database Issues

### 8. 테스트 DB 연결 포트 혼동

**주의:** 개발/테스트 환경의 포트 번호를 정확히 확인하세요.

| 용도 | DB | 컨테이너 | 포트 |
|------|-----|---------|------|
| 메타데이터 저장소 | PostgreSQL | oos_metadata_db | 5433 |
| 테스트 소스 (MySQL) | MySQL | oos_mysql_test | 3307 |
| 테스트 소스 (PostgreSQL) | PostgreSQL | oos_postgres_test | 5434 |

```bash
# 연결 확인
docker ps | grep oos
```

---

## General Tips

### 9. 컴포넌트 배럴 익스포트 누락

새 컴포넌트 폴더 생성 시 `index.ts` 파일을 만들어 배럴 익스포트하세요:

```tsx
// components/mapping/index.ts
export { MappingEditor } from './MappingEditor';
export { SourceColumnNode } from './SourceColumnNode';
export { PropertyNode } from './PropertyNode';
```

import 시 깔끔하게 사용 가능:
```tsx
import { MappingEditor, SourceColumnNode } from '@/components/mapping';
```

---

### 10. Sidebar 메뉴 활성화 조건

새 페이지 추가 시 Sidebar에서 하위 경로도 활성화되도록 설정:

```tsx
// ❌ 정확한 경로만 매칭
const isActive = pathname === item.href;

// ✅ 하위 경로도 매칭
const isActive = pathname === item.href || pathname.startsWith(item.href + '/');
```

예: `/ontology/123` 접근 시에도 `/ontology` 메뉴가 활성화됨

---

*Last Updated: 2025-12-19*
