package router

import (
	"factory-maintenance-log/internal/handler"
	"factory-maintenance-log/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(
	equipH *handler.EquipmentHandler,
	spareH *handler.SparePartHandler,
	planH *handler.MaintenancePlanHandler,
	woH *handler.WorkOrderHandler,
	dashH *handler.DashboardHandler,
	uploadH *handler.UploadHandler,
	staticDir string,
	uploadDir string,
) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())

	r.LoadHTMLGlob(staticDir + "/*.html")

	if staticDir != "" {
		r.Static("/static", staticDir)
		r.Static("/uploads", uploadDir)
		r.StaticFile("/", staticDir+"/index.html")
		r.StaticFile("/index.html", staticDir+"/index.html")
	}

	r.GET("/qrcode/:code", equipH.QRCodeRedirect)

	api := r.Group("/api/v1")
	{
		equip := api.Group("/equipment")
		{
			equip.POST("", equipH.Create)
			equip.GET("", equipH.List)
			equip.GET("/code/:code", equipH.GetByCode)
			equip.GET("/:id", equipH.GetByID)
			equip.PUT("/:id", equipH.Update)
			equip.DELETE("/:id", equipH.Delete)
			equip.GET("/:id/spare-parts", equipH.GetSpareParts)
		}

		spare := api.Group("/spare-parts")
		{
			spare.POST("", spareH.Create)
			spare.GET("/:id", spareH.GetByID)
			spare.GET("/equipment/:equipmentId", spareH.ListByEquipment)
			spare.PUT("/:id", spareH.Update)
			spare.DELETE("/:id", spareH.Delete)
		}

		plans := api.Group("/maintenance-plans")
		{
			plans.POST("", planH.Create)
			plans.GET("", planH.List)
			plans.GET("/:id", planH.GetByID)
			plans.PUT("/:id", planH.Update)
			plans.DELETE("/:id", planH.Delete)
			plans.POST("/trigger-check", planH.TriggerCheck)
		}

		orders := api.Group("/work-orders")
		{
			orders.POST("", woH.Create)
			orders.GET("", woH.List)
			orders.GET("/:id", woH.GetByID)
			orders.POST("/:id/assign", woH.Assign)
			orders.POST("/:id/start", woH.StartProgress)
			orders.POST("/:id/complete", woH.Complete)
			orders.POST("/:id/close", woH.Close)
		}

		upload := api.Group("/upload")
		{
			upload.POST("/photo", uploadH.UploadPhoto)
		}

		dashboard := api.Group("/dashboard")
		{
			dashboard.GET("/stats", dashH.GetStats)
		}
	}

	return r
}
