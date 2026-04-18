package repository

import (
	"context"

	"community-nexus/internal/model"
	"community-nexus/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type CommunityRepository interface {
	FindAllOwners(ctx context.Context) ([]model.Owner, error)
	FindOwnerByID(ctx context.Context, id uuid.UUID) (*model.Owner, error)
	CreateOwner(ctx context.Context, owner *model.Owner) error
	UpdateOwner(ctx context.Context, owner *model.Owner) error
	DeleteOwner(ctx context.Context, id uuid.UUID) error

	FindAllPropertyFees(ctx context.Context) ([]model.PropertyFee, error)
	FindPropertyFeeByID(ctx context.Context, id uuid.UUID) (*model.PropertyFee, error)
	CreatePropertyFee(ctx context.Context, fee *model.PropertyFee) error
	UpdatePropertyFee(ctx context.Context, fee *model.PropertyFee) error
	DeletePropertyFee(ctx context.Context, id uuid.UUID) error

	FindAllRepairs(ctx context.Context) ([]model.Repair, error)
	FindRepairByID(ctx context.Context, id uuid.UUID) (*model.Repair, error)
	CreateRepair(ctx context.Context, repair *model.Repair) error
	UpdateRepair(ctx context.Context, repair *model.Repair) error
	DeleteRepair(ctx context.Context, id uuid.UUID) error

	FindAllComplaints(ctx context.Context) ([]model.Complaint, error)
	FindComplaintByID(ctx context.Context, id uuid.UUID) (*model.Complaint, error)
	CreateComplaint(ctx context.Context, complaint *model.Complaint) error
	UpdateComplaint(ctx context.Context, complaint *model.Complaint) error
	DeleteComplaint(ctx context.Context, id uuid.UUID) error

	FindAllVisitors(ctx context.Context) ([]model.Visitor, error)
	FindVisitorByID(ctx context.Context, id uuid.UUID) (*model.Visitor, error)
	CreateVisitor(ctx context.Context, visitor *model.Visitor) error
	UpdateVisitor(ctx context.Context, visitor *model.Visitor) error
	DeleteVisitor(ctx context.Context, id uuid.UUID) error

	FindAllParkingSpaces(ctx context.Context) ([]model.ParkingSpace, error)
	FindParkingSpaceByID(ctx context.Context, id uuid.UUID) (*model.ParkingSpace, error)
	CreateParkingSpace(ctx context.Context, space *model.ParkingSpace) error
	UpdateParkingSpace(ctx context.Context, space *model.ParkingSpace) error
	DeleteParkingSpace(ctx context.Context, id uuid.UUID) error

	FindAllNotices(ctx context.Context) ([]model.Notice, error)
	FindNoticeByID(ctx context.Context, id uuid.UUID) (*model.Notice, error)
	CreateNotice(ctx context.Context, notice *model.Notice) error
	UpdateNotice(ctx context.Context, notice *model.Notice) error
	DeleteNotice(ctx context.Context, id uuid.UUID) error

	FindAllBuildings(ctx context.Context) ([]model.Building, error)
	FindAllHouses(ctx context.Context) ([]model.House, error)
}

type communityRepository struct{}

func NewCommunityRepository() CommunityRepository {
	return &communityRepository{}
}

func (r *communityRepository) FindAllOwners(ctx context.Context) ([]model.Owner, error) {
	query := `SELECT id, user_id, house_id, name, phone, id_card, move_in_date, status, created_at, updated_at FROM owners ORDER BY created_at DESC`
	rows, err := database.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var owners []model.Owner
	for rows.Next() {
		var o model.Owner
		if err := rows.Scan(&o.ID, &o.UserID, &o.HouseID, &o.Name, &o.Phone, &o.IDCard, &o.MoveInDate, &o.Status, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		owners = append(owners, o)
	}
	return owners, nil
}

func (r *communityRepository) FindOwnerByID(ctx context.Context, id uuid.UUID) (*model.Owner, error) {
	query := `SELECT id, user_id, house_id, name, phone, id_card, move_in_date, status, created_at, updated_at FROM owners WHERE id = $1`
	var o model.Owner
	err := database.DB.QueryRow(ctx, query, id).Scan(&o.ID, &o.UserID, &o.HouseID, &o.Name, &o.Phone, &o.IDCard, &o.MoveInDate, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &o, nil
}

func (r *communityRepository) CreateOwner(ctx context.Context, owner *model.Owner) error {
	query := `INSERT INTO owners (id, user_id, house_id, name, phone, id_card, move_in_date, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING created_at, updated_at`
	return database.DB.QueryRow(ctx, query, owner.ID, owner.UserID, owner.HouseID, owner.Name, owner.Phone, owner.IDCard, owner.MoveInDate, owner.Status).Scan(&owner.CreatedAt, &owner.UpdatedAt)
}

func (r *communityRepository) UpdateOwner(ctx context.Context, owner *model.Owner) error {
	query := `UPDATE owners SET user_id=$2, house_id=$3, name=$4, phone=$5, id_card=$6, move_in_date=$7, status=$8, updated_at=CURRENT_TIMESTAMP WHERE id=$1`
	_, err := database.DB.Exec(ctx, query, owner.ID, owner.UserID, owner.HouseID, owner.Name, owner.Phone, owner.IDCard, owner.MoveInDate, owner.Status)
	return err
}

func (r *communityRepository) DeleteOwner(ctx context.Context, id uuid.UUID) error {
	_, err := database.DB.Exec(ctx, `DELETE FROM owners WHERE id=$1`, id)
	return err
}

func (r *communityRepository) FindAllPropertyFees(ctx context.Context) ([]model.PropertyFee, error) {
	query := `SELECT id, owner_id, house_id, fee_year, fee_month, amount, paid_amount, status, due_date, paid_date, payment_method, remark, created_at, updated_at FROM property_fees ORDER BY created_at DESC`
	rows, err := database.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var fees []model.PropertyFee
	for rows.Next() {
		var f model.PropertyFee
		if err := rows.Scan(&f.ID, &f.OwnerID, &f.HouseID, &f.FeeYear, &f.FeeMonth, &f.Amount, &f.PaidAmount, &f.Status, &f.DueDate, &f.PaidDate, &f.PaymentMethod, &f.Remark, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		fees = append(fees, f)
	}
	return fees, nil
}

func (r *communityRepository) FindPropertyFeeByID(ctx context.Context, id uuid.UUID) (*model.PropertyFee, error) {
	query := `SELECT id, owner_id, house_id, fee_year, fee_month, amount, paid_amount, status, due_date, paid_date, payment_method, remark, created_at, updated_at FROM property_fees WHERE id=$1`
	var f model.PropertyFee
	err := database.DB.QueryRow(ctx, query, id).Scan(&f.ID, &f.OwnerID, &f.HouseID, &f.FeeYear, &f.FeeMonth, &f.Amount, &f.PaidAmount, &f.Status, &f.DueDate, &f.PaidDate, &f.PaymentMethod, &f.Remark, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &f, nil
}

func (r *communityRepository) CreatePropertyFee(ctx context.Context, fee *model.PropertyFee) error {
	query := `INSERT INTO property_fees (id, owner_id, house_id, fee_year, fee_month, amount, paid_amount, status, due_date, paid_date, payment_method, remark) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING created_at, updated_at`
	return database.DB.QueryRow(ctx, query, fee.ID, fee.OwnerID, fee.HouseID, fee.FeeYear, fee.FeeMonth, fee.Amount, fee.PaidAmount, fee.Status, fee.DueDate, fee.PaidDate, fee.PaymentMethod, fee.Remark).Scan(&fee.CreatedAt, &fee.UpdatedAt)
}

func (r *communityRepository) UpdatePropertyFee(ctx context.Context, fee *model.PropertyFee) error {
	query := `UPDATE property_fees SET owner_id=$2, house_id=$3, fee_year=$4, fee_month=$5, amount=$6, paid_amount=$7, status=$8, due_date=$9, paid_date=$10, payment_method=$11, remark=$12, updated_at=CURRENT_TIMESTAMP WHERE id=$1`
	_, err := database.DB.Exec(ctx, query, fee.ID, fee.OwnerID, fee.HouseID, fee.FeeYear, fee.FeeMonth, fee.Amount, fee.PaidAmount, fee.Status, fee.DueDate, fee.PaidDate, fee.PaymentMethod, fee.Remark)
	return err
}

func (r *communityRepository) DeletePropertyFee(ctx context.Context, id uuid.UUID) error {
	_, err := database.DB.Exec(ctx, `DELETE FROM property_fees WHERE id=$1`, id)
	return err
}

func (r *communityRepository) FindAllRepairs(ctx context.Context) ([]model.Repair, error) {
	query := `SELECT id, owner_id, house_id, title, description, repair_type, priority, status, assignee_id, contact_phone, preferred_time, completed_at, rating, feedback, created_at, updated_at FROM repairs ORDER BY created_at DESC`
	rows, err := database.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var repairs []model.Repair
	for rows.Next() {
		var rp model.Repair
		if err := rows.Scan(&rp.ID, &rp.OwnerID, &rp.HouseID, &rp.Title, &rp.Description, &rp.RepairType, &rp.Priority, &rp.Status, &rp.AssigneeID, &rp.ContactPhone, &rp.PreferredTime, &rp.CompletedAt, &rp.Rating, &rp.Feedback, &rp.CreatedAt, &rp.UpdatedAt); err != nil {
			return nil, err
		}
		repairs = append(repairs, rp)
	}
	return repairs, nil
}

func (r *communityRepository) FindRepairByID(ctx context.Context, id uuid.UUID) (*model.Repair, error) {
	query := `SELECT id, owner_id, house_id, title, description, repair_type, priority, status, assignee_id, contact_phone, preferred_time, completed_at, rating, feedback, created_at, updated_at FROM repairs WHERE id=$1`
	var rp model.Repair
	err := database.DB.QueryRow(ctx, query, id).Scan(&rp.ID, &rp.OwnerID, &rp.HouseID, &rp.Title, &rp.Description, &rp.RepairType, &rp.Priority, &rp.Status, &rp.AssigneeID, &rp.ContactPhone, &rp.PreferredTime, &rp.CompletedAt, &rp.Rating, &rp.Feedback, &rp.CreatedAt, &rp.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &rp, nil
}

func (r *communityRepository) CreateRepair(ctx context.Context, repair *model.Repair) error {
	query := `INSERT INTO repairs (id, owner_id, house_id, title, description, repair_type, priority, status, assignee_id, contact_phone, preferred_time) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING created_at, updated_at`
	return database.DB.QueryRow(ctx, query, repair.ID, repair.OwnerID, repair.HouseID, repair.Title, repair.Description, repair.RepairType, repair.Priority, repair.Status, repair.AssigneeID, repair.ContactPhone, repair.PreferredTime).Scan(&repair.CreatedAt, &repair.UpdatedAt)
}

func (r *communityRepository) UpdateRepair(ctx context.Context, repair *model.Repair) error {
	query := `UPDATE repairs SET owner_id=$2, house_id=$3, title=$4, description=$5, repair_type=$6, priority=$7, status=$8, assignee_id=$9, contact_phone=$10, preferred_time=$11, completed_at=$12, rating=$13, feedback=$14, updated_at=CURRENT_TIMESTAMP WHERE id=$1`
	_, err := database.DB.Exec(ctx, query, repair.ID, repair.OwnerID, repair.HouseID, repair.Title, repair.Description, repair.RepairType, repair.Priority, repair.Status, repair.AssigneeID, repair.ContactPhone, repair.PreferredTime, repair.CompletedAt, repair.Rating, repair.Feedback)
	return err
}

func (r *communityRepository) DeleteRepair(ctx context.Context, id uuid.UUID) error {
	_, err := database.DB.Exec(ctx, `DELETE FROM repairs WHERE id=$1`, id)
	return err
}

func (r *communityRepository) FindAllComplaints(ctx context.Context) ([]model.Complaint, error) {
	query := `SELECT id, owner_id, title, content, type, priority, status, assignee_id, response, responded_at, rating, feedback, created_at, updated_at FROM complaints ORDER BY created_at DESC`
	rows, err := database.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var complaints []model.Complaint
	for rows.Next() {
		var c model.Complaint
		if err := rows.Scan(&c.ID, &c.OwnerID, &c.Title, &c.Content, &c.Type, &c.Priority, &c.Status, &c.AssigneeID, &c.Response, &c.RespondedAt, &c.Rating, &c.Feedback, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		complaints = append(complaints, c)
	}
	return complaints, nil
}

func (r *communityRepository) FindComplaintByID(ctx context.Context, id uuid.UUID) (*model.Complaint, error) {
	query := `SELECT id, owner_id, title, content, type, priority, status, assignee_id, response, responded_at, rating, feedback, created_at, updated_at FROM complaints WHERE id=$1`
	var c model.Complaint
	err := database.DB.QueryRow(ctx, query, id).Scan(&c.ID, &c.OwnerID, &c.Title, &c.Content, &c.Type, &c.Priority, &c.Status, &c.AssigneeID, &c.Response, &c.RespondedAt, &c.Rating, &c.Feedback, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *communityRepository) CreateComplaint(ctx context.Context, complaint *model.Complaint) error {
	query := `INSERT INTO complaints (id, owner_id, title, content, type, priority, status, assignee_id, response) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING created_at, updated_at`
	return database.DB.QueryRow(ctx, query, complaint.ID, complaint.OwnerID, complaint.Title, complaint.Content, complaint.Type, complaint.Priority, complaint.Status, complaint.AssigneeID, complaint.Response).Scan(&complaint.CreatedAt, &complaint.UpdatedAt)
}

func (r *communityRepository) UpdateComplaint(ctx context.Context, complaint *model.Complaint) error {
	query := `UPDATE complaints SET owner_id=$2, title=$3, content=$4, type=$5, priority=$6, status=$7, assignee_id=$8, response=$9, responded_at=$10, rating=$11, feedback=$12, updated_at=CURRENT_TIMESTAMP WHERE id=$1`
	_, err := database.DB.Exec(ctx, query, complaint.ID, complaint.OwnerID, complaint.Title, complaint.Content, complaint.Type, complaint.Priority, complaint.Status, complaint.AssigneeID, complaint.Response, complaint.RespondedAt, complaint.Rating, complaint.Feedback)
	return err
}

func (r *communityRepository) DeleteComplaint(ctx context.Context, id uuid.UUID) error {
	_, err := database.DB.Exec(ctx, `DELETE FROM complaints WHERE id=$1`, id)
	return err
}

func (r *communityRepository) FindAllVisitors(ctx context.Context) ([]model.Visitor, error) {
	query := `SELECT id, owner_id, house_id, visitor_name, visitor_phone, visitor_id_card, visit_date, check_in_time, check_out_time, purpose, visitor_count, vehicle_no, remark, status, operator_id, created_at, updated_at FROM visitors ORDER BY created_at DESC`
	rows, err := database.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var visitors []model.Visitor
	for rows.Next() {
		var v model.Visitor
		if err := rows.Scan(&v.ID, &v.OwnerID, &v.HouseID, &v.VisitorName, &v.VisitorPhone, &v.VisitorIDCard, &v.VisitDate, &v.CheckInTime, &v.CheckOutTime, &v.Purpose, &v.VisitorCount, &v.VehicleNo, &v.Remark, &v.Status, &v.OperatorID, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		visitors = append(visitors, v)
	}
	return visitors, nil
}

func (r *communityRepository) FindVisitorByID(ctx context.Context, id uuid.UUID) (*model.Visitor, error) {
	query := `SELECT id, owner_id, house_id, visitor_name, visitor_phone, visitor_id_card, visit_date, check_in_time, check_out_time, purpose, visitor_count, vehicle_no, remark, status, operator_id, created_at, updated_at FROM visitors WHERE id=$1`
	var v model.Visitor
	err := database.DB.QueryRow(ctx, query, id).Scan(&v.ID, &v.OwnerID, &v.HouseID, &v.VisitorName, &v.VisitorPhone, &v.VisitorIDCard, &v.VisitDate, &v.CheckInTime, &v.CheckOutTime, &v.Purpose, &v.VisitorCount, &v.VehicleNo, &v.Remark, &v.Status, &v.OperatorID, &v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

func (r *communityRepository) CreateVisitor(ctx context.Context, visitor *model.Visitor) error {
	query := `INSERT INTO visitors (id, owner_id, house_id, visitor_name, visitor_phone, visitor_id_card, visit_date, purpose, visitor_count, vehicle_no, remark, status, operator_id) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING created_at, updated_at`
	return database.DB.QueryRow(ctx, query, visitor.ID, visitor.OwnerID, visitor.HouseID, visitor.VisitorName, visitor.VisitorPhone, visitor.VisitorIDCard, visitor.VisitDate, visitor.Purpose, visitor.VisitorCount, visitor.VehicleNo, visitor.Remark, visitor.Status, visitor.OperatorID).Scan(&visitor.CreatedAt, &visitor.UpdatedAt)
}

func (r *communityRepository) UpdateVisitor(ctx context.Context, visitor *model.Visitor) error {
	query := `UPDATE visitors SET owner_id=$2, house_id=$3, visitor_name=$4, visitor_phone=$5, visitor_id_card=$6, visit_date=$7, check_in_time=$8, check_out_time=$9, purpose=$10, visitor_count=$11, vehicle_no=$12, remark=$13, status=$14, operator_id=$15, updated_at=CURRENT_TIMESTAMP WHERE id=$1`
	_, err := database.DB.Exec(ctx, query, visitor.ID, visitor.OwnerID, visitor.HouseID, visitor.VisitorName, visitor.VisitorPhone, visitor.VisitorIDCard, visitor.VisitDate, visitor.CheckInTime, visitor.CheckOutTime, visitor.Purpose, visitor.VisitorCount, visitor.VehicleNo, visitor.Remark, visitor.Status, visitor.OperatorID)
	return err
}

func (r *communityRepository) DeleteVisitor(ctx context.Context, id uuid.UUID) error {
	_, err := database.DB.Exec(ctx, `DELETE FROM visitors WHERE id=$1`, id)
	return err
}

func (r *communityRepository) FindAllParkingSpaces(ctx context.Context) ([]model.ParkingSpace, error) {
	query := `SELECT id, space_no, area, type, status, owner_id, vehicle_no, start_date, end_date, monthly_fee, remark, created_at, updated_at FROM parking_spaces ORDER BY created_at DESC`
	rows, err := database.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var spaces []model.ParkingSpace
	for rows.Next() {
		var s model.ParkingSpace
		if err := rows.Scan(&s.ID, &s.SpaceNo, &s.Area, &s.Type, &s.Status, &s.OwnerID, &s.VehicleNo, &s.StartDate, &s.EndDate, &s.MonthlyFee, &s.Remark, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		spaces = append(spaces, s)
	}
	return spaces, nil
}

func (r *communityRepository) FindParkingSpaceByID(ctx context.Context, id uuid.UUID) (*model.ParkingSpace, error) {
	query := `SELECT id, space_no, area, type, status, owner_id, vehicle_no, start_date, end_date, monthly_fee, remark, created_at, updated_at FROM parking_spaces WHERE id=$1`
	var s model.ParkingSpace
	err := database.DB.QueryRow(ctx, query, id).Scan(&s.ID, &s.SpaceNo, &s.Area, &s.Type, &s.Status, &s.OwnerID, &s.VehicleNo, &s.StartDate, &s.EndDate, &s.MonthlyFee, &s.Remark, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *communityRepository) CreateParkingSpace(ctx context.Context, space *model.ParkingSpace) error {
	query := `INSERT INTO parking_spaces (id, space_no, area, type, status, owner_id, vehicle_no, start_date, end_date, monthly_fee, remark) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING created_at, updated_at`
	return database.DB.QueryRow(ctx, query, space.ID, space.SpaceNo, space.Area, space.Type, space.Status, space.OwnerID, space.VehicleNo, space.StartDate, space.EndDate, space.MonthlyFee, space.Remark).Scan(&space.CreatedAt, &space.UpdatedAt)
}

func (r *communityRepository) UpdateParkingSpace(ctx context.Context, space *model.ParkingSpace) error {
	query := `UPDATE parking_spaces SET space_no=$2, area=$3, type=$4, status=$5, owner_id=$6, vehicle_no=$7, start_date=$8, end_date=$9, monthly_fee=$10, remark=$11, updated_at=CURRENT_TIMESTAMP WHERE id=$1`
	_, err := database.DB.Exec(ctx, query, space.ID, space.SpaceNo, space.Area, space.Type, space.Status, space.OwnerID, space.VehicleNo, space.StartDate, space.EndDate, space.MonthlyFee, space.Remark)
	return err
}

func (r *communityRepository) DeleteParkingSpace(ctx context.Context, id uuid.UUID) error {
	_, err := database.DB.Exec(ctx, `DELETE FROM parking_spaces WHERE id=$1`, id)
	return err
}

func (r *communityRepository) FindAllNotices(ctx context.Context) ([]model.Notice, error) {
	query := `SELECT id, title, content, type, priority, author_id, publish_date, expire_date, status, view_count, created_at, updated_at FROM notices ORDER BY created_at DESC`
	rows, err := database.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var notices []model.Notice
	for rows.Next() {
		var n model.Notice
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.Type, &n.Priority, &n.AuthorID, &n.PublishDate, &n.ExpireDate, &n.Status, &n.ViewCount, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		notices = append(notices, n)
	}
	return notices, nil
}

func (r *communityRepository) FindNoticeByID(ctx context.Context, id uuid.UUID) (*model.Notice, error) {
	query := `SELECT id, title, content, type, priority, author_id, publish_date, expire_date, status, view_count, created_at, updated_at FROM notices WHERE id=$1`
	var n model.Notice
	err := database.DB.QueryRow(ctx, query, id).Scan(&n.ID, &n.Title, &n.Content, &n.Type, &n.Priority, &n.AuthorID, &n.PublishDate, &n.ExpireDate, &n.Status, &n.ViewCount, &n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &n, nil
}

func (r *communityRepository) CreateNotice(ctx context.Context, notice *model.Notice) error {
	query := `INSERT INTO notices (id, title, content, type, priority, author_id, publish_date, expire_date, status) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING created_at, updated_at`
	return database.DB.QueryRow(ctx, query, notice.ID, notice.Title, notice.Content, notice.Type, notice.Priority, notice.AuthorID, notice.PublishDate, notice.ExpireDate, notice.Status).Scan(&notice.CreatedAt, &notice.UpdatedAt)
}

func (r *communityRepository) UpdateNotice(ctx context.Context, notice *model.Notice) error {
	query := `UPDATE notices SET title=$2, content=$3, type=$4, priority=$5, author_id=$6, publish_date=$7, expire_date=$8, status=$9, updated_at=CURRENT_TIMESTAMP WHERE id=$1`
	_, err := database.DB.Exec(ctx, query, notice.ID, notice.Title, notice.Content, notice.Type, notice.Priority, notice.AuthorID, notice.PublishDate, notice.ExpireDate, notice.Status)
	return err
}

func (r *communityRepository) DeleteNotice(ctx context.Context, id uuid.UUID) error {
	_, err := database.DB.Exec(ctx, `DELETE FROM notices WHERE id=$1`, id)
	return err
}

func (r *communityRepository) FindAllBuildings(ctx context.Context) ([]model.Building, error) {
	query := `SELECT id, building_no, building_name, total_floors, total_units, description, created_at, updated_at FROM buildings ORDER BY building_no`
	rows, err := database.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var buildings []model.Building
	for rows.Next() {
		var b model.Building
		if err := rows.Scan(&b.ID, &b.BuildingNo, &b.BuildingName, &b.TotalFloors, &b.TotalUnits, &b.Description, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		buildings = append(buildings, b)
	}
	return buildings, nil
}

func (r *communityRepository) FindAllHouses(ctx context.Context) ([]model.House, error) {
	query := `SELECT id, house_no, building_id, unit_no, floor_no, room_no, area, status, created_at, updated_at FROM houses ORDER BY house_no`
	rows, err := database.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var houses []model.House
	for rows.Next() {
		var h model.House
		if err := rows.Scan(&h.ID, &h.HouseNo, &h.BuildingID, &h.UnitNo, &h.FloorNo, &h.RoomNo, &h.Area, &h.Status, &h.CreatedAt, &h.UpdatedAt); err != nil {
			return nil, err
		}
		houses = append(houses, h)
	}
	return houses, nil
}
