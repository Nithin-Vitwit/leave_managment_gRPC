# 📚 Leave Management System: Architecture and Workflow

This application provides a complete **Leave Management System (LMS)** API, built in **Go**, using **MongoDB** for persistence, **JWT** for HR authentication, and a **dual-service architecture** (HTTP REST + gRPC).

---

## 🏗️ Architecture Overview

The system is organized into clean, modular packages to avoid circular dependencies and separate responsibilities.

### **Project Structure**
```
root/
│── main.go # App entry point
│── auth.go # JWT authentication
│── handlers.go # HTTP handlers
│
├── pkg/
│ ├── models/ # Shared structs: Emp, Leave, etc.
│ └── database/ # MongoDB connection + exported collections
│
├── proto/ # Protobuf definitions + generated code
│ └── leave.proto
│
└── grpc/ # gRPC service implementations
```
---

## 🌐 Dual-Service Access

| Service | Port | Use Case |
|--------|------|-----------|
| **HTTP REST API** | `8080` | Frontend/browser JSON CRUD operations |
| **gRPC Service** | `50051` | High-performance internal communication |

---

## 🔑 HR Authentication Flow (JWT)

HR users must authenticate using JWT before accessing protected routes.

### **1. Login Request**
```
POST /hr/login
Content-Type: application/json

{
"id": "admin",
"password": "your_password"
}
```

### **2. JWT Returned**
Server validates password (from `.env`) and returns a token.

### **3. Use JWT for Protected Endpoints**

---

## 💼 Employee Workflow (HTTP REST)

### **1. Get Employee Details**

### **2. Apply for Leave**
```
POST /employee/{id}/apply-leave
Content-Type: application/json

{
"reason": "Vacation",
"from_date": "2025-01-01",
"to_date": "2025-01-05"
}
```

### **3. Get All Leaves**

---

## 👮 HR Management Workflow (Protected Routes)

### **1. Get All Pending Leaves**
```
GET /hr/pending-leaves
Authorization: Bearer <JWT_TOKEN>
```


### **2. Grant Leave**
```
POST /hr/leave/{index}/grant
Authorization: Bearer <JWT_TOKEN>
```

### **3. Decline Leave**
```
POST /hr/leave/{index}/decline
Authorization: Bearer <JWT_TOKEN>
```


---

## ⚡ gRPC Service Implementation

The gRPC service mirrors the same logic as the HTTP API.

### **Sample Protobuf Definition**
```proto
syntax = "proto3";

package leave;

service LeaveService {
  rpc ApplyLeave (Leave) returns (Response);
  rpc GrantLeave (LeaveRequest) returns (Response);
  rpc DeclineLeave (LeaveRequest) returns (Response);
}

message Leave {
  string id = 1;
  string emp_id = 2;
  string reason = 3;
  string from_date = 4;
  string to_date = 5;
  string status = 6;
}

message LeaveRequest {
  int32 index = 1;
}

message Response {
  string message = 1;
}
```
## Model Conversion Example
```
func toModelLeave(pbLeave *pb.Leave) models.Leave {
    return models.Leave{
        EmpID:    pbLeave.EmpId,
        Reason:   pbLeave.Reason,
        FromDate: pbLeave.FromDate,
        ToDate:   pbLeave.ToDate,
        Status:   pbLeave.Status,
    }
}
```


