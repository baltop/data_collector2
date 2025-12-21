# Go Backend 개발 로그

## 세션 요약 (2025-12-18)

### 완료된 작업

#### 1. Go 백엔드 마이그레이션 완료
Python FastAPI 백엔드를 Go/Gin으로 완전히 마이그레이션함.

**생성된 파일 구조:**
```
backend-go/
├── cmd/server/main.go           # 앱 진입점
├── internal/
│   ├── config/config.go         # 환경 설정
│   ├── database/database.go     # DB 연결 및 마이그레이션
│   ├── models/
│   │   ├── source_connection.go # 소스 연결 모델
│   │   ├── source_table.go      # 테이블 메타데이터
│   │   ├── source_column.go     # 컬럼 메타데이터
│   │   ├── ontology_type.go     # 온톨로지 타입
│   │   ├── ontology_property.go # 온톨로지 속성
│   │   └── mapping_rule.go      # 매핑 규칙
│   ├── handlers/
│   │   ├── source_connection.go # 소스 연결 API
│   │   ├── ontology_type.go     # 온톨로지 타입 API
│   │   ├── ontology_property.go # 온톨로지 속성 API
│   │   ├── mapping_rule.go      # 매핑 규칙 API
│   │   └── schema.go            # 스키마 크롤링 API
│   ├── services/
│   │   ├── encryption.go        # 비밀번호 암호화
│   │   └── crawler.go           # 스키마 크롤러
│   └── testutil/setup.go        # 테스트 유틸리티
├── Makefile                      # 빌드/실행 명령어
├── .air.toml                     # Hot reload 설정
└── go.mod                        # 의존성 관리
```

#### 2. 테스트 코드 작성
- 핸들러 테스트 (67.1% 커버리지)
- 암호화 서비스 테스트 (23.1% 커버리지)
- SQLite in-memory DB를 사용한 통합 테스트

---

## 발생한 문제 및 해결 방법

### 문제 1: GORM 필드명과 메서드명 충돌

**증상:**
```
field and method with the same name TableName
```

**원인:**
`SourceTable` 모델에 `TableName` 필드와 `TableName()` 메서드가 동시에 존재

**해결:**
필드명을 `Name`으로 변경하고 GORM 태그로 컬럼명 지정
```go
// Before
TableName string `gorm:"type:varchar(255);not null" json:"table_name"`

// After
Name string `gorm:"column:table_name;type:varchar(255);not null" json:"table_name"`
```

---

### 문제 2: PostgreSQL 전용 함수가 SQLite에서 동작하지 않음

**증상:**
```
near "(": syntax error
```

**원인:**
모델에 `default:uuid_generate_v4()` PostgreSQL 함수 사용

**해결:**
기본값 제거하고 코드에서 UUID 생성
```go
// Before
ID uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`

// After
ID uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`

// 핸들러에서 직접 생성
connection := models.SourceConnection{
    ID: uuid.New(),  // 코드에서 생성
    ...
}
```

---

### 문제 3: JSONB 타입이 SQLite와 호환되지 않음

**증상:**
```
sql: Scan error on column index 0, name "additional_params": type assertion to []byte failed
```

**원인:**
PostgreSQL은 JSONB를 `[]byte`로 반환하지만, SQLite는 `string`으로 반환

**해결:**
`Scan` 메서드에서 두 타입 모두 처리
```go
func (j *JSONB) Scan(value interface{}) error {
    if value == nil {
        *j = nil
        return nil
    }

    var bytes []byte
    switch v := value.(type) {
    case []byte:
        bytes = v
    case string:
        bytes = []byte(v)
    default:
        return errors.New("type assertion to []byte or string failed")
    }

    return json.Unmarshal(bytes, j)
}
```

---

### 문제 4: GORM 컬럼명 자동 변환 불일치

**증상:**
```
no such column: ordinal_position
```

**원인:**
GORM은 `OrdinalPos`를 `ordinal_pos`로 자동 변환하지만, 쿼리에서는 `ordinal_position` 사용

**해결:**
명시적 컬럼명 태그 추가
```go
// Before
OrdinalPos int `gorm:"default:0" json:"ordinal_position"`

// After
OrdinalPos int `gorm:"column:ordinal_position;default:0" json:"ordinal_position"`
```

---

## 다음 작업 시 주의사항

### 1. 모델 정의 체크리스트

- [ ] 필드명과 메서드명 충돌 확인 (특히 `TableName`)
- [ ] DB 특정 함수 사용 피하기 (uuid_generate_v4, NOW() 등)
- [ ] JSON 필드 타입이 SQLite/PostgreSQL 모두 호환되는지 확인
- [ ] 컬럼명이 필드명과 다를 경우 `gorm:"column:xxx"` 태그 추가

### 2. 테스트 작성 체크리스트

- [ ] `testutil.SetupTestDB()`로 SQLite in-memory DB 사용
- [ ] 테스트 간 격리를 위해 각 테스트에서 새 DB 생성
- [ ] PostgreSQL 전용 기능은 통합 테스트에서만 테스트

### 3. 공통 GORM 태그 패턴

```go
// UUID Primary Key (PostgreSQL/SQLite 호환)
ID uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`

// 명시적 컬럼명
FieldName string `gorm:"column:actual_column_name" json:"json_name"`

// JSON 필드 (커스텀 Scan 필요)
Params JSONB `gorm:"type:jsonb;default:'{}'" json:"params"`

// 외래키
ParentID uuid.UUID `gorm:"type:uuid;not null;index" json:"parent_id"`
```

### 4. 자주 사용하는 명령어

```bash
# 개발
make run-dev          # 서버 실행
make dev              # Hot reload로 실행 (air 필요)

# 테스트
make test             # 모든 테스트
make test-coverage    # 커버리지 리포트
go test -v ./internal/handlers -run TestName  # 특정 테스트

# 빌드
make build            # 바이너리 빌드
make tidy             # 의존성 정리
```

---

## API 엔드포인트 요약

| Method | Endpoint | 설명 |
|--------|----------|------|
| GET/POST | `/api/sources` | 소스 연결 목록/생성 |
| GET/PATCH/DELETE | `/api/sources/:id` | 소스 연결 조회/수정/삭제 |
| POST | `/api/sources/:id/test` | 연결 테스트 |
| POST | `/api/sources/:id/crawl` | 스키마 크롤링 |
| GET | `/api/sources/:id/tables` | 테이블 목록 |
| GET/POST | `/api/ontology/types` | 온톨로지 타입 |
| GET/POST | `/api/ontology/properties` | 온톨로지 속성 |
| GET/POST | `/api/mappings` | 매핑 규칙 |
| POST | `/api/mappings/bulk` | 벌크 매핑 생성 |

---

## 의존성

```
github.com/gin-gonic/gin      - 웹 프레임워크
github.com/gin-contrib/cors   - CORS 미들웨어
gorm.io/gorm                  - ORM
gorm.io/driver/postgres       - PostgreSQL 드라이버
gorm.io/driver/sqlite         - SQLite 드라이버 (테스트용)
github.com/google/uuid        - UUID 생성
github.com/lib/pq             - PostgreSQL 네이티브 드라이버 (크롤러용)
golang.org/x/crypto           - 암호화
github.com/stretchr/testify   - 테스트 어설션
```
