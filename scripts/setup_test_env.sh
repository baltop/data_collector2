#!/bin/bash
#
# O-OS Test Environment Setup Script
# 테스트 환경 설정 및 샘플 데이터 생성 스크립트
#
# Usage:
#   ./scripts/setup_test_env.sh          # 전체 설정
#   ./scripts/setup_test_env.sh --data   # 데이터만 생성 (DB 이미 실행 중일 때)
#

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
API_BASE="http://localhost:8000/api"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

# Print functions
print_header() {
    echo -e "\n${BLUE}===================================================${NC}"
    echo -e "${BLUE}  $1${NC}"
    echo -e "${BLUE}===================================================${NC}\n"
}

print_step() {
    echo -e "${YELLOW}>>> $1${NC}"
}

print_success() {
    echo -e "${GREEN}✓ $1${NC}"
}

print_error() {
    echo -e "${RED}✗ $1${NC}"
}

# Check if a service is ready
wait_for_service() {
    local name=$1
    local check_cmd=$2
    local max_attempts=${3:-30}
    local attempt=0

    print_step "Waiting for $name..."

    while [ $attempt -lt $max_attempts ]; do
        if eval "$check_cmd" > /dev/null 2>&1; then
            print_success "$name is ready"
            return 0
        fi
        attempt=$((attempt + 1))
        echo -n "."
        sleep 2
    done

    print_error "$name failed to start"
    return 1
}

# Start Docker containers
start_docker() {
    print_header "Starting Docker Containers"

    cd "$PROJECT_DIR"

    # Start all services
    print_step "Starting docker-compose services..."
    docker-compose up -d

    # Wait for PostgreSQL (metadata store)
    wait_for_service "PostgreSQL (metadata)" \
        "docker exec oos_postgres pg_isready -U oos_admin -d oos_metadata"

    # Wait for MySQL test database
    wait_for_service "MySQL (test)" \
        "docker exec oos_mysql_test mysqladmin ping -h localhost -u root -pmysql_root_2024"

    # Wait for PostgreSQL test database
    wait_for_service "PostgreSQL (test)" \
        "docker exec oos_postgres_test pg_isready -U test_user -d factory_db"

    print_success "All Docker containers are running"
}

# Check if backend is running
check_backend() {
    print_step "Checking backend API..."

    if curl -s "$API_BASE/sources" > /dev/null 2>&1; then
        print_success "Backend API is running"
        return 0
    else
        print_error "Backend API is not running"
        echo -e "${YELLOW}Please start the backend:${NC}"
        echo "  cd backend-go && make run-dev"
        return 1
    fi
}

# Register source connections
register_sources() {
    print_header "Registering Data Source Connections"

    # MySQL source (Aircraft DB)
    print_step "Registering MySQL source (Aircraft DB)..."

    MYSQL_RESPONSE=$(curl -s -X POST "$API_BASE/sources" \
        -H "Content-Type: application/json; charset=utf-8" \
        --data-binary @- << 'EOF'
{
    "name": "항공기 관리 시스템",
    "db_type": "mysql",
    "host": "localhost",
    "port": 3307,
    "database_name": "aircraft_db",
    "username": "root",
    "password": "mysql_root_2024",
    "description": "테스트용 MySQL 항공기 데이터베이스"
}
EOF
    )

    MYSQL_SOURCE_ID=$(echo "$MYSQL_RESPONSE" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

    if [ -n "$MYSQL_SOURCE_ID" ]; then
        print_success "MySQL source registered: $MYSQL_SOURCE_ID"
    else
        print_error "Failed to register MySQL source"
        echo "$MYSQL_RESPONSE"
    fi

    # PostgreSQL source (Factory DB)
    print_step "Registering PostgreSQL source (Factory DB)..."

    POSTGRES_RESPONSE=$(curl -s -X POST "$API_BASE/sources" \
        -H "Content-Type: application/json; charset=utf-8" \
        --data-binary @- << 'EOF'
{
    "name": "공장 관리 시스템",
    "db_type": "postgres",
    "host": "localhost",
    "port": 5434,
    "database_name": "factory_db",
    "username": "test_user",
    "password": "test_pass_2024",
    "description": "테스트용 PostgreSQL 공장 데이터베이스"
}
EOF
    )

    POSTGRES_SOURCE_ID=$(echo "$POSTGRES_RESPONSE" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

    if [ -n "$POSTGRES_SOURCE_ID" ]; then
        print_success "PostgreSQL source registered: $POSTGRES_SOURCE_ID"
    else
        print_error "Failed to register PostgreSQL source"
        echo "$POSTGRES_RESPONSE"
    fi

    # Export IDs for later use
    export MYSQL_SOURCE_ID
    export POSTGRES_SOURCE_ID
}

# Crawl schemas
crawl_schemas() {
    print_header "Crawling Database Schemas"

    # Get source IDs if not already set
    if [ -z "$MYSQL_SOURCE_ID" ] || [ -z "$POSTGRES_SOURCE_ID" ]; then
        SOURCES_RESPONSE=$(curl -s "$API_BASE/sources")
        MYSQL_SOURCE_ID=$(echo "$SOURCES_RESPONSE" | grep -o '"id":"[^"]*","name":"항공기[^}]*' | head -1 | grep -o '"id":"[^"]*"' | cut -d'"' -f4)
        POSTGRES_SOURCE_ID=$(echo "$SOURCES_RESPONSE" | grep -o '"id":"[^"]*","name":"공장[^}]*' | head -1 | grep -o '"id":"[^"]*"' | cut -d'"' -f4)
    fi

    # Crawl MySQL
    if [ -n "$MYSQL_SOURCE_ID" ]; then
        print_step "Crawling MySQL schema..."
        CRAWL_RESULT=$(curl -s -X POST "$API_BASE/sources/$MYSQL_SOURCE_ID/crawl")
        print_success "MySQL schema crawled"
        echo "$CRAWL_RESULT" | grep -o '"tables_count":[0-9]*,"columns_count":[0-9]*' || true
    fi

    # Crawl PostgreSQL
    if [ -n "$POSTGRES_SOURCE_ID" ]; then
        print_step "Crawling PostgreSQL schema..."
        CRAWL_RESULT=$(curl -s -X POST "$API_BASE/sources/$POSTGRES_SOURCE_ID/crawl")
        print_success "PostgreSQL schema crawled"
        echo "$CRAWL_RESULT" | grep -o '"tables_count":[0-9]*,"columns_count":[0-9]*' || true
    fi
}

# Create ontology types and properties
create_ontology() {
    print_header "Creating Ontology Types and Properties"

    # Aircraft ontology type
    print_step "Creating Aircraft ontology type..."

    AIRCRAFT_TYPE_RESPONSE=$(curl -s -X POST "$API_BASE/ontology/types" \
        -H "Content-Type: application/json; charset=utf-8" \
        --data-binary @- << 'EOF'
{
    "name": "aircraft",
    "display_name": "항공기",
    "description": "항공기 정보를 나타내는 온톨로지 타입",
    "color": "#3B82F6"
}
EOF
    )

    AIRCRAFT_TYPE_ID=$(echo "$AIRCRAFT_TYPE_RESPONSE" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

    if [ -n "$AIRCRAFT_TYPE_ID" ]; then
        print_success "Aircraft type created: $AIRCRAFT_TYPE_ID"

        # Create properties for Aircraft
        print_step "Creating Aircraft properties..."

        for prop_data in \
            '{"property_key":"registration_no","display_name":"등록번호","data_type":"string","is_primary_key":true,"is_required":true,"is_searchable":true}' \
            '{"property_key":"model","display_name":"기종","data_type":"string","is_required":true,"is_searchable":true}' \
            '{"property_key":"manufacturer","display_name":"제조사","data_type":"string","is_searchable":true}' \
            '{"property_key":"status","display_name":"상태","data_type":"string","is_searchable":true}' \
            '{"property_key":"total_flight_hours","display_name":"총 비행시간","data_type":"float"}'
        do
            # Add ontology_type_id to the property data
            prop_with_type=$(echo "$prop_data" | sed "s/^{/{\"ontology_type_id\":\"$AIRCRAFT_TYPE_ID\",/")
            curl -s -X POST "$API_BASE/ontology/properties" \
                -H "Content-Type: application/json; charset=utf-8" \
                -d "$prop_with_type" > /dev/null
        done

        print_success "Aircraft properties created"
    fi

    # Factory ontology type
    print_step "Creating Factory ontology type..."

    FACTORY_TYPE_RESPONSE=$(curl -s -X POST "$API_BASE/ontology/types" \
        -H "Content-Type: application/json; charset=utf-8" \
        --data-binary @- << 'EOF'
{
    "name": "factory",
    "display_name": "공장",
    "description": "공장 정보를 나타내는 온톨로지 타입",
    "color": "#10B981"
}
EOF
    )

    FACTORY_TYPE_ID=$(echo "$FACTORY_TYPE_RESPONSE" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

    if [ -n "$FACTORY_TYPE_ID" ]; then
        print_success "Factory type created: $FACTORY_TYPE_ID"

        # Create properties for Factory
        print_step "Creating Factory properties..."

        for prop_data in \
            '{"property_key":"factory_code","display_name":"공장코드","data_type":"string","is_primary_key":true,"is_required":true,"is_searchable":true}' \
            '{"property_key":"factory_name","display_name":"공장명","data_type":"string","is_required":true,"is_searchable":true}' \
            '{"property_key":"location","display_name":"위치","data_type":"string","is_searchable":true}' \
            '{"property_key":"country","display_name":"국가","data_type":"string","is_searchable":true}' \
            '{"property_key":"employee_count","display_name":"직원수","data_type":"integer"}' \
            '{"property_key":"status","display_name":"상태","data_type":"string","is_searchable":true}'
        do
            prop_with_type=$(echo "$prop_data" | sed "s/^{/{\"ontology_type_id\":\"$FACTORY_TYPE_ID\",/")
            curl -s -X POST "$API_BASE/ontology/properties" \
                -H "Content-Type: application/json; charset=utf-8" \
                -d "$prop_with_type" > /dev/null
        done

        print_success "Factory properties created"
    fi

    # Pilot ontology type
    print_step "Creating Pilot ontology type..."

    PILOT_TYPE_RESPONSE=$(curl -s -X POST "$API_BASE/ontology/types" \
        -H "Content-Type: application/json; charset=utf-8" \
        --data-binary @- << 'EOF'
{
    "name": "pilot",
    "display_name": "조종사",
    "description": "조종사 정보를 나타내는 온톨로지 타입",
    "color": "#F59E0B"
}
EOF
    )

    PILOT_TYPE_ID=$(echo "$PILOT_TYPE_RESPONSE" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

    if [ -n "$PILOT_TYPE_ID" ]; then
        print_success "Pilot type created: $PILOT_TYPE_ID"

        print_step "Creating Pilot properties..."

        for prop_data in \
            '{"property_key":"employee_no","display_name":"사번","data_type":"string","is_primary_key":true,"is_required":true,"is_searchable":true}' \
            '{"property_key":"name","display_name":"이름","data_type":"string","is_required":true,"is_searchable":true}' \
            '{"property_key":"license_type","display_name":"자격증종류","data_type":"string","is_searchable":true}' \
            '{"property_key":"total_flight_hours","display_name":"총 비행시간","data_type":"float"}'
        do
            prop_with_type=$(echo "$prop_data" | sed "s/^{/{\"ontology_type_id\":\"$PILOT_TYPE_ID\",/")
            curl -s -X POST "$API_BASE/ontology/properties" \
                -H "Content-Type: application/json; charset=utf-8" \
                -d "$prop_with_type" > /dev/null
        done

        print_success "Pilot properties created"
    fi

    # Export IDs
    export AIRCRAFT_TYPE_ID FACTORY_TYPE_ID PILOT_TYPE_ID
}

# Print summary
print_summary() {
    print_header "Setup Complete!"

    echo -e "${GREEN}Test environment is ready.${NC}\n"

    echo "Docker Containers:"
    docker ps --format "  {{.Names}}: {{.Status}}" | grep oos

    echo ""
    echo "Data Sources:"
    echo "  - MySQL (Aircraft DB): localhost:3307"
    echo "  - PostgreSQL (Factory DB): localhost:5434"

    echo ""
    echo "Access URLs:"
    echo "  - Frontend: http://localhost:3000"
    echo "  - Backend API: http://localhost:8000/api"

    echo ""
    echo "Next Steps:"
    echo "  1. Start frontend: cd frontend && npm run dev"
    echo "  2. Start backend: cd backend-go && make run-dev"
    echo "  3. Open http://localhost:3000/sources to see registered sources"
    echo "  4. Open http://localhost:3000/ontology to see ontology types"
    echo "  5. Open http://localhost:3000/mapping to create mappings"
}

# Clean up existing data (optional)
cleanup_data() {
    print_header "Cleaning Up Existing Data"

    print_step "Removing all mappings..."
    curl -s "$API_BASE/mappings" | grep -o '"id":"[^"]*"' | cut -d'"' -f4 | while read id; do
        curl -s -X DELETE "$API_BASE/mappings/$id" > /dev/null
    done

    print_step "Removing all ontology properties..."
    curl -s "$API_BASE/ontology/properties" | grep -o '"id":"[^"]*"' | cut -d'"' -f4 | while read id; do
        curl -s -X DELETE "$API_BASE/ontology/properties/$id" > /dev/null
    done

    print_step "Removing all ontology types..."
    curl -s "$API_BASE/ontology/types" | grep -o '"id":"[^"]*"' | cut -d'"' -f4 | while read id; do
        curl -s -X DELETE "$API_BASE/ontology/types/$id" > /dev/null
    done

    print_step "Removing all sources..."
    curl -s "$API_BASE/sources" | grep -o '"id":"[^"]*"' | cut -d'"' -f4 | while read id; do
        curl -s -X DELETE "$API_BASE/sources/$id" > /dev/null
    done

    print_success "Cleanup complete"
}

# Main function
main() {
    print_header "O-OS Test Environment Setup"

    case "${1:-}" in
        --data)
            # Data only mode
            check_backend || exit 1
            register_sources
            crawl_schemas
            create_ontology
            ;;
        --clean)
            # Cleanup mode
            check_backend || exit 1
            cleanup_data
            ;;
        --reset)
            # Reset and recreate
            check_backend || exit 1
            cleanup_data
            register_sources
            crawl_schemas
            create_ontology
            ;;
        *)
            # Full setup
            start_docker
            echo ""
            echo -e "${YELLOW}Please ensure backend is running before continuing.${NC}"
            echo -e "${YELLOW}Run: cd backend-go && make run-dev${NC}"
            echo ""
            read -p "Press Enter when backend is ready..."
            check_backend || exit 1
            register_sources
            crawl_schemas
            create_ontology
            ;;
    esac

    print_summary
}

# Run main
main "$@"
