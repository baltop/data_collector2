-- MySQL Test Database: Aircraft Management System
-- This is sample data for testing the Schema Crawler feature

-- Create schema for aircraft operations
CREATE DATABASE IF NOT EXISTS aircraft_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE aircraft_db;

-- Aircraft table (항공기 정보)
CREATE TABLE aircraft (
    aircraft_id INT PRIMARY KEY AUTO_INCREMENT COMMENT '항공기 고유 ID',
    registration_no VARCHAR(20) NOT NULL UNIQUE COMMENT '등록번호',
    model VARCHAR(50) NOT NULL COMMENT '기종',
    manufacturer VARCHAR(50) NOT NULL COMMENT '제조사',
    manufacture_date DATE COMMENT '제조일자',
    status ENUM('active', 'maintenance', 'retired') DEFAULT 'active' COMMENT '상태',
    total_flight_hours DECIMAL(10, 2) DEFAULT 0 COMMENT '총 비행시간',
    last_maintenance_date DATE COMMENT '마지막 정비일',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) COMMENT='항공기 마스터 테이블' CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Flight records table (비행 기록)
CREATE TABLE flight_records (
    record_id INT PRIMARY KEY AUTO_INCREMENT COMMENT '기록 ID',
    aircraft_id INT NOT NULL COMMENT '항공기 ID',
    flight_no VARCHAR(20) NOT NULL COMMENT '편명',
    departure_airport VARCHAR(10) NOT NULL COMMENT '출발 공항 코드',
    arrival_airport VARCHAR(10) NOT NULL COMMENT '도착 공항 코드',
    departure_time DATETIME NOT NULL COMMENT '출발 시간',
    arrival_time DATETIME COMMENT '도착 시간',
    flight_duration_min INT COMMENT '비행 시간(분)',
    pilot_id INT COMMENT '기장 ID',
    status ENUM('scheduled', 'departed', 'arrived', 'cancelled') DEFAULT 'scheduled' COMMENT '상태',
    FOREIGN KEY (aircraft_id) REFERENCES aircraft(aircraft_id)
) COMMENT='비행 기록 테이블' CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Maintenance logs table (정비 이력)
CREATE TABLE maintenance_logs (
    log_id INT PRIMARY KEY AUTO_INCREMENT COMMENT '로그 ID',
    aircraft_id INT NOT NULL COMMENT '항공기 ID',
    maintenance_type ENUM('routine', 'repair', 'overhaul', 'inspection') NOT NULL COMMENT '정비 유형',
    description TEXT COMMENT '정비 내용',
    start_date DATE NOT NULL COMMENT '정비 시작일',
    end_date DATE COMMENT '정비 완료일',
    technician_name VARCHAR(100) COMMENT '담당 정비사',
    cost DECIMAL(12, 2) COMMENT '정비 비용',
    parts_replaced TEXT COMMENT '교체 부품',
    FOREIGN KEY (aircraft_id) REFERENCES aircraft(aircraft_id)
) COMMENT='정비 이력 테이블' CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Pilots table (조종사 정보)
CREATE TABLE pilots (
    pilot_id INT PRIMARY KEY AUTO_INCREMENT COMMENT '조종사 ID',
    employee_no VARCHAR(20) NOT NULL UNIQUE COMMENT '사번',
    name VARCHAR(100) NOT NULL COMMENT '이름',
    license_type VARCHAR(20) NOT NULL COMMENT '자격증 종류',
    license_no VARCHAR(50) NOT NULL COMMENT '자격증 번호',
    license_expiry DATE COMMENT '자격증 만료일',
    total_flight_hours DECIMAL(10, 2) DEFAULT 0 COMMENT '총 비행시간',
    hire_date DATE COMMENT '입사일',
    status ENUM('active', 'on_leave', 'retired') DEFAULT 'active' COMMENT '상태'
) COMMENT='조종사 정보 테이블' CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Insert sample data
INSERT INTO aircraft (registration_no, model, manufacturer, manufacture_date, status, total_flight_hours, last_maintenance_date) VALUES
('HL7001', 'A320-200', 'Airbus', '2015-03-15', 'active', 25000.50, '2024-11-01'),
('HL7002', 'B737-800', 'Boeing', '2018-07-20', 'active', 18500.25, '2024-10-15'),
('HL7003', 'A330-300', 'Airbus', '2012-01-10', 'maintenance', 42000.00, '2024-12-01'),
('HL7004', 'B777-300ER', 'Boeing', '2016-09-05', 'active', 31200.75, '2024-09-20'),
('HL7005', 'A321neo', 'Airbus', '2022-05-12', 'active', 5600.30, '2024-11-25');

INSERT INTO pilots (employee_no, name, license_type, license_no, license_expiry, total_flight_hours, hire_date, status) VALUES
('P001', '김기장', 'ATPL', 'KR-ATPL-2010-001', '2025-06-30', 15000.00, '2010-03-01', 'active'),
('P002', '이부기장', 'CPL', 'KR-CPL-2015-042', '2025-03-15', 8500.50, '2015-06-15', 'active'),
('P003', '박기장', 'ATPL', 'KR-ATPL-2008-023', '2025-09-30', 22000.00, '2008-01-10', 'active'),
('P004', '최부기장', 'CPL', 'KR-CPL-2020-088', '2026-01-20', 3200.25, '2020-09-01', 'active');

INSERT INTO flight_records (aircraft_id, flight_no, departure_airport, arrival_airport, departure_time, arrival_time, flight_duration_min, pilot_id, status) VALUES
(1, 'KE001', 'ICN', 'NRT', '2024-12-18 08:00:00', '2024-12-18 10:30:00', 150, 1, 'arrived'),
(2, 'KE123', 'ICN', 'PVG', '2024-12-18 09:30:00', '2024-12-18 11:00:00', 90, 2, 'arrived'),
(1, 'KE002', 'NRT', 'ICN', '2024-12-18 14:00:00', '2024-12-18 16:30:00', 150, 1, 'arrived'),
(4, 'KE081', 'ICN', 'LAX', '2024-12-18 10:00:00', '2024-12-18 06:00:00', 720, 3, 'departed'),
(5, 'KE501', 'ICN', 'HND', '2024-12-19 07:00:00', NULL, NULL, 4, 'scheduled');

INSERT INTO maintenance_logs (aircraft_id, maintenance_type, description, start_date, end_date, technician_name, cost, parts_replaced) VALUES
(1, 'routine', 'A-Check 정기점검', '2024-11-01', '2024-11-03', '정비사A', 50000.00, '오일 필터, 브레이크 패드'),
(2, 'inspection', '착륙장치 점검', '2024-10-15', '2024-10-16', '정비사B', 15000.00, NULL),
(3, 'overhaul', '엔진 오버홀', '2024-12-01', NULL, '정비사C', 500000.00, '엔진 부품 일체'),
(4, 'repair', '객실 좌석 수리', '2024-09-20', '2024-09-21', '정비사D', 8000.00, '좌석 쿠션 10개');
