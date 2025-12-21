# O-OS Data Collector - AWS 배포 가이드

이 문서는 O-OS Data Collector 애플리케이션을 AWS(Amazon Web Services)에 배포하는 단계별 가이드를 제공합니다.
권장 아키텍처는 **AWS App Runner** (컨테이너 실행)와 **Amazon RDS** (PostgreSQL 데이터베이스)를 사용하는 방식입니다.

## 아키텍처 개요

- **Frontend**: Next.js (Docker 컨테이너) -> AWS App Runner
- **Backend**: Go Server (Docker 컨테이너) -> AWS App Runner
- **Database**: PostgreSQL 15 -> Amazon RDS
- **Container Registry**: Amazon ECR (Elastic Container Registry)

---

## 1. 사전 준비 사항 (Prerequisites)

1.  **AWS 계정**: AWS 콘솔 접근 권한이 있어야 합니다.
2.  **AWS CLI 설치**: 로컬 터미널에서 AWS 리소스를 제어하기 위해 필요합니다.
    - [설치 가이드](https://docs.aws.amazon.com/ko_kr/cli/latest/userguide/getting-started-install.html)
3.  **Docker 설치**: 컨테이너 이미지를 빌드하기 위해 필요합니다.
4.  **권한 설정**: IAM 사용자에게 ECR, App Runner, RDS 관련 권한이 있어야 합니다.

```bash
# AWS CLI 로그인 설정
aws configure
# AWS Access Key ID, Secret Access Key, Region (예: ap-northeast-2) 입력
```

---

## 2. 데이터베이스 설정 (Amazon RDS)

1.  AWS 콘솔에서 **RDS** 서비스로 이동합니다.
2.  **데이터베이스 생성 (Create database)** 클릭.
3.  **엔진 옵션**: `PostgreSQL` 선택 (버전 15.x 권장).
4.  **템플릿**: `프리 티어 (Free tier)` 또는 `개발/테스트`.
5.  **설정 (Settings)**:
    - **DB 인스턴스 식별자**: `oos-metadata-db`
    - **마스터 사용자 이름**: `oos_admin`
    - **마스터 암호**: (강력한 암호 설정, 예: `oos_secret_2024_secure`)
6.  **연결 (Connectivity)**:
    - **퍼블릭 액세스**: `아니요` (보안상 권장) 또는 App Runner가 VPC 내에 있지 않다면 `예` (테스트용).
    - **VPC 보안 그룹**: App Runner에서의 접근(포트 5432)을 허용하는 인바운드 규칙 추가 필요.
    - **초기 데이터베이스 이름**: `oos_metadata` (매우 중요, 추가 구성 탭에 있음)
7.  생성 완료 후 **엔드포인트(Endpoint)** 주소를 복사해둡니다.

> **Tip**: RDS 연결 문제 해결을 위해 초기에는 '퍼블릭 액세스 허용'으로 설정하고, 로컬에서 DBeaver 등으로 접속되는지 확인하는 것이 좋습니다.

---

## 3. 컨테이너 레지스트리 설정 (Amazon ECR)

Docker 이미지를 저장할 저장소를 생성합니다.

```bash
# 1. Backend 저장소 생성
aws ecr create-repository --repository-name oos-backend --region ap-northeast-2

# 2. Frontend 저장소 생성
aws ecr create-repository --repository-name oos-frontend --region ap-northeast-2
```

---

## 4. 백엔드 배포 (Go)

### 4.1 이미지 빌드 및 푸시

터미널에서 `oos-project` 루트 디렉토리인지 확인하세요.

```bash
# ECR 로그인
aws ecr get-login-password --region ap-northeast-2 | docker login --username AWS --password-stdin <AWS_ACCOUNT_ID>.dkr.ecr.ap-northeast-2.amazonaws.com

# Backend 빌드 (플랫폼 linux/amd64 지정 중요)
cd backend-go
docker build --platform linux/amd64 -t oos-backend:latest .

# 태그 생성
docker tag oos-backend:latest <AWS_ACCOUNT_ID>.dkr.ecr.ap-northeast-2.amazonaws.com/oos-backend:latest

# ECR로 푸시
docker push 247670987584.dkr.ecr.ap-northeast-2.amazonaws.com/oos-backend:latest
```

### 4.2 App Runner 서비스 생성

1.  AWS 콘솔에서 **App Runner** 이동 -> **서비스 생성**.
2.  **소스**: `컨테이너 이미지` -> `Amazon ECR`.
3.  **이미지 URI**: 방금 푸시한 `oos-backend:latest` 선택.
4.  **배포 설정**: `수동` (또는 필요시 자동).
5.  **구성**:
    - **서비스 이름**: `oos-backend-service`
    - **포트**: `8080`
    - **환경 변수**:
        - `DATABASE_URL`: `postgres://oos_admin:<PASSWORD>@<RDS_ENDPOINT>:5432/oos_metadata`
        - `SECRET_KEY`: `(임의의 보안 키)`
        - `PORT`: `8080`
6.  **생성 및 배포**.
7.  배포 완료 후 **기본 도메인 URL** (예: `https://abcde.ap-northeast-2.awsapprunner.com`) 복사.

---

## 5. 프론트엔드 배포 (Next.js)

### 5.1 이미지 빌드 및 푸시

Next.js는 빌드 시점에 백엔드 API URL이 필요할 수 있습니다 (`NEXT_PUBLIC_` 변수).

```bash
cd frontend

# Frontend 빌드 (백엔드 URL 주입)
docker build --platform linux/amd64 \
  --build-arg NEXT_PUBLIC_API_URL=https://9kpcwu7k6h.ap-northeast-1.awsapprunner.com \
  -t oos-frontend:latest .

# 태그 및 푸시
docker tag oos-frontend:latest 247670987584.dkr.ecr.ap-northeast-1.amazonaws.com/oos-frontend:latest
docker push 247670987584.dkr.ecr.ap-northeast-1.amazonaws.com/oos-frontend:latest
```

> **주의**: Dockerfile에 `ARG NEXT_PUBLIC_API_URL` 및 `ENV NEXT_PUBLIC_API_URL=$NEXT_PUBLIC_API_URL` 선언이 없다면, `next.config.js`의 `env` 설정 또는 런타임 환경 변수, 혹은 클라이언트 사이드 호출 시 상대 경로 프록시 설정이 필요합니다. 
> 현재 설정에서는 **빌드 시점**에 URL을 굽지 않고, 런타임에 주입받거나 클라이언트에서 호출할 때 CORS 설정을 믿고 진행합니다.
> 가장 확실한 방법은, `frontend/Dockerfile` 빌드 시점에 환경변수를 주입하지 않고, App Runner 환경변수에 `NEXT_PUBLIC_API_URL`을 설정하는 것입니다 (Next.js 13+ 일부 버전은 런타임 변수 지원이 제한적이므로 주의).

### 5.2 App Runner 서비스 생성

1.  **소스**: ECR의 `oos-frontend:latest`.
2.  **구성**:
    - **서비스 이름**: `oos-frontend-service`
    - **포트**: `3000`
    - **환경 변수**:
        - `NEXT_PUBLIC_API_URL`: `<BACKEND_URL>` (https:// 포함)
3.  **생성 및 배포**.

---

## 6. 최종 확인

1.  Frontend App Runner URL로 접속합니다.
2.  브라우저 개발자 도구(Network 탭)를 열고 API 요청이 Backend App Runner URL로 정상적으로 전송되는지 확인합니다.
3.  CORS 오류가 발생한다면 Backend 환경 변수 설정이나 코드의 CORS 설정을 다시 확인합니다.

## 문제 해결 (Troubleshooting)

-   **DB 연결 실패**:
    -   RDS 보안 그룹에서 App Runner의 트래픽을 허용했는지 확인하세요. (가장 쉬운 방법은 '모든 트래픽 0.0.0.0/0'을 잠시 허용하여 테스트)
    -   DATABASE_URL 형식이 올바른지 확인하세요.
-   **502 Bad Gateway**:
    -   컨테이너가 올바른 포트(Backend: 8080, Frontend: 3000)로 리슨하고 있는지 확인하세요. App Runner 설정의 포트와 일치해야 합니다.
-   **Health Check 실패**:
    -   `/health` 엔드포인트(Backend)가 200 OK를 반환하는지 로컬에서 `docker run`으로 먼저 테스트하세요.
