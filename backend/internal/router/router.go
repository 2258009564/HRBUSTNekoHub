package router

import (
	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/handler"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/pkg/mailer"
	"hrbust-nekohub/internal/pkg/s3util"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func New(db *gorm.DB, cfg *config.Config, m *mailer.Mailer, pool *s3util.Pool) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS(cfg.CORSAllowOrigins))

	authH := handler.NewAuthHandler(db, cfg, m)
	catalogH := handler.NewCatalogHandler(db)
	matH := handler.NewMaterialHandler(db, cfg, pool)
	adminH := handler.NewAdminHandler(db, pool)

	api := r.Group("/api")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "hrbust-nekohub"})
		})

		// Public catalog (guests can browse directory, no download links exposed)
		api.GET("/majors", catalogH.ListMajors)
		api.GET("/courses", catalogH.ListCourses)
		api.GET("/materials", matH.List)
		api.GET("/materials/:id", matH.Get)

		// Auth
		api.POST("/auth/send-code", authH.SendCode)
		api.POST("/auth/register", authH.Register)
		api.POST("/auth/login", authH.Login)

		// Authenticated (banned users retain download & report permissions)
		authed := api.Group("")
		authed.Use(middleware.AuthRequired(db, cfg.JWTSecret))
		{
			authed.GET("/auth/me", authH.Me)
			authed.PATCH("/auth/profile", authH.UpdateProfile)
			authed.GET("/my/materials", matH.ListMine)
			authed.DELETE("/materials/:id", matH.DeleteMine)
			authed.POST("/materials/:id/download", matH.Download)
			authed.POST("/materials/:id/report", matH.Report)

			// Verified & Not Banned required for uploading or adding missing majors/courses
			uploaders := authed.Group("")
			uploaders.Use(middleware.VerifiedAndNotBanned())
			{
				uploaders.POST("/majors", catalogH.CreateMajor)
				uploaders.POST("/courses", catalogH.CreateCourse)
				uploaders.POST("/materials/presign-upload", matH.PresignUpload)
				uploaders.POST("/materials/:id/confirm", matH.ConfirmUpload)
			}

			// Admin panel
			admin := authed.Group("/admin")
			admin.Use(middleware.AdminRequired())
			{
				admin.GET("/materials", adminH.ListMaterials)
				admin.DELETE("/materials/:id", adminH.DeleteMaterial)
				admin.POST("/materials/batch-delete", adminH.BatchDeleteMaterials)
				admin.GET("/reports", adminH.ListReports)
				admin.POST("/reports/:id/resolve", adminH.ResolveReport)
				admin.POST("/reports/batch-resolve", adminH.BatchResolveReports)
				admin.GET("/users", adminH.ListUsers)
				admin.PATCH("/users/:id/verify", adminH.SetUserVerified)
				admin.PATCH("/users/:id/ban", adminH.SetUserBanned)
				admin.GET("/buckets", adminH.ListBuckets)
				admin.POST("/buckets", adminH.CreateBucket)
				admin.PATCH("/buckets/:id", adminH.UpdateBucket)
				admin.POST("/buckets/:id/recalculate", adminH.RecalculateBucket)
				admin.POST("/courses/import", adminH.ImportCourses)
			}
		}
	}

	return r
}
