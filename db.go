package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
	"leave-management/pkg/database"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	client      *mongo.Client
	// Exported variables (capitalized) for use in other files/packages
	DB          *mongo.Database
	EmployeeCol *mongo.Collection
	HrCol       *mongo.Collection
	LeaveCol    *mongo.Collection
	hrPassword  string
)

func initDB() {
	// Load .env
	database.InitDB() 
	fmt.Println("Database initialization complete.")
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	mongoURI := os.Getenv("MONGO_URI")
	dbName := os.Getenv("DB_NAME")
	hrPassword = os.Getenv("HR_PASSWORD")

	if mongoURI == "" || dbName == "" {
		log.Fatal("❌ Missing MongoDB configuration in .env")
	}

	// Connect to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOpts := options.Client().ApplyURI(mongoURI)
	client, err = mongo.Connect(ctx, clientOpts)
	if err != nil {
		log.Fatal("MongoDB connection failed:", err)
	}

	// Assign collections to the new exported variables
	DB = client.Database(dbName)
	EmployeeCol = DB.Collection("employees")
	HrCol = DB.Collection("hrs")
	LeaveCol = DB.Collection("leaves")

	fmt.Println("✅ Connected to MongoDB Atlas!")
}