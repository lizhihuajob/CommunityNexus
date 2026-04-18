package model

import (
	"time"

	"github.com/google/uuid"
)

type Role struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type User struct {
	ID           uuid.UUID `json:"id" db:"id"`
	Username     string    `json:"username" db:"username"`
	Password     string    `json:"-" db:"password"`
	Name         string    `json:"name" db:"name"`
	Phone        *string   `json:"phone,omitempty" db:"phone"`
	Email        *string   `json:"email,omitempty" db:"email"`
	Avatar       *string   `json:"avatar,omitempty" db:"avatar"`
	Status       string    `json:"status" db:"status"`
	IsSuperAdmin bool      `json:"is_super_admin" db:"is_super_admin"`
	Roles        []string  `json:"roles,omitempty" db:"-"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type Building struct {
	ID          uuid.UUID `json:"id" db:"id"`
	BuildingNo  string    `json:"building_no" db:"building_no"`
	BuildingName string   `json:"building_name" db:"building_name"`
	TotalFloors int       `json:"total_floors" db:"total_floors"`
	TotalUnits  int       `json:"total_units" db:"total_units"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type House struct {
	ID         uuid.UUID `json:"id" db:"id"`
	HouseNo    string    `json:"house_no" db:"house_no"`
	BuildingID uuid.UUID `json:"building_id" db:"building_id"`
	UnitNo     string    `json:"unit_no" db:"unit_no"`
	FloorNo    int       `json:"floor_no" db:"floor_no"`
	RoomNo     string    `json:"room_no" db:"room_no"`
	Area       float64   `json:"area" db:"area"`
	Status     string    `json:"status" db:"status"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

type Owner struct {
	ID         uuid.UUID `json:"id" db:"id"`
	UserID     *uuid.UUID `json:"user_id,omitempty" db:"user_id"`
	HouseID    *uuid.UUID `json:"house_id,omitempty" db:"house_id"`
	Name       string    `json:"name" db:"name"`
	Phone      string    `json:"phone" db:"phone"`
	IDCard     string    `json:"id_card,omitempty" db:"id_card"`
	MoveInDate *time.Time `json:"move_in_date,omitempty" db:"move_in_date"`
	Status     string    `json:"status" db:"status"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

type FamilyMember struct {
	ID           uuid.UUID `json:"id" db:"id"`
	OwnerID      uuid.UUID `json:"owner_id" db:"owner_id"`
	Name         string    `json:"name" db:"name"`
	Relationship string    `json:"relationship" db:"relationship"`
	Phone        string    `json:"phone" db:"phone"`
	IDCard       string    `json:"id_card,omitempty" db:"id_card"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type PropertyFee struct {
	ID            uuid.UUID `json:"id" db:"id"`
	OwnerID       uuid.UUID `json:"owner_id" db:"owner_id"`
	HouseID       uuid.UUID `json:"house_id" db:"house_id"`
	FeeYear       int       `json:"fee_year" db:"fee_year"`
	FeeMonth      int       `json:"fee_month" db:"fee_month"`
	Amount        float64   `json:"amount" db:"amount"`
	PaidAmount    float64   `json:"paid_amount" db:"paid_amount"`
	Status        string    `json:"status" db:"status"`
	DueDate       *time.Time `json:"due_date,omitempty" db:"due_date"`
	PaidDate      *time.Time `json:"paid_date,omitempty" db:"paid_date"`
	PaymentMethod string    `json:"payment_method,omitempty" db:"payment_method"`
	Remark        string    `json:"remark,omitempty" db:"remark"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

type Repair struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	OwnerID       uuid.UUID  `json:"owner_id" db:"owner_id"`
	HouseID       uuid.UUID  `json:"house_id" db:"house_id"`
	Title         string     `json:"title" db:"title"`
	Description   string     `json:"description" db:"description"`
	RepairType    string     `json:"repair_type" db:"repair_type"`
	Priority      string     `json:"priority" db:"priority"`
	Status        string     `json:"status" db:"status"`
	AssigneeID    *uuid.UUID `json:"assignee_id,omitempty" db:"assignee_id"`
	ContactPhone  string     `json:"contact_phone" db:"contact_phone"`
	PreferredTime *time.Time `json:"preferred_time,omitempty" db:"preferred_time"`
	CompletedAt   *time.Time `json:"completed_at,omitempty" db:"completed_at"`
	Rating        *int       `json:"rating,omitempty" db:"rating"`
	Feedback      string     `json:"feedback,omitempty" db:"feedback"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}

type RepairProgress struct {
	ID          uuid.UUID `json:"id" db:"id"`
	RepairID    uuid.UUID `json:"repair_id" db:"repair_id"`
	Status      string    `json:"status" db:"status"`
	Description string    `json:"description" db:"description"`
	OperatorID  *uuid.UUID `json:"operator_id,omitempty" db:"operator_id"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Complaint struct {
	ID          uuid.UUID `json:"id" db:"id"`
	OwnerID     uuid.UUID `json:"owner_id" db:"owner_id"`
	Title       string    `json:"title" db:"title"`
	Content     string    `json:"content" db:"content"`
	Type        string    `json:"type" db:"type"`
	Priority    string    `json:"priority" db:"priority"`
	Status      string    `json:"status" db:"status"`
	AssigneeID  *uuid.UUID `json:"assignee_id,omitempty" db:"assignee_id"`
	Response    string    `json:"response,omitempty" db:"response"`
	RespondedAt *time.Time `json:"responded_at,omitempty" db:"responded_at"`
	Rating      *int       `json:"rating,omitempty" db:"rating"`
	Feedback    string    `json:"feedback,omitempty" db:"feedback"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type Visitor struct {
	ID             uuid.UUID `json:"id" db:"id"`
	OwnerID        uuid.UUID `json:"owner_id" db:"owner_id"`
	HouseID        uuid.UUID `json:"house_id" db:"house_id"`
	VisitorName    string    `json:"visitor_name" db:"visitor_name"`
	VisitorPhone   string    `json:"visitor_phone" db:"visitor_phone"`
	VisitorIDCard  string    `json:"visitor_id_card,omitempty" db:"visitor_id_card"`
	VisitDate      time.Time `json:"visit_date" db:"visit_date"`
	CheckInTime    *time.Time `json:"check_in_time,omitempty" db:"check_in_time"`
	CheckOutTime   *time.Time `json:"check_out_time,omitempty" db:"check_out_time"`
	Purpose        string    `json:"purpose" db:"purpose"`
	VisitorCount   int       `json:"visitor_count" db:"visitor_count"`
	VehicleNo      string    `json:"vehicle_no,omitempty" db:"vehicle_no"`
	Remark         string    `json:"remark,omitempty" db:"remark"`
	Status         string    `json:"status" db:"status"`
	OperatorID     *uuid.UUID `json:"operator_id,omitempty" db:"operator_id"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

type ParkingSpace struct {
	ID         uuid.UUID `json:"id" db:"id"`
	SpaceNo    string    `json:"space_no" db:"space_no"`
	Area       string    `json:"area" db:"area"`
	Type       string    `json:"type" db:"type"`
	Status     string    `json:"status" db:"status"`
	OwnerID    *uuid.UUID `json:"owner_id,omitempty" db:"owner_id"`
	VehicleNo  string    `json:"vehicle_no,omitempty" db:"vehicle_no"`
	StartDate  *time.Time `json:"start_date,omitempty" db:"start_date"`
	EndDate    *time.Time `json:"end_date,omitempty" db:"end_date"`
	MonthlyFee float64   `json:"monthly_fee" db:"monthly_fee"`
	Remark     string    `json:"remark,omitempty" db:"remark"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

type ParkingRecord struct {
	ID             uuid.UUID `json:"id" db:"id"`
	ParkingSpaceID uuid.UUID `json:"parking_space_id" db:"parking_space_id"`
	OwnerID        *uuid.UUID `json:"owner_id,omitempty" db:"owner_id"`
	VehicleNo      string    `json:"vehicle_no" db:"vehicle_no"`
	EntryTime      time.Time `json:"entry_time" db:"entry_time"`
	ExitTime       *time.Time `json:"exit_time,omitempty" db:"exit_time"`
	DurationHours  float64   `json:"duration_hours,omitempty" db:"duration_hours"`
	Fee            float64   `json:"fee,omitempty" db:"fee"`
	Status         string    `json:"status" db:"status"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

type Notice struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Title       string    `json:"title" db:"title"`
	Content     string    `json:"content" db:"content"`
	Type        string    `json:"type" db:"type"`
	Priority    string    `json:"priority" db:"priority"`
	AuthorID    *uuid.UUID `json:"author_id,omitempty" db:"author_id"`
	PublishDate *time.Time `json:"publish_date,omitempty" db:"publish_date"`
	ExpireDate  *time.Time `json:"expire_date,omitempty" db:"expire_date"`
	Status      string    `json:"status" db:"status"`
	ViewCount   int       `json:"view_count" db:"view_count"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type NoticeRead struct {
	ID       uuid.UUID `json:"id" db:"id"`
	NoticeID uuid.UUID `json:"notice_id" db:"notice_id"`
	UserID   uuid.UUID `json:"user_id" db:"user_id"`
	ReadAt   time.Time `json:"read_at" db:"read_at"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type PageResponse struct {
	Total     int64       `json:"total"`
	Page      int         `json:"page"`
	PageSize  int         `json:"page_size"`
	TotalPages int        `json:"total_pages"`
	Data      interface{} `json:"data"`
}
