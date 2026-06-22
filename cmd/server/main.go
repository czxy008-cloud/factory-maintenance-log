package main

import (
	"factory-maintenance-log/internal/config"
	"factory-maintenance-log/internal/handler"
	"factory-maintenance-log/internal/repository"
	"factory-maintenance-log/internal/router"
	"factory-maintenance-log/internal/scheduler"
	"factory-maintenance-log/internal/service"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	BuildTime string
	GoVersion string
)

func main() {
	cfg := config.Default()

	fmt.Printf("设备维护保养记录管理系统 启动中...\n")
	fmt.Printf("编译时间: %s | Go版本: %s\n", BuildTime, GoVersion)

	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatalf("创建上传目录失败: %v", err)
	}

	db, err := gorm.Open(mysql.Open(cfg.Database.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("获取数据库实例失败: %v", err)
	}
	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)

	fmt.Println("数据库连接成功")

	equipRepo := repository.NewEquipmentRepo(db)
	spareRepo := repository.NewSparePartRepo(db)
	planRepo := repository.NewMaintenancePlanRepo(db)
	woRepo := repository.NewWorkOrderRepo(db)
	runtimeRepo := repository.NewRuntimeLogRepo(db)

	equipSvc := service.NewEquipmentService(equipRepo, spareRepo)
	spareSvc := service.NewSparePartService(spareRepo)
	planSvc := service.NewMaintenancePlanService(planRepo, equipRepo, woRepo)
	woSvc := service.NewWorkOrderService(woRepo, equipRepo, spareRepo, runtimeRepo)
	dashSvc := service.NewDashboardService(equipRepo, woRepo)

	equipH := handler.NewEquipmentHandler(equipSvc)
	spareH := handler.NewSparePartHandler(spareSvc)
	planH := handler.NewMaintenancePlanHandler(planSvc)
	woH := handler.NewWorkOrderHandler(woSvc)
	dashH := handler.NewDashboardHandler(dashSvc)
	uploadH := handler.NewUploadHandler(uploadDir)

	r := router.Setup(equipH, spareH, planH, woH, dashH, uploadH, cfg.Server.StaticDir, uploadDir)

	maintenanceScheduler := scheduler.NewMaintenanceScheduler(planSvc, time.Hour)
	maintenanceScheduler.Start()
	defer maintenanceScheduler.Stop()

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	fmt.Printf("服务已启动，监听端口: %d\n", cfg.Server.Port)
	fmt.Printf("前端页面: http://localhost:%d/\n", cfg.Server.Port)
	fmt.Printf("二维码示例: http://localhost:%d/qrcode/EQ-2024-001\n", cfg.Server.Port)
	fmt.Printf("调度器: 已启动，每小时自动检查保养计划并生成工单\n")

	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
