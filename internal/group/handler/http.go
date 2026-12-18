package handler

import (
	"errors"
	"net/http"

	apperrors "note/internal/errors"
	"note/internal/group"
	"note/internal/middleware"

	"github.com/gin-gonic/gin"
)

type GroupHandler struct {
	service group.Service
}

func NewHTTPHandler(service group.Service) *GroupHandler {
	return &GroupHandler{service: service}
}

// Review 审核 Card.JoinRequestID 对应的申请，审核人只取登录身份。
func (h *GroupHandler) Review(c *gin.Context) {
	uid := c.GetUint(middleware.UserIDKey)
	if uid == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}
	var uri group.ReviewGroupJoinURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "申请 ID 不合法"})
		return
	}
	var req group.ReviewGroupJoinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "decision 必须为 accept 或 reject"})
		return
	}
	err := h.service.Review(c.Request.Context(), uid, uri.JoinRequestID, req.Decision)
	switch {
	case errors.Is(err, apperrors.ErrGroupUnauthenticated):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	case errors.Is(err, apperrors.ErrGroupJoinRequestNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, apperrors.ErrGroupReviewDenied):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, apperrors.ErrGroupReviewConflict), errors.Is(err, apperrors.ErrGroupRequestExpired):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, apperrors.ErrGroupReviewInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "审核申请失败"})
	default:
		c.Status(http.StatusNoContent)
	}
}

func (h *GroupHandler) ListMembers(c *gin.Context) {
	userID := c.GetUint(middleware.UserIDKey)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}
	var uri group.GroupURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "群组 ID 不合法"})
		return
	}

	items, err := h.service.ListMembers(c.Request.Context(), uri.GroupID, userID)
	switch {
	case errors.Is(err, apperrors.ErrGroupUnauthenticated):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请重新登录"})
		return
	case errors.Is(err, apperrors.ErrGroupNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	case errors.Is(err, apperrors.ErrGroupAccessDenied):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询群成员失败"})
		return
	}

	response := make([]group.GroupMemberResponse, 0, len(items))
	for _, item := range items {
		if item.User == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "群成员资料缺失"})
			return
		}
		response = append(response, group.GroupMemberResponse{
			UserSummaryResponse: group.UserSummaryResponse{
				ID: item.User.ID, Username: item.User.Username, Suffix: item.User.Suffix,
				Nickname: item.User.Nickname, Avatar: item.User.Avatar,
			},
			JoinedAt: item.JoinedAt,
		})
	}
	c.JSON(http.StatusOK, response)
}

func (h *GroupHandler) DismissGroup(c *gin.Context) {
	userID := c.GetUint(middleware.UserIDKey)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}
	var uri group.GroupURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "群组 ID 不合法"})
		return
	}

	err := h.service.DismissGroup(c.Request.Context(), uri.GroupID, userID)
	switch {
	case errors.Is(err, apperrors.ErrGroupUnauthenticated):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请重新登录"})
	case errors.Is(err, apperrors.ErrGroupNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, apperrors.ErrGroupAccessDenied), errors.Is(err, apperrors.ErrGroupDismissDenied):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "解散群组失败"})
	default:
		c.Status(http.StatusNoContent)
	}
}

func (h *GroupHandler) CreateGroup(c *gin.Context) {
	// 身份来自认证中间件，不能由请求体指定。

	userID := c.GetUint(middleware.UserIDKey)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "请先登录",
		})
		return
	}

	var req group.CreateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "群名必填，且不能超过80个字符",
		})
		return
	}

	if req.Policy == "" {
		req.Policy = "public"
	}
	item, err := h.service.Create(
		c.Request.Context(),
		userID,
		req.Name,
		req.Policy,
	)

	switch {
	case errors.Is(err, apperrors.ErrGroupNameInvalid), errors.Is(err, apperrors.ErrGroupPolicyInvalid):
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return

	case errors.Is(err, apperrors.ErrGroupUnauthenticated):
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "用户身份无效，请重新登录",
		})
		return

	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "创建群组失败",
		})
		return
	}

	c.JSON(http.StatusCreated, group.GroupResponse{
		ID:        item.ID,
		Name:      item.Name,
		OwnerID:   item.OwnerID,
		Code:      item.Code,
		Policy:    item.Policy,
		CreatedAt: item.CreatedAt,
	})
}

func (h *GroupHandler) MyGroups(c *gin.Context) {
	userID := c.GetUint(middleware.UserIDKey)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "请先登录",
		})
		return
	}
	items, err := h.service.MyGroups(c.Request.Context(), userID)
	switch {
	case errors.Is(err, apperrors.ErrGroupUnauthenticated):
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "请先登录",
		})
		return

	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "查询群组失败",
		})
		return
	}

	result := make([]group.GroupResponse, 0, len(items))
	for _, item := range items {
		result = append(result, group.GroupResponse{
			ID:        item.ID,
			Name:      item.Name,
			OwnerID:   item.OwnerID,
			Code:      item.Code,
			Policy:    item.Policy,
			CreatedAt: item.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, result)
}

func (h *GroupHandler) JoinGroup(c *gin.Context) {
	userID := c.GetUint(middleware.UserIDKey)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}

	var req group.JoinGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供群号"})
		return
	}

	pending, err := h.service.JoinGroup(
		c.Request.Context(),
		userID,
		req.Code,
	)

	switch {
	case errors.Is(err, apperrors.ErrGroupUnauthenticated):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请重新登录"})

	case errors.Is(err, apperrors.ErrGroupCodeFormat):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

	case errors.Is(err, apperrors.ErrGroupNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})

	case errors.Is(err, apperrors.ErrGroupJoinForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})

	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "加入群组失败"})

	default:
		//需要审核才发
		if pending != nil {
			c.JSON(http.StatusAccepted, pending)
			return
		}

		//pending是nil，说明已经join了
		c.JSON(http.StatusOK, gin.H{
			"status": "joined",
		})
	}
}

func (h *GroupHandler) QuitGroup(c *gin.Context) {
	userID := c.GetUint(middleware.UserIDKey)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}

	var uri group.GroupURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "群组 ID 不合法"})
		return
	}

	var req group.QuitGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求格式错误，target 必须是正整数",
		})
		return
	}

	err := h.service.QuitGroup(
		c.Request.Context(),
		uri.GroupID,
		userID,
		req.Target,
	)

	switch {
	case errors.Is(err, apperrors.ErrGroupUnauthenticated):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请重新登录"})

	case errors.Is(err, apperrors.ErrGroupNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})

	case errors.Is(err, apperrors.ErrGroupAccessDenied):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, apperrors.ErrGroupQuitConflict):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})

	case errors.Is(err, apperrors.ErrGroupTransferTargetInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "退出群组失败"})

	default:
		c.Status(http.StatusNoContent)
	}
}

func (h *GroupHandler) Lookup(c *gin.Context) {
	item, err := h.service.Lookup(c.Request.Context(), c.GetUint(middleware.UserIDKey), c.Query("code"))
	switch {
	case errors.Is(err, apperrors.ErrGroupUnauthenticated):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	case errors.Is(err, apperrors.ErrGroupCodeFormat):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, apperrors.ErrGroupNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询群组失败"})
	default:
		c.JSON(http.StatusOK, gin.H{"name": item.Name, "code": item.Code, "policy": item.Policy, "member_count": item.MemberCount, "owner_avatar": item.Owner.Avatar, "owner_name": item.Owner.Nickname})
	}
}
