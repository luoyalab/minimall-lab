package gateway

import (
	"github.com/gin-gonic/gin"
	"minimall-lab/internal/gateway/middleware"
	pb "minimall-protocol/gen/go/pb"
)

func (h *Handler) register(c *gin.Context) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Nickname string `json:"nickname"`
	}
	if !bindJSON(c, &body) {
		return
	}
	resp, err := h.clients.User.RegisterUser(c.Request.Context(), &pb.RegisterUserRequest{
		Username: body.Username, Password: body.Password, Nickname: body.Nickname,
	})
	if err != nil {
		respondPB(c, nil, err)
		return
	}
	middleware.IssueAuthResponse(c, h.settings, resp.GetUserId(), resp.GetUsername(), resp.GetNickname())
}

func (h *Handler) login(c *gin.Context) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !bindJSON(c, &body) {
		return
	}
	resp, err := h.clients.User.LoginUser(c.Request.Context(), &pb.LoginUserRequest{
		Username: body.Username, Password: body.Password,
	})
	if err != nil {
		respondPB(c, nil, err)
		return
	}
	middleware.IssueAuthResponse(c, h.settings, resp.GetUserId(), resp.GetUsername(), resp.GetNickname())
}
