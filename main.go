package main

import (
	"fmt"
	"net"
	"net/http"
	"os"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"

	// New imports for gRPC
	"google.golang.org/grpc"
	pb "leave-management/proto"
	grpcserver "leave-management/grpc" 
)

// Helper to start the gRPC server
func startGRPCServer() {
	// Use a dedicated port for gRPC, defined in .env or default to 50051
	grpcPort := os.Getenv("GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "50051" // Default gRPC port
	}

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		fmt.Printf("❌ Failed to listen for gRPC: %v\n", err)
		return
	}

	s := grpc.NewServer()
	// Register the LeaveService implementation
	pb.RegisterLeaveServiceServer(s, &grpcserver.LeaveServiceServer{})

	fmt.Printf("🚀 gRPC Server running on port %s\n", grpcPort)
	if err := s.Serve(lis); err != nil {
		fmt.Printf("❌ gRPC server failed to serve: %v\n", err)
	}
}

func main() {
	initDB() // connect to MongoDB (calls the stub in db.go)
	loadJWTConfig()
	
	// 1. Start gRPC server in a goroutine
	go startGRPCServer()

	// 2. Start HTTP server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // local dev fallback
	}

	r := mux.NewRouter()

	// Home route
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, map[string]string{"message": "Leave Management System API with MongoDB & JWT"})
	}).Methods("GET")

	// Employee routes
	r.HandleFunc("/employee/{id}", getEmployeeHandler).Methods("GET")
	r.HandleFunc("/employee/{id}/apply-leave", applyLeaveHandler).Methods("POST")
	r.HandleFunc("/employee/{id}/leaves", getEmployeeLeavesHandler).Methods("GET")

	// HR routes
	hr := r.PathPrefix("/hr").Subrouter()
	hr.HandleFunc("/login", hrLoginHandler).Methods("POST")

	// Protected HR routes
	hr.Handle("/pending-leaves", requireHRAuth(http.HandlerFunc(hrPendingLeavesHandler))).Methods("GET")
	hr.Handle("/leave/{index}/grant", requireHRAuth(http.HandlerFunc(hrGrantLeaveHandler))).Methods("POST")
	hr.Handle("/leave/{index}/decline", requireHRAuth(http.HandlerFunc(hrDeclineLeaveHandler))).Methods("POST")

	allowedOrigins := []string{"*"}
	headers := handlers.AllowedHeaders([]string{"X-Requested-With", "Content-Type", "Authorization"})
	methods := handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
	origins := handlers.AllowedOrigins(allowedOrigins)

	fmt.Println("🚀 HTTP Server running on http://localhost:" + port)
	http.ListenAndServe(":"+port, handlers.CORS(headers, methods, origins)(r))
}