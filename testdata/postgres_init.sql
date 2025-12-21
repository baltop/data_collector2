-- PostgreSQL Test Database: Factory Management System
-- This is sample data for testing the Schema Crawler feature

-- Create schema for factory operations
CREATE SCHEMA IF NOT EXISTS factory;

-- Set search path
SET search_path TO factory, public;

-- Factory table (공장 정보)
CREATE TABLE factory.factories (
    factory_id SERIAL PRIMARY KEY,
    factory_code VARCHAR(20) NOT NULL UNIQUE,
    factory_name VARCHAR(100) NOT NULL,
    location VARCHAR(200),
    country VARCHAR(50),
    established_date DATE,
    total_area_sqm DECIMAL(12, 2),
    employee_count INT DEFAULT 0,
    status VARCHAR(20) DEFAULT 'operational',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON TABLE factory.factories IS '공장 마스터 테이블';
COMMENT ON COLUMN factory.factories.factory_id IS '공장 고유 ID';
COMMENT ON COLUMN factory.factories.factory_code IS '공장 코드';
COMMENT ON COLUMN factory.factories.factory_name IS '공장명';
COMMENT ON COLUMN factory.factories.location IS '위치';
COMMENT ON COLUMN factory.factories.status IS '상태 (operational, maintenance, closed)';

-- Production lines table (생산라인)
CREATE TABLE factory.production_lines (
    line_id SERIAL PRIMARY KEY,
    factory_id INT NOT NULL REFERENCES factory.factories(factory_id),
    line_code VARCHAR(20) NOT NULL,
    line_name VARCHAR(100) NOT NULL,
    product_type VARCHAR(50),
    capacity_per_hour INT,
    status VARCHAR(20) DEFAULT 'active',
    last_maintenance TIMESTAMP,
    UNIQUE(factory_id, line_code)
);

COMMENT ON TABLE factory.production_lines IS '생산라인 테이블';
COMMENT ON COLUMN factory.production_lines.line_id IS '라인 ID';
COMMENT ON COLUMN factory.production_lines.capacity_per_hour IS '시간당 생산량';

-- Equipment table (설비)
CREATE TABLE factory.equipment (
    equipment_id SERIAL PRIMARY KEY,
    line_id INT NOT NULL REFERENCES factory.production_lines(line_id),
    equipment_code VARCHAR(30) NOT NULL UNIQUE,
    equipment_name VARCHAR(100) NOT NULL,
    equipment_type VARCHAR(50),
    manufacturer VARCHAR(100),
    model_no VARCHAR(50),
    installation_date DATE,
    warranty_expiry DATE,
    status VARCHAR(20) DEFAULT 'operational',
    operating_hours DECIMAL(10, 2) DEFAULT 0
);

COMMENT ON TABLE factory.equipment IS '설비 마스터 테이블';
COMMENT ON COLUMN factory.equipment.operating_hours IS '총 가동시간';

-- Production records table (생산실적)
CREATE TABLE factory.production_records (
    record_id SERIAL PRIMARY KEY,
    line_id INT NOT NULL REFERENCES factory.production_lines(line_id),
    production_date DATE NOT NULL,
    shift VARCHAR(10) NOT NULL,
    planned_qty INT NOT NULL,
    actual_qty INT NOT NULL,
    defect_qty INT DEFAULT 0,
    efficiency_rate DECIMAL(5, 2),
    downtime_minutes INT DEFAULT 0,
    operator_id INT,
    remarks TEXT
);

COMMENT ON TABLE factory.production_records IS '생산실적 테이블';
COMMENT ON COLUMN factory.production_records.shift IS '근무조 (day, night)';
COMMENT ON COLUMN factory.production_records.efficiency_rate IS '생산효율(%)';

-- Inventory table (재고)
CREATE TABLE factory.inventory (
    inventory_id SERIAL PRIMARY KEY,
    factory_id INT NOT NULL REFERENCES factory.factories(factory_id),
    material_code VARCHAR(30) NOT NULL,
    material_name VARCHAR(100) NOT NULL,
    category VARCHAR(50),
    unit VARCHAR(20),
    current_qty DECIMAL(12, 2) NOT NULL,
    min_qty DECIMAL(12, 2),
    max_qty DECIMAL(12, 2),
    unit_price DECIMAL(12, 2),
    last_updated TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(factory_id, material_code)
);

COMMENT ON TABLE factory.inventory IS '재고 테이블';
COMMENT ON COLUMN factory.inventory.min_qty IS '안전재고량';

-- Quality inspections table (품질검사)
CREATE TABLE factory.quality_inspections (
    inspection_id SERIAL PRIMARY KEY,
    line_id INT NOT NULL REFERENCES factory.production_lines(line_id),
    inspection_date TIMESTAMP NOT NULL,
    inspector_name VARCHAR(100),
    sample_size INT,
    pass_count INT,
    fail_count INT,
    pass_rate DECIMAL(5, 2),
    inspection_type VARCHAR(50),
    notes TEXT
);

COMMENT ON TABLE factory.quality_inspections IS '품질검사 테이블';

-- Insert sample data
INSERT INTO factory.factories (factory_code, factory_name, location, country, established_date, total_area_sqm, employee_count, status) VALUES
('FAC-001', '서울 제1공장', '서울시 금천구 가산디지털단지', 'Korea', '2010-03-15', 15000.00, 250, 'operational'),
('FAC-002', '부산 공장', '부산시 강서구 녹산산업단지', 'Korea', '2015-08-20', 25000.00, 380, 'operational'),
('FAC-003', '베트남 공장', 'Binh Duong Province', 'Vietnam', '2018-11-01', 35000.00, 520, 'operational'),
('FAC-004', '중국 청도공장', 'Qingdao, Shandong', 'China', '2012-05-10', 20000.00, 0, 'closed');

INSERT INTO factory.production_lines (factory_id, line_code, line_name, product_type, capacity_per_hour, status, last_maintenance) VALUES
(1, 'L1-A', 'A라인', '전자부품', 500, 'active', '2024-11-15 08:00:00'),
(1, 'L1-B', 'B라인', '전자부품', 450, 'active', '2024-11-20 08:00:00'),
(2, 'L2-A', '메인라인', '자동차부품', 200, 'active', '2024-10-01 08:00:00'),
(2, 'L2-B', '서브라인', '자동차부품', 150, 'maintenance', '2024-12-01 08:00:00'),
(3, 'L3-A', 'Assembly Line 1', '조립품', 800, 'active', '2024-11-25 08:00:00');

INSERT INTO factory.equipment (line_id, equipment_code, equipment_name, equipment_type, manufacturer, model_no, installation_date, status, operating_hours) VALUES
(1, 'EQ-001-A', 'SMT 장비 1호기', 'SMT', 'JUKI', 'FX-3RL', '2020-03-15', 'operational', 12500.50),
(1, 'EQ-001-B', 'SMT 장비 2호기', 'SMT', 'JUKI', 'FX-3RL', '2020-03-15', 'operational', 11800.25),
(2, 'EQ-002-A', '프레스 1호기', 'Press', 'AIDA', 'NC1-2000', '2021-06-20', 'operational', 8500.00),
(3, 'EQ-003-A', 'CNC 선반', 'CNC', 'DMG MORI', 'NLX 2500', '2019-09-10', 'operational', 15200.75),
(4, 'EQ-004-A', '용접로봇', 'Robot', 'FANUC', 'R-2000iC', '2022-01-15', 'maintenance', 4500.00);

INSERT INTO factory.production_records (line_id, production_date, shift, planned_qty, actual_qty, defect_qty, efficiency_rate, downtime_minutes, operator_id) VALUES
(1, '2024-12-18', 'day', 4000, 3850, 12, 96.25, 30, 101),
(1, '2024-12-18', 'night', 4000, 3920, 8, 98.00, 15, 102),
(2, '2024-12-18', 'day', 3600, 3500, 15, 97.22, 45, 103),
(3, '2024-12-18', 'day', 1600, 1580, 5, 98.75, 10, 104),
(5, '2024-12-18', 'day', 6400, 6200, 25, 96.88, 60, 105);

INSERT INTO factory.inventory (factory_id, material_code, material_name, category, unit, current_qty, min_qty, max_qty, unit_price) VALUES
(1, 'MAT-001', 'PCB 기판', '원자재', 'EA', 5000, 1000, 10000, 15.50),
(1, 'MAT-002', 'IC 칩셋', '부품', 'EA', 25000, 5000, 50000, 2.30),
(2, 'MAT-003', '철판 (1.2T)', '원자재', 'KG', 8500, 2000, 15000, 1.80),
(2, 'MAT-004', '볼트 M8', '부품', 'EA', 150000, 30000, 200000, 0.15),
(3, 'MAT-005', '플라스틱 케이스', '반제품', 'EA', 12000, 3000, 20000, 5.20);

INSERT INTO factory.quality_inspections (line_id, inspection_date, inspector_name, sample_size, pass_count, fail_count, pass_rate, inspection_type, notes) VALUES
(1, '2024-12-18 10:00:00', '김품질', 100, 98, 2, 98.00, '공정검사', '양호'),
(1, '2024-12-18 16:00:00', '이품질', 100, 99, 1, 99.00, '공정검사', '양호'),
(2, '2024-12-18 11:00:00', '박품질', 50, 48, 2, 96.00, '출하검사', '경미한 외관불량'),
(3, '2024-12-18 14:00:00', '최품질', 80, 79, 1, 98.75, '수입검사', NULL);
