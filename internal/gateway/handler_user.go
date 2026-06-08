package gateway

import (
	"strings"

	"github.com/gin-gonic/gin"
	pb "minimall-protocol/gen/go/pb"
)

func (h *Handler) createUser(c *gin.Context) {
	var body struct {
		UserID   string `json:"userID"`
		Nickname string `json:"nickname"`
	}
	if !bindJSON(c, &body) {
		return
	}
	resp, err := h.clients.User.CreateUser(c.Request.Context(), &pb.CreateUserRequest{
		UserId: body.UserID, Nickname: body.Nickname,
	})
	respondPB(c, resp, err)
}

func (h *Handler) getUser(c *gin.Context) {
	resp, err := h.clients.User.GetUser(c.Request.Context(), &pb.GetUserRequest{UserId: c.Param("userID")})
	respondPB(c, resp, err)
}

func (h *Handler) listUserAddresses(c *gin.Context) {
	uid := c.Param("userID")
	if !h.requireSelf(c, uid) {
		return
	}
	resp, err := h.clients.User.ListUserAddresses(c.Request.Context(), &pb.ListUserAddressesRequest{UserId: uid})
	respondPB(c, resp, err)
}

func (h *Handler) createUserAddress(c *gin.Context) {
	uid := c.Param("userID")
	if !h.requireSelf(c, uid) {
		return
	}
	var body struct {
		ContactName string `json:"contactName"`
		Receiver    string `json:"receiver"`
		Phone       string `json:"phone"`
		Region      string `json:"region"`
		Province    string `json:"province"`
		City        string `json:"city"`
		District    string `json:"district"`
		Detail      string `json:"detail"`
		SetDefault  bool   `json:"setDefault"`
		IsDefault   bool   `json:"isDefault"`
	}
	if !bindJSON(c, &body) {
		return
	}
	contact := body.ContactName
	if contact == "" {
		contact = body.Receiver
	}
	region := body.Region
	if region == "" {
		region = stringsTrimJoin(body.Province, body.City, body.District)
	}
	setDefault := body.SetDefault || body.IsDefault
	resp, err := h.clients.User.CreateUserAddress(c.Request.Context(), &pb.CreateUserAddressRequest{
		UserId: uid, ContactName: contact, Phone: body.Phone,
		Region: region, Detail: body.Detail, SetDefault: setDefault,
	})
	respondPB(c, resp, err)
}

func (h *Handler) deleteUserAddress(c *gin.Context) {
	uid := c.Param("userID")
	if !h.requireSelf(c, uid) {
		return
	}
	resp, err := h.clients.User.DeleteUserAddress(c.Request.Context(), &pb.DeleteUserAddressRequest{
		UserId: uid, AddressId: c.Param("addressID"),
	})
	respondPB(c, resp, err)
}

func (h *Handler) setDefaultUserAddress(c *gin.Context) {
	uid := c.Param("userID")
	if !h.requireSelf(c, uid) {
		return
	}
	resp, err := h.clients.User.SetDefaultAddress(c.Request.Context(), &pb.SetDefaultAddressRequest{
		UserId: uid, AddressId: c.Param("addressID"),
	})
	respondPB(c, resp, err)
}

func setupUserRoutes(r *gin.Engine, protected *gin.RouterGroup, h *Handler) {
	r.POST("/users", h.createUser)
	r.GET("/users/:userID", h.getUser)
	protected.GET("/users/:userID/addresses", h.listUserAddresses)
	protected.POST("/users/:userID/addresses", h.createUserAddress)
	protected.DELETE("/users/:userID/addresses/:addressID", h.deleteUserAddress)
	protected.POST("/users/:userID/addresses/:addressID/default", h.setDefaultUserAddress)
}

func stringsTrimJoin(parts ...string) string {
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, " ")
}
