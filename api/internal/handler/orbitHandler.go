package handler

import (
	"context"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/model"
	"planet/internal/pkg"
	"planet/internal/service"

	"github.com/gin-gonic/gin"
)

type OrbitHandler interface {
	Enter(c *gin.Context)
	Leave(c *gin.Context)
	GetOrbiters(c *gin.Context)
	GetOrbiting(c *gin.Context)
	AcceptOrbiter(c *gin.Context)
	RemoveOrbiter(c *gin.Context)
}

type orbitHandler struct {
	orbitSvc service.OrbitService
}

func NewOrbitHandler(orbitSvc service.OrbitService) OrbitHandler {
	return &orbitHandler{orbitSvc: orbitSvc}
}

// outgoing은 내가 상대를 Orbit하는 방향, incoming은 상대가 나를 Orbit하는 방향이다.
// 내 ID는 항상 토큰에서 가져오므로 다른 사람의 관계는 바꿀 수 없다.
func outgoing(c *gin.Context) *dto.OrbitRequest {
	return &dto.OrbitRequest{OrbiterID: c.GetString("userID"), OrbitedID: c.Param("userid")}
}

func incoming(c *gin.Context) *dto.OrbitRequest {
	return &dto.OrbitRequest{OrbiterID: c.Param("userid"), OrbitedID: c.GetString("userID")}
}

func (h *orbitHandler) Enter(c *gin.Context) {
	res, err := h.orbitSvc.Enter(c.Request.Context(), outgoing(c))
	if err != nil {
		pkg.FailErr(c, err, errcode.OrbitFailed)
		return
	}
	pkg.Success(c, 200, res)
}

func (h *orbitHandler) Leave(c *gin.Context) {
	if err := h.orbitSvc.Remove(c.Request.Context(), outgoing(c)); err != nil {
		pkg.FailErr(c, err, errcode.OrbitLeaveFailed)
		return
	}
	pkg.Success(c, 200, dto.OrbitStatusResponse{OrbitStatus: model.OrbitStatusNone})
}

func (h *orbitHandler) GetOrbiters(c *gin.Context) { listOrbitUsers(c, h.orbitSvc.GetOrbiters) }
func (h *orbitHandler) GetOrbiting(c *gin.Context) { listOrbitUsers(c, h.orbitSvc.GetOrbiting) }

func listOrbitUsers(c *gin.Context, find func(context.Context, *dto.GetOrbitUsersRequest) ([]*dto.OrbitUserResponse, error)) {
	var req dto.GetOrbitUsersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		pkg.FailBinding(c, err)
		return
	}
	req.UserID = c.GetString("userID")

	users, err := find(c.Request.Context(), &req)
	if err != nil {
		pkg.FailErr(c, err, errcode.OrbitListFailed)
		return
	}
	pkg.Success(c, 200, users)
}

func (h *orbitHandler) AcceptOrbiter(c *gin.Context) {
	err := h.orbitSvc.Accept(c.Request.Context(), incoming(c))
	if err != nil {
		pkg.FailErr(c, err, errcode.OrbitAcceptFailed)
		return
	}
	c.Status(204)
}

func (h *orbitHandler) RemoveOrbiter(c *gin.Context) {
	if err := h.orbitSvc.Remove(c.Request.Context(), incoming(c)); err != nil {
		pkg.FailErr(c, err, errcode.OrbitRemoveFailed)
		return
	}
	c.Status(204)
}
