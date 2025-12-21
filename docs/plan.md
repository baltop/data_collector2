# [Project O-OS] Phase 1: 데이터 통합 및 온톨로지 정의 (Data Integration & Ontology Definition)

**문서 유형:** 설계서 통합본 (PRD + TRD)  
**작성자:** 탄서가 & Gemini  
**버전:** v0.1 (Draft)  
**날짜:** 2025-12-18

---

## 1. 설계 개요 (Design Overview)

### 1.1 목표
이종 데이터 소스(RDB, NoSQL, API 등)의 메타데이터를 수집하고, 이를 온톨로지(비즈니스 객체) 모델로 매핑하여 검색 엔진에 적재하는 **'기초 데이터 파이프라인 및 빌더 UI'**를 구축한다.

### 1.2 시스템 범위 (Scope)
* **Input:** Oracle, MySQL, Postgres, REST API, MongoDB(Time-series)
* **Process:** 스키마 크롤링(Crawling) -> 온톨로지 정의(Defining) -> 매핑(Mapping) -> 적재(Ingestion)
* **Output:** Metadata Store (PostgreSQL)

---

## 2. PRD (Product Requirement Document)

### 2.1 사용자 스토리 (User Stories)
1.  **데이터 엔지니어**는 사내 레거시 DB(Oracle, MySQL)의 접속 정보를 입력하여 소스 시스템으로 등록할 수 있다.
2.  **데이터 엔지니어**는 등록된 소스에서 버튼 클릭 한 번으로 테이블 및 컬럼 명세(Schema)를 동기화하여 가져올 수 있다.
3.  **데이터 모델러**는 UI 상에서 새로운 온톨로지 객체(예: 항공기, 공장)를 정의하고 속성을 추가할 수 있다.
4.  **데이터 모델러**는 [좌측:물리 테이블] - [우측:논리 객체]를 드래그 앤 드롭으로 연결하여 매핑 규칙을 생성할 수 있다.
5.  **시스템**은 매핑 규칙에 따라 데이터를 주기적으로 추출/변환하여 검색 엔진에 적재해야 한다.

### 2.2 상세 기능 요구사항 (Functional Specs)

| ID | 구분 | 기능명 | 상세 설명 |
| :--- | :--- | :--- | :--- |
| **DS-01** | **Data Source** | 소스 연결 관리 | - 지원 타입: RDB(Oracle, MySQL, Postgres), REST API, MongoDB<br>- 접속 정보 암호화 저장 |
| **DS-02** | **Crawler** | 메타데이터 수집 | - DB 스키마, 테이블명, 컬럼명, 타입, 코멘트(Comment) 자동 수집 |
| **ONT-01** | **Ontology** | 객체 타입 정의 | - 객체(Object Type) 생성/수정/삭제<br>- 속성(Property) 및 식별자(PK) 정의 |
| **MAP-01** | **Mapper UI** | 매핑 에디터 | - Source(컬럼) -> Target(속성) 드래그 앤 드롭 매핑<br>- SQL Expression 지원 (예: `col_a + col_b`) |
| **JOB-01** | **Ingestion** | 동기화 실행 | - 수동 실행 및 크론(Cron) 스케줄링 지원<br>- 적재 현황 및 에러 로그 모니터링 |

---

## 3. TRD (Technical Requirement Document)

### 3.1 시스템 아키텍처 (Architecture)

```mermaid
graph LR
    subgraph "Legacy Sources"
        Oracle[(Oracle ERP)]
        MySQL[(MySQL Legacy)]
        RestAPI[REST API]
        Mongo[(MongoDB Logs)]
    end

    subgraph "O-OS Builder (Phase 1)"
        Connect[**Connector & Crawler**\nSQLAlchemy / Airbyte]
        MetaDB[(**Metadata Store**\nPostgreSQL)]
        API[**Builder API**\nPython FastAPI]
        UI[**Mapping Dashboard**\nNext.js + React Flow]
        Job[**Sync Engine**\nTask Queue / APScheduler]
    end



    Oracle --> Connect
    MySQL --> Connect
    RestAPI --> Connect
    Mongo --> Connect
    
    Connect --> MetaDB
    Connect --> Job
    
    API <--> MetaDB
    UI <--> API
    



3.2 데이터 모델 (Metadata Store - PostgreSQL)
실제 데이터가 아닌, **데이터의 구조(메타데이터)**를 저장하는 ERD 개요.
source_connection: DB 접속 정보 (host, port, user, encrypted_pw, type)
source_table: 수집된 테이블 정보 (connection_id, schema, table_name)
source_column: 수집된 컬럼 정보 (table_id, col_name, data_type, is_pk)
ontology_type: 정의된 객체 (id, display_name, description)
ontology_property: 객체 속성 (type_id, property_key, data_type)
mapping_rule: 매핑 정보 (source_column_id, ontology_property_id, transform_expression)
3.3 기술 스택 및 구현 전략 (Tech Stack Strategy)
Backend: Python FastAPI
이유: 데이터 엔지니어링 라이브러리(Pandas, SQLAlchemy)와의 호환성 최우수.
Connector: SQLAlchemy의 Inspector를 사용하여 표준화된 DDL 추출.
API: RESTful API로 프론트엔드와 통신.
Frontend: Next.js + React Flow
Next.js: 엔터프라이즈급 대시보드 구축을 위한 SSR/CSR 최적화.
React Flow: 매핑 UI의 핵심. 노드(Node) 기반의 시각적 연결 인터페이스 구현.
State Mgmt: TanStack Query (Server State 관리).
Ingestion Engine: Custom Python Worker -> (추후) Airbyte
초기(MVP): Python APScheduler를 사용하여 백그라운드에서 주기적으로 SQL 실행 -> ES Bulk Insert.
확장: 데이터 소스가 복잡해지면 Airbyte 컨테이너를 연동하여 추출 위임.
3.4 데이터 적재 로직 (Sync Logic)
Fetch: mapping_rule을 참조하여 Source DB에 SELECT 쿼리 실행 (Chunk 단위).
Transform: 메모리 상에서 타입 변환 및 Expression 적용.
Load: Metadata Store에 적재 (Upsert).
NoSQL 전략: 시계열 데이터(MongoDB)는 전체 적재하지 않고, **최신값(Last Value)**과 **통계값(Aggregation)**만 온톨로지 객체 속성으로 적재. 상세 데이터는 필요 시 원본 직접 조회(Virtual Link).
4. 개발 마일스톤 및 체크리스트 (Milestones)
Week 1-2: Backend Foundation
[ ] PostgreSQL 메타데이터 스키마 설계 및 생성
[ ] FastAPI 프로젝트 세팅 및 DB 연결
[ ] SQLAlchemy 기반 스키마 크롤러(Inspector) 구현 (Oracle/MySQL 테스트)

Week 3-4: Frontend & UI
[ ] Next.js 프로젝트 세팅 (Mantine 또는 AntD UI 라이브러리 적용)
[ ] 소스 연결 및 테이블 목록 조회 UI 개발
[ ] React Flow 기반 매핑 에디터(Mapping Editor) 프로토타입 개발
Week 5: Integration & Test
[ ] 매핑 규칙 저장 API 연동
[ ] '동기화' 버튼 클릭 시 실제 데이터가 적재되는지 E2E 테스트
[ ] 대용량 테이블(100만 건 이상) 적재 성능 테스트
