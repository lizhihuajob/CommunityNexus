package handler

import (
	"net/http"
	"time"

	"community-nexus/internal/model"
	"community-nexus/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CommunityHandler struct {
	communityRepo repository.CommunityRepository
}

func NewCommunityHandler(communityRepo repository.CommunityRepository) *CommunityHandler {
	return &CommunityHandler{communityRepo: communityRepo}
}

func (h *CommunityHandler) GetAllOwners(c *gin.Context) {
	owners, err := h.communityRepo.FindAllOwners(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if owners == nil {
		owners = []model.Owner{}
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": owners})
}

func (h *CommunityHandler) CreateOwner(c *gin.Context) {
	var req struct {
		Name       string `json:"name" binding:"required"`
		Phone      string `json:"phone" binding:"required"`
		IDCard     string `json:"id_card"`
		HouseID    string `json:"house_id"`
		MoveInDate string `json:"move_in_date"`
		Status     string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	owner := &model.Owner{
		ID:     uuid.New(),
		Name:   req.Name,
		Phone:  req.Phone,
		IDCard: req.IDCard,
		Status: "active",
	}
	if req.HouseID != "" {
		hid, err := uuid.Parse(req.HouseID)
		if err == nil {
			owner.HouseID = &hid
		}
	}
	if req.MoveInDate != "" {
		t, err := time.Parse("2006-01-02", req.MoveInDate)
		if err == nil {
			owner.MoveInDate = &t
		}
	}
	if req.Status != "" {
		owner.Status = req.Status
	}
	if err := h.communityRepo.CreateOwner(c.Request.Context(), owner); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"code": 201, "message": "创建成功", "data": owner})
}

func (h *CommunityHandler) UpdateOwner(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}
	owner, err := h.communityRepo.FindOwnerByID(c.Request.Context(), id)
	if err != nil || owner == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "业主不存在"})
		return
	}
	var req struct {
		Name       string `json:"name"`
		Phone      string `json:"phone"`
		IDCard     string `json:"id_card"`
		HouseID    string `json:"house_id"`
		MoveInDate string `json:"move_in_date"`
		Status     string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	if req.Name != "" {
		owner.Name = req.Name
	}
	if req.Phone != "" {
		owner.Phone = req.Phone
	}
	if req.IDCard != "" {
		owner.IDCard = req.IDCard
	}
	if req.HouseID != "" {
		hid, e := uuid.Parse(req.HouseID)
		if e == nil {
			owner.HouseID = &hid
		}
	}
	if req.MoveInDate != "" {
		t, e := time.Parse("2006-01-02", req.MoveInDate)
		if e == nil {
			owner.MoveInDate = &t
		}
	}
	if req.Status != "" {
		owner.Status = req.Status
	}
	if err := h.communityRepo.UpdateOwner(c.Request.Context(), owner); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": owner})
}

func (h *CommunityHandler) DeleteOwner(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}
	if err := h.communityRepo.DeleteOwner(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

func (h *CommunityHandler) GetAllPropertyFees(c *gin.Context) {
	fees, err := h.communityRepo.FindAllPropertyFees(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if fees == nil {
		fees = []model.PropertyFee{}
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": fees})
}

func (h *CommunityHandler) CreatePropertyFee(c *gin.Context) {
	var req struct {
		OwnerID    string  `json:"owner_id" binding:"required"`
		HouseID    string  `json:"house_id" binding:"required"`
		FeeYear    int     `json:"fee_year" binding:"required"`
		FeeMonth   int     `json:"fee_month" binding:"required"`
		Amount     float64 `json:"amount" binding:"required"`
		DueDate    string  `json:"due_date"`
		Remark     string  `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	ownerID, _ := uuid.Parse(req.OwnerID)
	houseID, _ := uuid.Parse(req.HouseID)
	fee := &model.PropertyFee{
		ID:        uuid.New(),
		OwnerID:   ownerID,
		HouseID:   houseID,
		FeeYear:   req.FeeYear,
		FeeMonth:  req.FeeMonth,
		Amount:    req.Amount,
		Status:    "unpaid",
		Remark:    req.Remark,
	}
	if req.DueDate != "" {
		t, e := time.Parse("2006-01-02", req.DueDate)
		if e == nil {
			fee.DueDate = &t
		}
	}
	if err := h.communityRepo.CreatePropertyFee(c.Request.Context(), fee); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"code": 201, "message": "创建成功", "data": fee})
}

func (h *CommunityHandler) UpdatePropertyFee(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}
	fee, err := h.communityRepo.FindPropertyFeeByID(c.Request.Context(), id)
	if err != nil || fee == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在"})
		return
	}
	var req struct {
		PaidAmount  float64 `json:"paid_amount"`
		Status      string  `json:"status"`
		PaymentMethod string `json:"payment_method"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	if req.PaidAmount > 0 {
		fee.PaidAmount = req.PaidAmount
	}
	if req.Status != "" {
		fee.Status = req.Status
	}
	if req.PaymentMethod != "" {
		fee.PaymentMethod = req.PaymentMethod
	}
	if fee.Status == "paid" {
		now := time.Now()
		fee.PaidDate = &now
	}
	if err := h.communityRepo.UpdatePropertyFee(c.Request.Context(), fee); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": fee})
}

func (h *CommunityHandler) DeletePropertyFee(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}
	if err := h.communityRepo.DeletePropertyFee(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

func (h *CommunityHandler) GetAllRepairs(c *gin.Context) {
	repairs, err := h.communityRepo.FindAllRepairs(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if repairs == nil {
		repairs = []model.Repair{}
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": repairs})
}

func (h *CommunityHandler) CreateRepair(c *gin.Context) {
	var req struct {
		OwnerID      string `json:"owner_id" binding:"required"`
		HouseID      string `json:"house_id" binding:"required"`
		Title        string `json:"title" binding:"required"`
		Description  string `json:"description" binding:"required"`
		RepairType   string `json:"repair_type"`
		Priority     string `json:"priority"`
		ContactPhone string `json:"contact_phone"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	ownerID, _ := uuid.Parse(req.OwnerID)
	houseID, _ := uuid.Parse(req.HouseID)
	priority := req.Priority
	if priority == "" {
		priority = "normal"
	}
	repairType := req.RepairType
	if repairType == "" {
		repairType = "other"
	}
	repair := &model.Repair{
		ID:           uuid.New(),
		OwnerID:      ownerID,
		HouseID:      houseID,
		Title:        req.Title,
		Description:  req.Description,
		RepairType:   repairType,
		Priority:     priority,
		Status:       "pending",
		ContactPhone: req.ContactPhone,
	}
	if err := h.communityRepo.CreateRepair(c.Request.Context(), repair); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"code": 201, "message": "创建成功", "data": repair})
}

func (h *CommunityHandler) UpdateRepair(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}
	repair, err := h.communityRepo.FindRepairByID(c.Request.Context(), id)
	if err != nil || repair == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在"})
		return
	}
	var req struct {
		Status     string `json:"status"`
		AssigneeID string `json:"assignee_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	if req.Status != "" {
		repair.Status = req.Status
	}
	if req.AssigneeID != "" {
		aid, e := uuid.Parse(req.AssigneeID)
		if e == nil {
			repair.AssigneeID = &aid
		}
	}
	if repair.Status == "completed" {
		now := time.Now()
		repair.CompletedAt = &now
	}
	if err := h.communityRepo.UpdateRepair(c.Request.Context(), repair); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": repair})
}

func (h *CommunityHandler) DeleteRepair(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}
	if err := h.communityRepo.DeleteRepair(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

func (h *CommunityHandler) GetAllComplaints(c *gin.Context) {
	complaints, err := h.communityRepo.FindAllComplaints(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if complaints == nil {
		complaints = []model.Complaint{}
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": complaints})
}

func (h *CommunityHandler) CreateComplaint(c *gin.Context) {
	var req struct {
		OwnerID  string `json:"owner_id" binding:"required"`
		Title    string `json:"title" binding:"required"`
		Content  string `json:"content" binding:"required"`
		Type     string `json:"type" binding:"required"`
		Priority string `json:"priority"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	ownerID, _ := uuid.Parse(req.OwnerID)
	priority := req.Priority
	if priority == "" {
		priority = "normal"
	}
	complaint := &model.Complaint{
		ID:       uuid.New(),
		OwnerID:  ownerID,
		Title:    req.Title,
		Content:  req.Content,
		Type:     req.Type,
		Priority: priority,
		Status:   "pending",
	}
	if err := h.communityRepo.CreateComplaint(c.Request.Context(), complaint); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"code": 201, "message": "创建成功", "data": complaint})
}

func (h *CommunityHandler) UpdateComplaint(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}
	complaint, err := h.communityRepo.FindComplaintByID(c.Request.Context(), id)
	if err != nil || complaint == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在"})
		return
	}
	var req struct {
		Status   string `json:"status"`
		Response string `json:"response"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	if req.Status != "" {
		complaint.Status = req.Status
	}
	if req.Response != "" {
		complaint.Response = req.Response
		now := time.Now()
		complaint.RespondedAt = &now
	}
	if err := h.communityRepo.UpdateComplaint(c.Request.Context(), complaint); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": complaint})
}

func (h *CommunityHandler) DeleteComplaint(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}
	if err := h.communityRepo.DeleteComplaint(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

func (h *CommunityHandler) GetAllVisitors(c *gin.Context) {
	visitors, err := h.communityRepo.FindAllVisitors(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if visitors == nil {
		visitors = []model.Visitor{}
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": visitors})
}

func (h *CommunityHandler) CreateVisitor(c *gin.Context) {
	var req struct {
		OwnerID      string `json:"owner_id" binding:"required"`
		HouseID      string `json:"house_id" binding:"required"`
		VisitorName  string `json:"visitor_name" binding:"required"`
		VisitorPhone string `json:"visitor_phone"`
		VisitorIDCard string `json:"visitor_id_card"`
		VisitDate    string `json:"visit_date" binding:"required"`
		Purpose      string `json:"purpose"`
		VisitorCount int    `json:"visitor_count"`
		VehicleNo    string `json:"vehicle_no"`
		Remark       string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	ownerID, _ := uuid.Parse(req.OwnerID)
	houseID, _ := uuid.Parse(req.HouseID)
	visitDate, _ := time.Parse("2006-01-02", req.VisitDate)
	count := req.VisitorCount
	if count <= 0 {
		count = 1
	}
	var uid *uuid.UUID
	if operatorID, exists := c.Get("user_id"); exists {
		if id, ok := operatorID.(uuid.UUID); ok {
			uid = &id
		}
	}
	visitor := &model.Visitor{
		ID:             uuid.New(),
		OwnerID:        ownerID,
		HouseID:        houseID,
		VisitorName:    req.VisitorName,
		VisitorPhone:   req.VisitorPhone,
		VisitorIDCard:  req.VisitorIDCard,
		VisitDate:      visitDate,
		Purpose:        req.Purpose,
		VisitorCount:   count,
		VehicleNo:      req.VehicleNo,
		Remark:         req.Remark,
		Status:         "pending",
		OperatorID:     uid,
	}
	if err := h.communityRepo.CreateVisitor(c.Request.Context(), visitor); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"code": 201, "message": "创建成功", "data": visitor})
}

func (h *CommunityHandler) UpdateVisitor(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}
	visitor, err := h.communityRepo.FindVisitorByID(c.Request.Context(), id)
	if err != nil || visitor == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在"})
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	if req.Status != "" {
		visitor.Status = req.Status
		now := time.Now()
		if req.Status == "checked_in" {
			visitor.CheckInTime = &now
		} else if req.Status == "checked_out" {
			visitor.CheckOutTime = &now
		}
	}
	if err := h.communityRepo.UpdateVisitor(c.Request.Context(), visitor); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": visitor})
}

func (h *CommunityHandler) DeleteVisitor(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}
	if err := h.communityRepo.DeleteVisitor(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

func (h *CommunityHandler) GetAllParkingSpaces(c *gin.Context) {
	spaces, err := h.communityRepo.FindAllParkingSpaces(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if spaces == nil {
		spaces = []model.ParkingSpace{}
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": spaces})
}

func (h *CommunityHandler) CreateParkingSpace(c *gin.Context) {
	var req struct {
		SpaceNo    string  `json:"space_no" binding:"required"`
		Area       string  `json:"area"`
		Type       string  `json:"type"`
		Status     string  `json:"status"`
		OwnerID    string  `json:"owner_id"`
		VehicleNo  string  `json:"vehicle_no"`
		MonthlyFee float64 `json:"monthly_fee"`
		Remark     string  `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	spaceType := req.Type
	if spaceType == "" {
		spaceType = "indoor"
	}
	status := req.Status
	if status == "" {
		status = "available"
	}
	space := &model.ParkingSpace{
		ID:         uuid.New(),
		SpaceNo:    req.SpaceNo,
		Area:       req.Area,
		Type:       spaceType,
		Status:     status,
		VehicleNo:  req.VehicleNo,
		MonthlyFee: req.MonthlyFee,
		Remark:     req.Remark,
	}
	if req.OwnerID != "" {
		oid, e := uuid.Parse(req.OwnerID)
		if e == nil {
			space.OwnerID = &oid
		}
	}
	if err := h.communityRepo.CreateParkingSpace(c.Request.Context(), space); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"code": 201, "message": "创建成功", "data": space})
}

func (h *CommunityHandler) UpdateParkingSpace(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}
	space, err := h.communityRepo.FindParkingSpaceByID(c.Request.Context(), id)
	if err != nil || space == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在"})
		return
	}
	var req struct {
		Status    string `json:"status"`
		OwnerID   string `json:"owner_id"`
		VehicleNo string `json:"vehicle_no"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	if req.Status != "" {
		space.Status = req.Status
	}
	if req.OwnerID != "" {
		oid, e := uuid.Parse(req.OwnerID)
		if e == nil {
			space.OwnerID = &oid
		}
	}
	if req.VehicleNo != "" {
		space.VehicleNo = req.VehicleNo
	}
	if err := h.communityRepo.UpdateParkingSpace(c.Request.Context(), space); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": space})
}

func (h *CommunityHandler) DeleteParkingSpace(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}
	if err := h.communityRepo.DeleteParkingSpace(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

func (h *CommunityHandler) GetAllNotices(c *gin.Context) {
	notices, err := h.communityRepo.FindAllNotices(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if notices == nil {
		notices = []model.Notice{}
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": notices})
}

func (h *CommunityHandler) CreateNotice(c *gin.Context) {
	var req struct {
		Title       string `json:"title" binding:"required"`
		Content     string `json:"content" binding:"required"`
		Type        string `json:"type"`
		Priority    string `json:"priority"`
		PublishDate string `json:"publish_date"`
		ExpireDate  string `json:"expire_date"`
		Status      string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	noticeType := req.Type
	if noticeType == "" {
		noticeType = "notice"
	}
	priority := req.Priority
	if priority == "" {
		priority = "normal"
	}
	status := req.Status
	if status == "" {
		status = "draft"
	}
	var authorUID *uuid.UUID
	if aid, exists := c.Get("user_id"); exists {
		if id, ok := aid.(uuid.UUID); ok {
			authorUID = &id
		}
	}
	notice := &model.Notice{
		ID:       uuid.New(),
		Title:    req.Title,
		Content:  req.Content,
		Type:     noticeType,
		Priority: priority,
		AuthorID: authorUID,
		Status:   status,
	}
	if req.PublishDate != "" {
		t, e := time.Parse("2006-01-02", req.PublishDate)
		if e == nil {
			notice.PublishDate = &t
		}
	}
	if req.ExpireDate != "" {
		t, e := time.Parse("2006-01-02", req.ExpireDate)
		if e == nil {
			notice.ExpireDate = &t
		}
	}
	if err := h.communityRepo.CreateNotice(c.Request.Context(), notice); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"code": 201, "message": "创建成功", "data": notice})
}

func (h *CommunityHandler) UpdateNotice(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}
	notice, err := h.communityRepo.FindNoticeByID(c.Request.Context(), id)
	if err != nil || notice == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在"})
		return
	}
	var req struct {
		Title    string `json:"title"`
		Content  string `json:"content"`
		Type     string `json:"type"`
		Priority string `json:"priority"`
		Status   string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	if req.Title != "" {
		notice.Title = req.Title
	}
	if req.Content != "" {
		notice.Content = req.Content
	}
	if req.Type != "" {
		notice.Type = req.Type
	}
	if req.Priority != "" {
		notice.Priority = req.Priority
	}
	if req.Status != "" {
		notice.Status = req.Status
	}
	if err := h.communityRepo.UpdateNotice(c.Request.Context(), notice); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": notice})
}

func (h *CommunityHandler) DeleteNotice(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}
	if err := h.communityRepo.DeleteNotice(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

func (h *CommunityHandler) GetAllBuildings(c *gin.Context) {
	buildings, err := h.communityRepo.FindAllBuildings(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if buildings == nil {
		buildings = []model.Building{}
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": buildings})
}

func (h *CommunityHandler) GetAllHouses(c *gin.Context) {
	houses, err := h.communityRepo.FindAllHouses(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if houses == nil {
		houses = []model.House{}
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": houses})
}
