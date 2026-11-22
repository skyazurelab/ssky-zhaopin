// Package activity 实现直播、红包与分销的 C 端浏览交互与后台配置。
package activity

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
)

func init() {
	bootstrap.Register("activity", Register)

	middleware.AllowAnonymous("GET", "/api/v1/live-rooms")
	middleware.AllowAnonymous("GET", "/api/v1/live-rooms/:id")
	middleware.AllowAnonymous("GET", "/api/v1/red-packets")
	middleware.AllowAnonymous("GET", "/api/v1/activities/summary")

	middleware.BindPermission("GET", "/admin/v1/live-rooms", consts.PermLiveRoomRead)
	middleware.BindPermission("POST", "/admin/v1/live-rooms", consts.PermLiveRoomCreate)
	middleware.BindPermission("PATCH", "/admin/v1/live-rooms/:id", consts.PermLiveRoomUpdate)
	middleware.BindPermission("GET", "/admin/v1/red-packets", consts.PermRedPacketRead)
	middleware.BindPermission("POST", "/admin/v1/red-packets", consts.PermRedPacketCreate)
	middleware.BindPermission("PATCH", "/admin/v1/red-packets/:id", consts.PermRedPacketUpdate)
	middleware.BindPermission("GET", "/admin/v1/distribution/records", consts.PermDistributionRead)
}

// Register 装配运营活动 15 个端点。
func Register(r *ghttp.RouterGroup) {
	h := newHandler()

	r.GET("/api/v1/live-rooms", h.listLiveRooms)
	r.GET("/api/v1/live-rooms/:id", h.getLiveRoom)
	r.POST("/api/v1/live-rooms/:id/reserve", h.reserve)

	r.GET("/api/v1/red-packets", h.listRedPackets)
	r.POST("/api/v1/red-packets/:id/claim", h.claimRedPacket)

	r.GET("/api/v1/distribution", h.distribution)
	r.GET("/api/v1/distribution/records", h.records)
	r.GET("/api/v1/activities/summary", h.summary)

	r.GET("/admin/v1/live-rooms", h.adminListLive)
	r.POST("/admin/v1/live-rooms", h.adminCreateLive)
	r.PATCH("/admin/v1/live-rooms/:id", h.adminUpdateLive)

	r.GET("/admin/v1/red-packets", h.adminListPacket)
	r.POST("/admin/v1/red-packets", h.adminCreatePacket)
	r.PATCH("/admin/v1/red-packets/:id", h.adminUpdatePacket)

	r.GET("/admin/v1/distribution/records", h.adminRecords)
}
