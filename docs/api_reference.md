# API Reference

O-OS 백엔드 API 엔드포인트 레퍼런스입니다.

## Base URL

- Development: `http://localhost:8000/api`
- Frontend Proxy: `/api` (Next.js rewrite로 백엔드로 프록시)

## Authentication

현재 인증 없음 (P2 예정)

---

## Source Connections

데이터 소스 연결 관리 API

### List Sources

```http
GET /api/sources
```

**Response:**
```json
{
  "items": [
    {
      "id": "uuid",
      "name": "항공기 관리 시스템",
      "db_type": "mysql",
      "host": "localhost",
      "port": 3307,
      "database": "aircraft_db",
      "username": "root",
      "status": "active",
      "last_crawled_at": "2025-12-19T10:30:00Z",
      "created_at": "2025-12-19T09:00:00Z",
      "updated_at": "2025-12-19T10:30:00Z"
    }
  ],
  "total": 1
}
```

### Create Source

```http
POST /api/sources
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "항공기 관리 시스템",
  "db_type": "mysql",
  "host": "localhost",
  "port": 3307,
  "database": "aircraft_db",
  "username": "root",
  "password": "password123"
}
```

**Response:** Created source object

### Get Source

```http
GET /api/sources/:id
```

### Update Source

```http
PUT /api/sources/:id
Content-Type: application/json
```

### Delete Source

```http
DELETE /api/sources/:id
```

### Test Connection (Pre-save)

저장 전 연결 테스트

```http
POST /api/sources/check
Content-Type: application/json
```

**Request Body:**
```json
{
  "db_type": "mysql",
  "host": "localhost",
  "port": 3307,
  "database": "aircraft_db",
  "username": "root",
  "password": "password123"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Connection successful"
}
```

### Crawl Schema

스키마 메타데이터 수집

```http
POST /api/sources/:id/crawl
```

**Response:**
```json
{
  "success": true,
  "tables_count": 4,
  "columns_count": 38
}
```

### List Tables

소스의 크롤링된 테이블 목록

```http
GET /api/sources/:id/tables
```

**Response:**
```json
{
  "items": [
    {
      "id": "uuid",
      "source_connection_id": "source-uuid",
      "schema_name": "aircraft_db",
      "table_name": "aircraft",
      "table_type": "BASE TABLE",
      "row_count": 100,
      "columns": [
        {
          "id": "col-uuid",
          "source_table_id": "table-uuid",
          "column_name": "id",
          "data_type": "int",
          "is_nullable": false,
          "is_primary_key": true,
          "ordinal_position": 1,
          "comment": "Aircraft ID"
        }
      ]
    }
  ],
  "total": 4
}
```

---

## Ontology Types

온톨로지 타입 정의 API

### List Types

```http
GET /api/ontology/types
```

**Response:**
```json
{
  "items": [
    {
      "id": "uuid",
      "name": "aircraft",
      "display_name": "항공기",
      "description": "항공기 정보를 나타내는 온톨로지 타입",
      "color": "#3B82F6",
      "properties": [
        {
          "id": "prop-uuid",
          "ontology_type_id": "uuid",
          "property_key": "registration_no",
          "display_name": "등록번호",
          "data_type": "string",
          "is_primary_key": true,
          "is_required": true,
          "is_searchable": true
        }
      ],
      "created_at": "2025-12-19T09:00:00Z",
      "updated_at": "2025-12-19T09:00:00Z"
    }
  ],
  "total": 1
}
```

### Create Type

```http
POST /api/ontology/types
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "aircraft",
  "display_name": "항공기",
  "description": "항공기 정보를 나타내는 온톨로지 타입",
  "color": "#3B82F6"
}
```

### Get Type

```http
GET /api/ontology/types/:id
```

### Update Type

```http
PUT /api/ontology/types/:id
Content-Type: application/json
```

### Delete Type

```http
DELETE /api/ontology/types/:id
```

---

## Ontology Properties

온톨로지 속성 정의 API

### List Properties

```http
GET /api/ontology/properties
GET /api/ontology/properties?type_id=:typeId
```

### Create Property

```http
POST /api/ontology/properties
Content-Type: application/json
```

**Request Body:**
```json
{
  "ontology_type_id": "type-uuid",
  "property_key": "registration_no",
  "display_name": "등록번호",
  "data_type": "string",
  "is_primary_key": true,
  "is_required": true,
  "is_searchable": true
}
```

**Data Types:**
- `string` - 문자열
- `integer` - 정수
- `float` - 실수
- `boolean` - 불리언
- `date` - 날짜 (YYYY-MM-DD)
- `datetime` - 날짜시간 (ISO 8601)
- `json` - JSON 객체

### Get Property

```http
GET /api/ontology/properties/:id
```

### Update Property

```http
PUT /api/ontology/properties/:id
Content-Type: application/json
```

### Delete Property

```http
DELETE /api/ontology/properties/:id
```

---

## Mapping Rules

소스 컬럼과 온톨로지 속성 간 매핑 규칙 API

### List Mappings

```http
GET /api/mappings
GET /api/mappings?property_id=:propertyId
GET /api/mappings?column_id=:columnId
```

**Response:**
```json
{
  "items": [
    {
      "id": "uuid",
      "source_column_id": "col-uuid",
      "ontology_property_id": "prop-uuid",
      "transform_expression": null,
      "is_active": true,
      "source_column": {
        "id": "col-uuid",
        "column_name": "registration_no",
        "data_type": "varchar(50)",
        "table": {
          "table_name": "aircraft",
          "schema_name": "aircraft_db"
        }
      },
      "ontology_property": {
        "id": "prop-uuid",
        "property_key": "registration_no",
        "display_name": "등록번호",
        "data_type": "string"
      },
      "created_at": "2025-12-19T10:00:00Z"
    }
  ],
  "total": 1
}
```

### Create Mapping

```http
POST /api/mappings
Content-Type: application/json
```

**Request Body:**
```json
{
  "source_column_id": "col-uuid",
  "ontology_property_id": "prop-uuid",
  "transform_expression": null
}
```

### Create Bulk Mappings

여러 매핑을 한 번에 생성

```http
POST /api/mappings/bulk
Content-Type: application/json
```

**Request Body:**
```json
{
  "mappings": [
    {
      "source_column_id": "col-uuid-1",
      "ontology_property_id": "prop-uuid-1"
    },
    {
      "source_column_id": "col-uuid-2",
      "ontology_property_id": "prop-uuid-2"
    }
  ]
}
```

### Get Mapping

```http
GET /api/mappings/:id
```

### Update Mapping

```http
PUT /api/mappings/:id
Content-Type: application/json
```

### Delete Mapping

```http
DELETE /api/mappings/:id
```

---

## Error Responses

### Standard Error Format

```json
{
  "error": "Error message description",
  "code": "ERROR_CODE",
  "details": {}
}
```

### HTTP Status Codes

| Code | Description |
|------|-------------|
| 200 | Success |
| 201 | Created |
| 400 | Bad Request - Invalid parameters |
| 404 | Not Found - Resource doesn't exist |
| 409 | Conflict - Duplicate entry |
| 500 | Internal Server Error |

### Common Errors

**Connection Test Failed:**
```json
{
  "success": false,
  "error": "dial tcp: connection refused"
}
```

**Duplicate Entry:**
```json
{
  "error": "Ontology type with name 'aircraft' already exists"
}
```

**Invalid Foreign Key:**
```json
{
  "error": "Source column not found"
}
```

---

## Usage Examples

### cURL Examples

**연결 테스트:**
```bash
curl -X POST http://localhost:8000/api/sources/check \
  -H "Content-Type: application/json" \
  -d '{
    "db_type": "mysql",
    "host": "localhost",
    "port": 3307,
    "database": "aircraft_db",
    "username": "root",
    "password": "testpass"
  }'
```

**스키마 크롤링:**
```bash
curl -X POST http://localhost:8000/api/sources/{source_id}/crawl
```

**매핑 생성:**
```bash
curl -X POST http://localhost:8000/api/mappings \
  -H "Content-Type: application/json" \
  -d '{
    "source_column_id": "col-uuid",
    "ontology_property_id": "prop-uuid"
  }'
```

### TypeScript/Fetch Examples

```typescript
// 소스 목록 조회
const response = await fetch('/api/sources');
const { items, total } = await response.json();

// 온톨로지 타입 생성
const response = await fetch('/api/ontology/types', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    name: 'aircraft',
    display_name: '항공기',
    color: '#3B82F6'
  })
});
```

---

## Future Endpoints (P2)

다음 버전에서 추가 예정:

- `POST /api/jobs/:mappingId/sync` - 수동 동기화 실행
- `GET /api/jobs` - 작업 목록/상태
- `GET /api/stats/dashboard` - 대시보드 통계
- `POST /api/auth/login` - 인증

---

*Last Updated: 2025-12-19*
