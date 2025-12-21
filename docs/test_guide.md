# Test Environment Guide

이 문서는 O-OS 개발 및 테스트를 위한 환경 설정 방법을 설명합니다.

---

## Quick Start

```bash
# 1. Docker 컨테이너 시작
docker compose up -d

# 2. 백엔드 시작 (새 터미널)
cd backend-go && make run-dev

# 3. 프론트엔드 시작 (새 터미널)
cd frontend && npm run dev

# 4. 테스트 데이터 생성
./scripts/setup_test_env.sh --data
```

---

## Docker Containers

### 컨테이너 구성

| 컨테이너 | 용도 | 포트 | 데이터베이스 |
|----------|------|------|--------------|
| `oos_postgres` | 메타데이터 저장소 | 5433 | oos_metadata |
| `oos_mysql_test` | 테스트 소스 (MySQL) | 3307 | aircraft_db |
| `oos_postgres_test` | 테스트 소스 (PostgreSQL) | 5434 | factory_db |

### 컨테이너 관리

```bash
# 모든 컨테이너 시작
docker compose up -d

# 컨테이너 상태 확인
docker compose ps

# 특정 컨테이너 로그 확인
docker compose logs -f postgres
docker compose logs -f mysql_test

# 모든 컨테이너 중지
docker compose stop

# 컨테이너 및 볼륨 완전 삭제 (데이터 초기화)
docker compose down -v
```

### 데이터베이스 직접 접속

```bash
# 메타데이터 PostgreSQL 접속
docker exec -it oos_postgres psql -U oos_admin -d oos_metadata

# 테스트 MySQL 접속
docker exec -it oos_mysql_test mysql -u root -pmysql_root_2024 aircraft_db

# 테스트 PostgreSQL 접속
docker exec -it oos_postgres_test psql -U test_user -d factory_db
```

---

## Test Data Setup Script

### 자동 설정 스크립트

`scripts/setup_test_env.sh` 스크립트를 사용하여 테스트 환경을 자동으로 설정할 수 있습니다.

### 사용법

```bash
# 전체 설정 (Docker 시작 + 데이터 생성)
./scripts/setup_test_env.sh

# 데이터만 생성 (Docker 이미 실행 중일 때)
./scripts/setup_test_env.sh --data

# 기존 데이터 삭제
./scripts/setup_test_env.sh --clean

# 초기화 후 다시 생성
./scripts/setup_test_env.sh --reset
```

### 스크립트가 수행하는 작업

1. **Docker 컨테이너 시작** (--data 옵션 제외)
   - 모든 DB 컨테이너 시작
   - 각 DB 준비 상태 대기

2. **소스 연결 등록**
   - MySQL 항공기 관리 시스템
   - PostgreSQL 공장 관리 시스템

3. **스키마 크롤링**
   - 각 소스에서 테이블/컬럼 메타데이터 수집

4. **온톨로지 타입 생성**
   - Aircraft (항공기) - 5개 속성
   - Factory (공장) - 6개 속성
   - Pilot (조종사) - 4개 속성

---

## Test Databases

### MySQL - Aircraft DB (항공기 관리)

**연결 정보:**
- Host: `localhost`
- Port: `3307`
- Database: `aircraft_db`
- Username: `root`
- Password: `mysql_root_2024`

**테이블 구조:**

| 테이블 | 설명 | 주요 컬럼 |
|--------|------|-----------|
| `aircraft` | 항공기 마스터 | registration_no, model, manufacturer, status |
| `pilots` | 조종사 정보 | employee_no, name, license_type |
| `flight_records` | 비행 기록 | flight_no, departure_airport, arrival_airport |
| `maintenance_logs` | 정비 이력 | maintenance_type, start_date, end_date |

**샘플 데이터:**
- 항공기 5대
- 조종사 4명
- 비행 기록 5건
- 정비 이력 4건

### PostgreSQL - Factory DB (공장 관리)

**연결 정보:**
- Host: `localhost`
- Port: `5434`
- Database: `factory_db`
- Username: `test_user`
- Password: `test_pass_2024`

**테이블 구조:**

| 테이블 | 설명 | 주요 컬럼 |
|--------|------|-----------|
| `factory.factories` | 공장 마스터 | factory_code, factory_name, location |
| `factory.production_lines` | 생산라인 | line_code, line_name, capacity_per_hour |
| `factory.equipment` | 설비 | equipment_code, equipment_name, status |
| `factory.production_records` | 생산실적 | production_date, planned_qty, actual_qty |
| `factory.inventory` | 재고 | material_code, material_name, current_qty |
| `factory.quality_inspections` | 품질검사 | inspection_date, pass_rate |

**샘플 데이터:**
- 공장 4개 (한국 2, 베트남 1, 중국 1)
- 생산라인 5개
- 설비 5개
- 생산실적 5건
- 재고 5건
- 품질검사 4건

---

## Manual Testing Workflow

### 1. 소스 연결 테스트

```bash
# 소스 목록 조회
curl http://localhost:8000/api/sources | jq

# 연결 테스트 (저장 전)
curl -X POST http://localhost:8000/api/sources/check \
  -H "Content-Type: application/json" \
  -d '{
    "db_type": "mysql",
    "host": "localhost",
    "port": 3307,
    "database": "aircraft_db",
    "username": "root",
    "password": "mysql_root_2024"
  }'
```

### 2. 스키마 크롤링 테스트

```bash
# 특정 소스의 스키마 크롤링
curl -X POST http://localhost:8000/api/sources/{source_id}/crawl

# 크롤링된 테이블 조회
curl http://localhost:8000/api/sources/{source_id}/tables | jq
```

### 3. 온톨로지 테스트

```bash
# 타입 목록 조회
curl http://localhost:8000/api/ontology/types | jq

# 타입 생성
curl -X POST http://localhost:8000/api/ontology/types \
  -H "Content-Type: application/json" \
  -d '{"name": "test", "display_name": "테스트", "color": "#FF0000"}'
```

### 4. 매핑 테스트

```bash
# 매핑 목록 조회
curl http://localhost:8000/api/mappings | jq

# 매핑 생성
curl -X POST http://localhost:8000/api/mappings \
  -H "Content-Type: application/json" \
  -d '{
    "source_column_id": "{column_uuid}",
    "ontology_property_id": "{property_uuid}"
  }'
```

---

## Troubleshooting

### Docker 컨테이너가 시작되지 않음

```bash
# 상세 로그 확인
docker compose logs

# 포트 충돌 확인
sudo lsof -i :3307
sudo lsof -i :5433
sudo lsof -i :5434

# 볼륨 삭제 후 재시작
docker compose down -v
docker compose up -d
```

### 데이터베이스 연결 실패

```bash
# 컨테이너 실행 확인
docker ps | grep oos

# 헬스체크 상태 확인
docker inspect oos_mysql_test | grep -A 10 "Health"

# 직접 연결 테스트
docker exec -it oos_mysql_test mysql -u root -pmysql_root_2024 -e "SELECT 1"
```

### 백엔드 API 오류

```bash
# 백엔드 로그 확인
cd backend-go && make run-dev 2>&1 | tee backend.log

# 환경변수 확인
cat backend-go/.env
```

### 테스트 데이터 초기화

```bash
# 모든 테스트 데이터 삭제
./scripts/setup_test_env.sh --clean

# Docker 볼륨까지 완전 초기화
docker compose down -v
docker compose up -d
# init.sql이 자동으로 다시 실행됨
```

---

## Environment Variables

### Backend (.env)

```env
# backend-go/.env
DB_HOST=localhost
DB_PORT=5433
DB_USER=oos_admin
DB_PASSWORD=oos_secret_2024
DB_NAME=oos_metadata
ENCRYPTION_KEY=your-32-byte-encryption-key-here
```

### Test Database Credentials

| Database | Host | Port | User | Password |
|----------|------|------|------|----------|
| Metadata PostgreSQL | localhost | 5433 | oos_admin | oos_secret_2024 |
| Test MySQL | localhost | 3307 | root | mysql_root_2024 |
| Test PostgreSQL | localhost | 5434 | test_user | test_pass_2024 |

---

## File Locations

```
data_collector/
├── docker-compose.yml           # Docker 서비스 정의
├── scripts/
│   └── setup_test_env.sh       # 테스트 환경 설정 스크립트
├── testdata/
│   ├── mysql_init.sql          # MySQL 초기화 SQL (항공기 DB)
│   └── postgres_init.sql       # PostgreSQL 초기화 SQL (공장 DB)
├── backend/
│   └── init_db.sql             # 메타데이터 DB 초기화 SQL
└── backend-go/
    └── .env                    # 백엔드 환경 변수
```

---

*Last Updated: 2025-12-19*
