package grpc

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	// Import independent packages
	"leave-management/pkg/database" 
	"leave-management/pkg/models" 
	pb "leave-management/proto"
)

type LeaveServiceServer struct {
	pb.UnimplementedLeaveServiceServer
}

// --- Conversion Helpers ---

func toProtoLeave(l models.Leave) *pb.Leave {
	return &pb.Leave{
		Name:    l.Name,
		// Case fix: Go model uses EmpID, Protobuf generated field is EmpId
		EmpId:   l.EmpID, 
		Reason:  l.Reason,
		FromDate: l.FromDate.Format(models.DateFormat), 
		ToDate:  l.ToDate.Format(models.DateFormat),
		Status:  l.Status,
	}
}

func toModelLeave(l *pb.Leave) (models.Leave, error) {
	fromDate, err := time.Parse(models.DateFormat, l.FromDate)
	if err != nil {
		return models.Leave{}, fmt.Errorf("invalid FromDate format: %w", err)
	}
	toDate, err := time.Parse(models.DateFormat, l.ToDate)
	if err != nil {
		return models.Leave{}, fmt.Errorf("invalid ToDate format: %w", err)
	}

	return models.Leave{
		Name:    l.Name,
		EmpID:   l.EmpId, // Case fix: use EmpId from proto
		Reason:  l.Reason,
		FromDate: fromDate,
		ToDate:  toDate,
		Status:  l.Status,
	}, nil
}

// --- Employee methods ---

func (s *LeaveServiceServer) GetEmployee(ctx context.Context, req *pb.GetEmployeeRequest) (*pb.EmployeeResponse, error) {
	id := req.Id
	var emp models.Emp 

	err := database.EmployeeCol.FindOne(ctx, bson.M{"id": id}).Decode(&emp) 
	if err != nil {
		return nil, fmt.Errorf("employee not found: %w", err)
	}
	
	return &pb.EmployeeResponse{
		Employee: &pb.Employee{
			Name: emp.Name,
			Id:   emp.ID,
		},
	}, nil
}

func (s *LeaveServiceServer) ApplyLeave(ctx context.Context, req *pb.ApplyLeaveRequest) (*pb.ApplyLeaveResponse, error) {
	id := req.EmpId
	
	var emp models.Emp
	if err := database.EmployeeCol.FindOne(ctx, bson.M{"id": id}).Decode(&emp); err != nil {
		return nil, fmt.Errorf("employee not found: %w", err)
	}

	l, err := toModelLeave(req.LeaveData)
	if err != nil {
		return nil, fmt.Errorf("invalid date format in leave data: %w", err)
	}

	l.Name = emp.Name
	l.EmpID = emp.ID
	l.Status = "Pending"

	_, err = database.LeaveCol.InsertOne(ctx, l)
	if err != nil {
		return nil, fmt.Errorf("failed to apply leave: %w", err)
	}

	return &pb.ApplyLeaveResponse{
		Message: "Leave applied successfully via gRPC",
		Status:  "Pending",
	}, nil
}

func (s *LeaveServiceServer) GetEmployeeLeaves(ctx context.Context, req *pb.GetEmployeeLeavesRequest) (*pb.LeavesResponse, error) {
	id := req.EmpId

	cursor, err := database.LeaveCol.Find(ctx, bson.M{"emp_id": id})
	if err != nil {
		return nil, fmt.Errorf("error fetching leaves: %w", err)
	}
	defer cursor.Close(ctx)

	var modelLeaves []models.Leave 
	if err := cursor.All(ctx, &modelLeaves); err != nil {
		return nil, fmt.Errorf("error decoding leaves: %w", err)
	}

	protoLeaves := make([]*pb.Leave, len(modelLeaves))
	for i, l := range modelLeaves {
		protoLeaves[i] = toProtoLeave(l)
	}

	return &pb.LeavesResponse{Leaves: protoLeaves}, nil
}

// --- HR methods ---

func (s *LeaveServiceServer) GetPendingLeaves(ctx context.Context, req *pb.GetPendingLeavesRequest) (*pb.LeavesResponse, error) {
	cursor, err := database.LeaveCol.Find(ctx, bson.M{"status": "Pending"})
	if err != nil {
		return nil, fmt.Errorf("error fetching pending leaves: %w", err)
	}
	defer cursor.Close(ctx)

	var modelPending []models.Leave
	if err := cursor.All(ctx, &modelPending); err != nil {
		return nil, fmt.Errorf("error decoding pending leaves: %w", err)
	}
	
	protoLeaves := make([]*pb.Leave, len(modelPending))
	for i, l := range modelPending {
		protoLeaves[i] = toProtoLeave(l)
	}

	return &pb.LeavesResponse{Leaves: protoLeaves}, nil
}

func (s *LeaveServiceServer) GrantLeave(ctx context.Context, req *pb.GrantLeaveRequest) (*pb.ActionResponse, error) {
	idx := int(req.Index)

	cursor, err := database.LeaveCol.Find(ctx, bson.M{"status": "Pending"})
	if err != nil {
		return nil, fmt.Errorf("error fetching leaves for update: %w", err)
	}
	defer cursor.Close(ctx)

	var leaves []models.Leave
	if err := cursor.All(ctx, &leaves); err != nil {
		return nil, fmt.Errorf("error decoding leaves for update: %w", err)
	}

	if idx < 0 || idx >= len(leaves) {
		return nil, fmt.Errorf("invalid index: %d", idx)
	}

	target := leaves[idx]
	_, err = database.LeaveCol.UpdateOne(ctx,
		bson.M{"emp_id": target.EmpID, "from_date": target.FromDate},
		bson.M{"$set": bson.M{"status": "Granted"}})

	if err != nil {
		return nil, fmt.Errorf("failed to update leave: %w", err)
	}
	return &pb.ActionResponse{Message: "Leave granted successfully via gRPC"}, nil
}

func (s *LeaveServiceServer) DeclineLeave(ctx context.Context, req *pb.DeclineLeaveRequest) (*pb.ActionResponse, error) {
	idx := int(req.Index)

	cursor, err := database.LeaveCol.Find(ctx, bson.M{"status": "Pending"})
	if err != nil {
		return nil, fmt.Errorf("error fetching leaves for update: %w", err)
	}
	defer cursor.Close(ctx)

	var leaves []models.Leave
	if err := cursor.All(ctx, &leaves); err != nil {
		return nil, fmt.Errorf("error decoding leaves for update: %w", err)
	}

	if idx < 0 || idx >= len(leaves) {
		return nil, fmt.Errorf("invalid index: %d", idx)
	}

	target := leaves[idx]
	_, err = database.LeaveCol.UpdateOne(ctx,
		bson.M{"emp_id": target.EmpID, "from_date": target.FromDate},
		bson.M{"$set": bson.M{"status": "Declined"}})

	if err != nil {
		return nil, fmt.Errorf("failed to update leave: %w", err)
	}
	return &pb.ActionResponse{Message: "Leave declined successfully via gRPC"}, nil
}