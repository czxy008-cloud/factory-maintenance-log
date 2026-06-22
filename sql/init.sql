-- ============================================================================
-- 设备维护保养记录管理系统 - 数据库初始化脚本
-- 数据库: MySQL 8.0+
-- 字符集: utf8mb4 (支持中文及emoji)
-- 排序规则: utf8mb4_unicode_ci
-- 说明: 本脚本定义了设备台账、备件清单、保养计划、维修工单等核心业务表
--       所有外键约束均已明确声明，确保数据引用完整性
-- ============================================================================

-- 创建数据库
CREATE DATABASE IF NOT EXISTS `factory_maintenance`
    DEFAULT CHARACTER SET utf8mb4
    DEFAULT COLLATE utf8mb4_unicode_ci;

USE `factory_maintenance`;

-- ----------------------------------------------------------------------------
-- 表1: equipment（设备台账）
-- 用途: 记录车间所有设备的基本档案信息，包括型号、出厂日期、责任人等
-- 关系: 被 spare_parts、maintenance_plans、work_orders 表通过外键引用
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS `equipment` (
    `id`            BIGINT UNSIGNED   NOT NULL AUTO_INCREMENT  COMMENT '设备主键ID',
    `code`          VARCHAR(64)       NOT NULL                 COMMENT '设备编号（如EQ-2024-001），唯一标识',
    `name`          VARCHAR(128)      NOT NULL                 COMMENT '设备名称（如CNC数控铣床-3号）',
    `model`         VARCHAR(128)      NOT NULL                 COMMENT '设备型号（如VMC850）',
    `manufacturer`  VARCHAR(128)      DEFAULT NULL             COMMENT '制造商/厂家名称',
    `factory_date`  DATE              DEFAULT NULL             COMMENT '出厂日期',
    `install_date`  DATE              DEFAULT NULL             COMMENT '安装投产日期',
    `location`      VARCHAR(256)      DEFAULT NULL             COMMENT '安装位置（如A车间-3号线）',
    `responsible_person` VARCHAR(64)  DEFAULT NULL             COMMENT '设备责任人姓名',
    `status`        TINYINT UNSIGNED  NOT NULL DEFAULT 1       COMMENT '设备状态: 1=运行中 2=停机 3=维修中 4=报废',
    `running_hours` DECIMAL(10,2)     NOT NULL DEFAULT 0.00    COMMENT '累计运行小时数，用于按运行时间触发的保养计划',
    `health_score`  TINYINT UNSIGNED  NOT NULL DEFAULT 100     COMMENT '设备健康度评分(0-100)，100为最佳状态',
    `qrcode`        VARCHAR(256)      DEFAULT NULL             COMMENT '设备二维码标识URL，用于扫码报修',
    `remark`        TEXT              DEFAULT NULL             COMMENT '备注信息',
    `created_at`    DATETIME          NOT NULL DEFAULT CURRENT_TIMESTAMP  COMMENT '记录创建时间',
    `updated_at`    DATETIME          NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '记录更新时间',
    `deleted_at`    DATETIME          DEFAULT NULL             COMMENT '软删除时间（NULL表示未删除）',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_equipment_code` (`code`),
    KEY `idx_equipment_status` (`status`),
    KEY `idx_equipment_responsible` (`responsible_person`),
    KEY `idx_equipment_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
  COMMENT='设备台账主表 - 记录设备基本档案信息';

-- ----------------------------------------------------------------------------
-- 表2: spare_parts（备件清单）
-- 用途: 记录每台设备的关键备件信息，便于维修时快速查找和更换
-- 关系: 通过 equipment_id 外键关联 equipment 表
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS `spare_parts` (
    `id`              BIGINT UNSIGNED   NOT NULL AUTO_INCREMENT  COMMENT '备件主键ID',
    `equipment_id`    BIGINT UNSIGNED   NOT NULL                 COMMENT '关联设备ID，外键引用equipment.id',
    `part_code`       VARCHAR(64)       NOT NULL                 COMMENT '备件编号（如SP-Bearing-001）',
    `part_name`       VARCHAR(128)      NOT NULL                 COMMENT '备件名称（如主轴轴承）',
    `specification`   VARCHAR(256)      DEFAULT NULL             COMMENT '规格型号（如SKF 6205-2RS）',
    `quantity`        INT UNSIGNED      NOT NULL DEFAULT 0        COMMENT '库存数量',
    `min_quantity`    INT UNSIGNED      NOT NULL DEFAULT 1        COMMENT '最低库存预警数量，低于此值触发补货提醒',
    `unit_price`      DECIMAL(10,2)     DEFAULT NULL             COMMENT '单价（元）',
    `supplier`        VARCHAR(128)      DEFAULT NULL             COMMENT '供应商名称',
    `lead_time_days`  INT UNSIGNED      DEFAULT NULL             COMMENT '采购提前期（天）',
    `remark`          TEXT              DEFAULT NULL             COMMENT '备注信息',
    `created_at`      DATETIME          NOT NULL DEFAULT CURRENT_TIMESTAMP  COMMENT '记录创建时间',
    `updated_at`      DATETIME          NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '记录更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_spare_part_code` (`part_code`),
    KEY `idx_spare_parts_equipment` (`equipment_id`),
    CONSTRAINT `fk_spare_parts_equipment`
        FOREIGN KEY (`equipment_id`) REFERENCES `equipment` (`id`)
        ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
  COMMENT='备件清单表 - 记录设备关键备件及库存信息';

-- ----------------------------------------------------------------------------
-- 表3: maintenance_plans（预防性维护计划）
-- 用途: 定义周期性保养任务规则，系统根据规则自动生成待办工单
-- 关系: 通过 equipment_id 外键关联 equipment 表
--       被 work_orders 表通过外键引用
-- 保养周期类型说明:
--   - running_hours: 按运行小时数触发（如每500运行小时保养一次）
--   - daily:         按天周期触发
--   - weekly:        按周周期触发
--   - monthly:       按月周期触发
--   - quarterly:     按季度周期触发
--   - yearly:        按年周期触发
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS `maintenance_plans` (
    `id`                  BIGINT UNSIGNED   NOT NULL AUTO_INCREMENT  COMMENT '计划主键ID',
    `equipment_id`        BIGINT UNSIGNED   NOT NULL                 COMMENT '关联设备ID，外键引用equipment.id',
    `plan_name`           VARCHAR(128)      NOT NULL                 COMMENT '计划名称（如月度常规保养）',
    `plan_type`           VARCHAR(32)       NOT NULL                 COMMENT '保养周期类型: running_hours/daily/weekly/monthly/quarterly/yearly',
    `cycle_interval`      INT UNSIGNED      NOT NULL DEFAULT 1        COMMENT '周期间隔数值（如周期类型=monthly且间隔=3，表示每3个月一次）',
    `running_hours_trigger` DECIMAL(10,2)   DEFAULT NULL             COMMENT '运行小时数触发阈值（仅plan_type=running_hours时使用，如500.00表示每500小时）',
    `last_executed_at`    DATETIME          DEFAULT NULL             COMMENT '上次执行时间，用于计算下次执行时间',
    `last_running_hours`  DECIMAL(10,2)     DEFAULT NULL             COMMENT '上次执行时的累计运行小时数（用于按运行小时触发的计划）',
    `next_execution_at`   DATETIME          DEFAULT NULL             COMMENT '下次预计执行时间（按时间周期的计划使用）',
    `description`         TEXT              DEFAULT NULL             COMMENT '保养内容描述',
    `estimated_duration`  INT UNSIGNED      DEFAULT NULL             COMMENT '预计耗时（分钟）',
    `status`              TINYINT UNSIGNED  NOT NULL DEFAULT 1        COMMENT '计划状态: 1=启用 2=停用 3=已完成',
    `auto_generate`       TINYINT(1)        NOT NULL DEFAULT 1        COMMENT '是否自动生成工单: 1=是 0=否',
    `created_at`          DATETIME          NOT NULL DEFAULT CURRENT_TIMESTAMP  COMMENT '记录创建时间',
    `updated_at`          DATETIME          NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '记录更新时间',
    PRIMARY KEY (`id`),
    KEY `idx_maintenance_plans_equipment` (`equipment_id`),
    KEY `idx_maintenance_plans_status` (`status`),
    KEY `idx_maintenance_plans_next_exec` (`next_execution_at`),
    CONSTRAINT `fk_maintenance_plans_equipment`
        FOREIGN KEY (`equipment_id`) REFERENCES `equipment` (`id`)
        ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
  COMMENT='预防性维护计划表 - 定义周期性保养任务规则';

-- ----------------------------------------------------------------------------
-- 表4: work_orders（维修/保养工单）
-- 用途: 记录所有维修和保养工单的完整生命周期
-- 关系: 通过 equipment_id 外键关联 equipment 表
--       通过 maintenance_plan_id 外键关联 maintenance_plans 表（可为空，故障报修工单无关联计划）
-- 工单类型说明:
--   - preventive: 预防性保养工单（由保养计划自动生成）
--   - corrective: 故障维修工单（由现场人员扫码报修创建）
-- 工单状态流转: pending -> assigned -> in_progress -> completed -> closed
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS `work_orders` (
    `id`                    BIGINT UNSIGNED   NOT NULL AUTO_INCREMENT  COMMENT '工单主键ID',
    `order_no`              VARCHAR(64)       NOT NULL                 COMMENT '工单编号（如WO-20240615-001），唯一标识',
    `equipment_id`          BIGINT UNSIGNED   NOT NULL                 COMMENT '关联设备ID，外键引用equipment.id',
    `maintenance_plan_id`   BIGINT UNSIGNED   DEFAULT NULL             COMMENT '关联保养计划ID（故障工单可为空），外键引用maintenance_plans.id',
    `order_type`            VARCHAR(32)       NOT NULL                 COMMENT '工单类型: preventive=预防性保养 corrective=故障维修',
    `status`                VARCHAR(32)       NOT NULL DEFAULT 'pending' COMMENT '工单状态: pending=待派单 assigned=已派单 in_progress=进行中 completed=已完成 closed=已关闭',
    `fault_description`     TEXT              DEFAULT NULL             COMMENT '故障描述（故障报修时由现场工人填写）',
    `fault_photos`          JSON              DEFAULT NULL             COMMENT '故障照片URL列表（JSON数组格式，如["/uploads/fault/1.jpg"]）',
    `reporter_name`         VARCHAR(64)       DEFAULT NULL             COMMENT '报修人姓名',
    `reporter_contact`      VARCHAR(64)       DEFAULT NULL             COMMENT '报修人联系方式',
    `assigned_to`           VARCHAR(64)       DEFAULT NULL             COMMENT '维修人员姓名',
    `assigned_at`           DATETIME          DEFAULT NULL             COMMENT '派单时间',
    `started_at`            DATETIME          DEFAULT NULL             COMMENT '维修开始时间',
    `completed_at`          DATETIME          DEFAULT NULL             COMMENT '维修完成时间',
    `actual_duration`       INT UNSIGNED      DEFAULT NULL             COMMENT '实际耗时（分钟）',
    `resolution`            TEXT              DEFAULT NULL             COMMENT '处理结果描述（维修人员填写）',
    `resolution_photos`     JSON              DEFAULT NULL             COMMENT '维修后照片URL列表（JSON数组格式）',
    `used_spare_parts`      JSON              DEFAULT NULL             COMMENT '使用的备件清单（JSON数组，如[{"part_id":1,"quantity":2}]）',
    `downtime_hours`        DECIMAL(6,2)      DEFAULT NULL             COMMENT '设备停机时长（小时）',
    `priority`              TINYINT UNSIGNED  NOT NULL DEFAULT 2        COMMENT '优先级: 1=紧急 2=普通 3=低优先',
    `remark`                TEXT              DEFAULT NULL             COMMENT '备注信息',
    `created_at`            DATETIME          NOT NULL DEFAULT CURRENT_TIMESTAMP  COMMENT '记录创建时间',
    `updated_at`            DATETIME          NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '记录更新时间',
    `closed_at`             DATETIME          DEFAULT NULL             COMMENT '工单关闭时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_work_order_no` (`order_no`),
    KEY `idx_work_orders_equipment` (`equipment_id`),
    KEY `idx_work_orders_plan` (`maintenance_plan_id`),
    KEY `idx_work_orders_status` (`status`),
    KEY `idx_work_orders_type` (`order_type`),
    KEY `idx_work_orders_assigned` (`assigned_to`),
    KEY `idx_work_orders_created` (`created_at`),
    CONSTRAINT `fk_work_orders_equipment`
        FOREIGN KEY (`equipment_id`) REFERENCES `equipment` (`id`)
        ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT `fk_work_orders_maintenance_plan`
        FOREIGN KEY (`maintenance_plan_id`) REFERENCES `maintenance_plans` (`id`)
        ON DELETE SET NULL ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
  COMMENT='维修保养工单表 - 记录工单从创建到关闭的完整生命周期';

-- ----------------------------------------------------------------------------
-- 表5: equipment_runtime_logs（设备运行时记录）
-- 用途: 记录设备运行小时数的变更日志，用于按运行时间触发的保养计划判断
-- 关系: 通过 equipment_id 外键关联 equipment 表
--       通过 work_order_id 外键关联 work_orders 表（可为空，非工单相关记录）
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS `equipment_runtime_logs` (
    `id`              BIGINT UNSIGNED   NOT NULL AUTO_INCREMENT  COMMENT '记录主键ID',
    `equipment_id`    BIGINT UNSIGNED   NOT NULL                 COMMENT '关联设备ID，外键引用equipment.id',
    `work_order_id`   BIGINT UNSIGNED   DEFAULT NULL             COMMENT '关联工单ID（可为空），外键引用work_orders.id',
    `running_hours`   DECIMAL(10,2)     NOT NULL                 COMMENT '本次记录的累计运行小时数',
    `delta_hours`     DECIMAL(10,2)     NOT NULL DEFAULT 0.00    COMMENT '本次增加的运行小时数',
    `recorded_by`     VARCHAR(64)       DEFAULT NULL             COMMENT '记录人姓名',
    `remark`          TEXT              DEFAULT NULL             COMMENT '备注',
    `created_at`      DATETIME          NOT NULL DEFAULT CURRENT_TIMESTAMP  COMMENT '记录创建时间',
    PRIMARY KEY (`id`),
    KEY `idx_runtime_logs_equipment` (`equipment_id`),
    KEY `idx_runtime_logs_work_order` (`work_order_id`),
    KEY `idx_runtime_logs_created` (`created_at`),
    CONSTRAINT `fk_runtime_logs_equipment`
        FOREIGN KEY (`equipment_id`) REFERENCES `equipment` (`id`)
        ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT `fk_runtime_logs_work_order`
        FOREIGN KEY (`work_order_id`) REFERENCES `work_orders` (`id`)
        ON DELETE SET NULL ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
  COMMENT='设备运行时记录表 - 追踪设备运行小时数变化';

-- ============================================================================
-- 初始数据: 插入示例设备用于演示和开发测试
-- ============================================================================
INSERT INTO `equipment` (`code`, `name`, `model`, `manufacturer`, `factory_date`, `install_date`,
    `location`, `responsible_person`, `status`, `running_hours`, `health_score`, `qrcode`) VALUES
('EQ-2024-001', 'CNC数控铣床-1号', 'VMC850', '大连机床集团', '2023-03-15', '2023-06-20',
    'A车间-1号线', '张伟', 1, 3250.50, 92, '/qrcode/EQ-2024-001'),
('EQ-2024-002', '数控车床-3号', 'CK6150', '沈阳机床集团', '2022-08-10', '2023-01-15',
    'A车间-2号线', '李明', 1, 4580.00, 85, '/qrcode/EQ-2024-002'),
('EQ-2024-003', '液压冲床-2号', 'YH-100T', '济南二机床', '2021-05-20', '2021-09-01',
    'B车间-1号线', '王芳', 2, 6120.75, 68, '/qrcode/EQ-2024-003'),
('EQ-2024-004', '激光切割机-1号', 'FL3015', '大族激光', '2024-01-08', '2024-03-10',
    'C车间-1号线', '赵刚', 1, 1200.25, 96, '/qrcode/EQ-2024-004');

-- ============================================================================
-- 初始数据: 插入示例备件
-- ============================================================================
INSERT INTO `spare_parts` (`equipment_id`, `part_code`, `part_name`, `specification`,
    `quantity`, `min_quantity`, `unit_price`, `supplier`, `lead_time_days`) VALUES
(1, 'SP-BRG-001', '主轴轴承', 'SKF 6205-2RS', 5, 2, 280.00, 'SKF授权经销商', 7),
(1, 'SP-BLT-001', '主轴皮带', 'GATES 5M-450', 3, 1, 150.00, '盖茨传动', 5),
(2, 'SP-BRG-002', '主轴轴承', 'NSK 7210C', 4, 2, 350.00, 'NSK授权经销商', 7),
(2, 'SP-CHP-001', '切削液泵', 'CB-B16', 2, 1, 680.00, '力士乐', 10),
(3, 'SP-SEAL-001', '液压油封', 'TC型 80x100x12', 10, 3, 45.00, 'NOK密封件', 5),
(4, 'SP-LNS-001', '激光器镜片', 'ZnSe 2.5寸', 2, 1, 2200.00, 'II-VI公司', 15);

-- ============================================================================
-- 初始数据: 插入示例保养计划
-- ============================================================================
INSERT INTO `maintenance_plans` (`equipment_id`, `plan_name`, `plan_type`, `cycle_interval`,
    `running_hours_trigger`, `description`, `estimated_duration`, `status`, `auto_generate`) VALUES
(1, 'CNC铣床月度常规保养', 'monthly', 1, NULL,
    '检查主轴运行状态、清洁导轨、检查润滑系统、校准坐标', 120, 1, 1),
(1, 'CNC铣床500小时深度保养', 'running_hours', 1, 500.00,
    '更换主轴轴承润滑脂、检查丝杠间隙、更换切削液、全面检测', 480, 1, 1),
(2, '数控车床季度保养', 'quarterly', 1, NULL,
    '检查主轴精度、更换液压油、检查刀塔定位精度', 240, 1, 1),
(3, '液压冲床月度保养', 'monthly', 1, NULL,
    '检查液压系统压力、更换滤芯、检查安全装置', 90, 1, 1),
(4, '激光切割机半年保养', 'yearly', 2, NULL,
    '更换激光器气体、校准光路、检查切割头、更换镜片', 360, 1, 1);
