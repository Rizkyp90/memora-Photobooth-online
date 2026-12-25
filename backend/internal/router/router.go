// Package router wires routes to handlers.
package router

import (
	"time"

	"github.com/gin-gonic/gin"

	"memora/backend/internal/config"
	"memora/backend/internal/handlers"
	"memora/backend/internal/middleware"
)

func New(cfg *config.Config, h *handlers.Handlers) (*gin.Engine, error) {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, err
	}
	r.Use(gin.Recovery(), middleware.RequestLog(), middleware.SecurityHeaders())

	jsonBody := middleware.LimitBody(1 << 20)
	uploadBody := middleware.LimitBody(cfg.MaxUploadBytes + 1<<20)

	api := r.Group("/api")
	api.Use(middleware.Maintenance(h.Settings.MaintenanceEnabled))
	api.GET("/health", h.Health)
	api.GET("/public/settings", h.PublicSettings)
	api.GET("/categories", h.Categories)
	api.GET("/backdrops", h.PublicBackdrops)
	api.GET("/stickers", h.PublicStickers)
	api.GET("/fonts", h.PublicFonts)
	api.GET("/filters", h.PublicFilters)
	api.GET("/frames", h.PublicFrames)
	api.GET("/templates", h.PublicTemplates)
	api.GET("/templates/:slug", h.PublicTemplate)
	api.GET("/assets/:id/file", h.AssetFile)

	createLimit := middleware.NewRateLimiter(20, 10*time.Minute)
	uploadLimit := middleware.NewRateLimiter(80, 10*time.Minute)
	xhr := middleware.RequireXHR()
	api.POST("/sessions", jsonBody, xhr, createLimit.Middleware(), h.CreateSession)
	listLimit := middleware.NewRateLimiter(120, time.Minute)
	api.GET("/sessions", listLimit.Middleware(), h.ListSessions)
	sess := api.Group("/sessions/:id")
	sess.GET("", h.GetSession)
	sess.PATCH("", jsonBody, xhr, h.UpdateSession)
	sess.DELETE("", xhr, h.DeleteSession)
	sess.POST("/photos", uploadBody, xhr, uploadLimit.Middleware(), h.UploadPhoto)
	sess.DELETE("/photos/:photoId", xhr, h.DeletePhoto)
	sess.GET("/photos/:photoId/file", h.PhotoFile)
	sess.GET("/composition", h.GetComposition)
	sess.PUT("/composition", middleware.LimitBody(512<<10), xhr, h.SaveComposition)
	sess.POST("/composition/export", uploadBody, xhr, uploadLimit.Middleware(), h.UploadExport)
	sess.GET("/composition/export", h.OwnerExport)
	sess.POST("/shares", jsonBody, xhr, h.CreateShare)
	sess.GET("/shares", h.ListShares)
	sess.PATCH("/shares/:shareId", jsonBody, xhr, h.UpdateShare)
	sess.DELETE("/shares/:shareId", xhr, h.RevokeShare)
	sess.GET("/guestbook", h.OwnerGuestbook)
	sess.DELETE("/guestbook/:messageId", xhr, h.OwnerDeleteMessage)
	shareLimit := middleware.NewRateLimiter(240, time.Minute)
	api.GET("/shares/:token", shareLimit.Middleware(), h.PublicShare)
	api.GET("/shares/:token/image", shareLimit.Middleware(), h.PublicShareImage)

	bookRead := middleware.NewRateLimiter(240, time.Minute)
	bookPost := middleware.NewRateLimiter(6, 10*time.Minute)
	bookReact := middleware.NewRateLimiter(60, 10*time.Minute)
	bookReport := middleware.NewRateLimiter(10, 10*time.Minute)
	book := api.Group("/guestbooks/:token")
	book.GET("", bookRead.Middleware(), h.Guestbook)
	book.POST("/messages", jsonBody, xhr, bookPost.Middleware(), h.PostGuestbook)
	book.DELETE("/messages/:messageId", xhr, h.DeleteGuestbookMessage)
	book.POST("/messages/:messageId/reactions", jsonBody, xhr, bookReact.Middleware(), h.ReactGuestbook)
	book.POST("/messages/:messageId/report", jsonBody, xhr, bookReport.Middleware(), h.ReportGuestbook)

	roomCreate := middleware.NewRateLimiter(10, 10*time.Minute)
	roomJoin := middleware.NewRateLimiter(40, 10*time.Minute)
	roomLook := middleware.NewRateLimiter(120, time.Minute)
	roomPhoto := middleware.NewRateLimiter(200, 10*time.Minute)
	roomSock := middleware.NewRateLimiter(90, time.Minute)
	api.POST("/rooms", jsonBody, xhr, roomCreate.Middleware(), h.CreateRoom)
	api.POST("/rooms/join", jsonBody, xhr, roomJoin.Middleware(), h.JoinRoom)
	rm := api.Group("/rooms/:code")
	rm.GET("/preview", roomLook.Middleware(), h.RoomPreview)
	rm.GET("", h.GetRoom)
	rm.GET("/ws", roomSock.Middleware(), h.RoomSocket)
	rm.POST("/ready", jsonBody, xhr, h.RoomReady)
	rm.POST("/config", jsonBody, xhr, h.RoomConfig)
	rm.POST("/lock", jsonBody, xhr, h.RoomLock)
	rm.POST("/kick", jsonBody, xhr, h.RoomKick)
	rm.POST("/start", jsonBody, xhr, h.RoomStart)
	rm.POST("/submit", jsonBody, xhr, h.RoomSubmit)
	rm.POST("/leave", jsonBody, xhr, h.RoomLeave)
	rm.POST("/close", jsonBody, xhr, h.RoomClose)
	rm.POST("/compose", jsonBody, xhr, h.RoomCompose)
	rm.POST("/complete", jsonBody, xhr, h.RoomComplete)
	rm.POST("/photos", uploadBody, xhr, roomPhoto.Middleware(), h.RoomUploadPhoto)
	rm.GET("/photos", h.RoomMyPhotos)
	rm.GET("/photos/:photoId/file", h.RoomPhotoFile)
	rm.GET("/result", h.RoomResult)

	loginLimit := middleware.NewRateLimiter(5, 15*time.Minute)
	admin := api.Group("/admin")
	admin.POST("/login", jsonBody, loginLimit.Middleware(), h.AdminLogin)

	protected := admin.Group("", middleware.AdminRequired(h.Auth))
	protected.GET("/me", h.AdminMe)
	protected.GET("/overview", h.AdminOverview)

	j := protected.Group("", jsonBody)
	j.POST("/logout", h.AdminLogout)
	j.GET("/categories", h.AdminCategories)
	j.POST("/categories", h.AdminCreateCategory)
	j.PATCH("/categories/:id", h.AdminUpdateCategory)
	j.DELETE("/categories/:id", h.AdminDeleteCategory)
	j.GET("/backdrops", h.AdminBackdrops)
	j.PATCH("/backdrops/:id", h.AdminUpdateBackdrop)
	j.DELETE("/backdrops/:id", h.AdminDeleteBackdrop)
	j.GET("/stickers", h.AdminStickers)
	j.PATCH("/stickers/:id", h.AdminUpdateSticker)
	j.DELETE("/stickers/:id", h.AdminDeleteSticker)
	j.GET("/fonts", h.AdminFonts)
	j.PATCH("/fonts/:id", h.AdminUpdateFont)
	j.DELETE("/fonts/:id", h.AdminDeleteFont)
	j.GET("/filters", h.AdminFilters)
	j.POST("/filters", h.AdminCreateFilter)
	j.PATCH("/filters/:id", h.AdminUpdateFilter)
	j.DELETE("/filters/:id", h.AdminDeleteFilter)
	j.GET("/frames", h.AdminFrames)
	j.POST("/frames", h.AdminCreateFrame)
	j.PATCH("/frames/:id", h.AdminUpdateFrame)
	j.DELETE("/frames/:id", h.AdminDeleteFrame)
	j.GET("/templates", h.AdminTemplates)
	j.POST("/templates", h.AdminCreateTemplate)
	j.PATCH("/templates/:id", h.AdminUpdateTemplate)
	j.DELETE("/templates/:id", h.AdminDeleteTemplate)

	j.GET("/guestbook/messages", h.AdminGuestbook)
	j.PATCH("/guestbook/messages/:messageId", h.AdminHideMessage)
	j.DELETE("/guestbook/messages/:messageId", h.AdminDeleteMessage)
	j.POST("/guestbook/links/:shareId/block", h.AdminBlockGuestbook)

	j.GET("/rooms", h.AdminRooms)
	j.POST("/rooms/:code/close", h.AdminCloseRoom)
	j.GET("/gallery", h.AdminGallery)
	j.GET("/storage", h.AdminStorage)
	j.DELETE("/gallery/:id", h.AdminDeleteSession)
	j.GET("/settings", h.AdminSettings)
	j.PATCH("/settings", h.AdminUpdateSettings)
	j.GET("/cleanup", h.AdminCleanupStatus)
	j.POST("/cleanup/run", h.AdminRunCleanup)

	up := protected.Group("", uploadBody)
	up.POST("/backdrops", h.AdminCreateBackdrop)
	up.POST("/stickers", h.AdminCreateSticker)
	up.POST("/fonts", h.AdminCreateFont)

	return r, nil
}
