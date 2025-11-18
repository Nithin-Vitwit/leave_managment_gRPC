package database

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	client      *mongo.Client
	DB          *mongo.Database
	EmployeeCol *mongo.Collection
	HrCol       *mongo.Collection
	LeaveCol    *mongo.Collection
	HrPassword  string // Exported HR password
)

// InitDB initializes the database connection, collections, and creates indexes.
func InitDB() {
	// Load .env
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	mongoURI := os.Getenv("MONGO_URI")
	dbName := os.Getenv("DB_NAME")
	HrPassword = os.Getenv("HR_PASSWORD") 

	if mongoURI == "" || dbName == "" {
		log.Fatal("❌ Missing MongoDB configuration in .env")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOpts := options.Client().ApplyURI(mongoURI)
	client, err = mongo.Connect(ctx, clientOpts)
	if err != nil {
		log.Fatal("MongoDB connection failed:", err)
	}
	
	// Ping the DB to verify connection
    if err = client.Ping(ctx, nil); err != nil {
        log.Fatal("MongoDB connection failed to ping:", err)
    }
    log.Println("✅ MongoDB connection successful.")

	DB = client.Database(dbName)
	EmployeeCol = DB.Collection("employees")
	HrCol = DB.Collection("hrs")
	LeaveCol = DB.Collection("leaves")

	// --- PERFORMANCE FIX: Create Indexes ---
    // Indexes ensure fast lookups on frequently queried fields.
	
	// Index 1: Unique index on Employee ID for fast retrieval (GET /employee/{id})
	empIndexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "id", Value: 1}},
		Options: options.Index().SetUnique(true),
	}

	// Leave collection indexes
	leaveIndexModels := []mongo.IndexModel{
		// Index 2: Index on emp_id for fast retrieval of employee leave history
		{
			Keys:    bson.D{{Key: "emp_id", Value: 1}},
			Options: options.Index(),
		},
		// Index 3: Index on status for fast retrieval of pending leaves (HR routes)
		{
			Keys:    bson.D{{Key: "status", Value: 1}},
			Options: options.Index(),
		},
		// Index 4: Compound index for unique leave identification (Grant/Decline)
		{
			Keys:    bson.D{{Key: "emp_id", Value: 1}, {Key: "from_date", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	}

	// Apply Indexes
	if _, err := EmployeeCol.Indexes().CreateOne(context.TODO(), empIndexModel); err != nil {
		log.Printf("⚠️ Warning: Failed to create index on employees: %v", err)
	} else {
        log.Println("✅ Employee 'id' index created/verified.")
    }

	if _, err := LeaveCol.Indexes().CreateMany(context.TODO(), leaveIndexModels); err != nil {
		log.Printf("⚠️ Warning: Failed to create indexes on leaves: %v", err)
	} else {
        log.Println("✅ Leave collection indexes created/verified.")
    }
}