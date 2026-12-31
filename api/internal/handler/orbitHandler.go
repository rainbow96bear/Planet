package handler

import (
	"errors"
	"planet/internal/dto"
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
	res, err := h.orbitSvc.Enter(outgoing(c))
	switch {
	case errors.Is(err, service.ErrSelfOrbit):
		pkg.Fail(c, 400, err.Error())
	case errors.Is(err, service.ErrUserBlocked):
		pkg.Fail(c, 409, err.Error())
	case errors.Is(err, service.ErrUserNotFound), errors.Is(err, service.ErrUserUnavailable):
		pkg.Fail(c, 404, err.Error())
	case err != nil:
		pkg.Fail(c, 500, "Orbit에 실패했습니다")
	default:
		pkg.Success(c, 200, res)
	}
}

func (h *orbitHandler) Leave(c *gin.Context) {
	if err := h.orbitSvc.Remove(outgoing(c)); err != nil {
		pkg.Fail(c, 500, "Orbit 해제에 실패했습니다")
		return
	}
	pkg.Success(c, 200, dto.OrbitStatusResponse{OrbitStatus: model.OrbitStatusNone})
}

func (h *orbitHandler) GetOrbiters(c *gin.Context) { listOrbitUsers(c, h.orbitSvc.GetOrbiters) }
func (h *orbitHandler) GetOrbiting(c *gin.Context) { listOrbitUsers(c, h.orbitSvc.GetOrbiting) }

func listOrbitUsers(c *gin.Context, find func(*dto.GetOrbitUsersRequest) ([]*dto.OrbitUserResponse, error)) {
	var req dto.GetOrbitUsersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		pkg.Fail(c, 400, err.Error())
		return
	}
	req.UserID = c.GetString("userID")

	users, err := find(&req)
	if err != nil {
		pkg.Fail(c, 500, "목록을 불러오지 못했습니다")
		return
	}
	pkg.Success(c, 200, users)
}

func (h *orbitHandler) AcceptOrbiter(c *gin.Context) {
	err := h.orbitSvc.Accept(incoming(c))
	if errors.Is(err, service.ErrOrbitRequestNotFound) {
		pkg.Fail(c, 404, err.Error())
		return
	}
	if err != nil {
		pkg.Fail(c, 500, "요청 수락에 실패했습니다")
		return
	}
	c.Status(204)
}

func (h *orbitHandler) RemoveOrbiter(c *gin.Context) {
	if err := h.orbitSvc.Remove(incoming(c)); err != nil {
		pkg.Fail(c, 500, "처리에 실패했습니다")
		return
	}
	c.Status(204)
}
