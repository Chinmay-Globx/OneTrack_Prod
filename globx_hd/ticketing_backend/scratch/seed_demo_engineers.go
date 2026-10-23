package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type MasterRole struct {
	ID       uint
	RoleName string
}

type MasterUserDesignation struct {
	ID              uint
	DesignationName string
}

type User struct {
	ID            uint   `gorm:"primaryKey"`
	EmployeeID    string `gorm:"unique;not null"`
	Username      string `gorm:"unique;not null"`
	Email         string `gorm:"unique;not null"`
	FirstName     string `gorm:"not null"`
	LastName      string
	RoleID        uint   `gorm:"not null"`
	DesignationID uint   `gorm:"not null"`
	PasswordHash  string `gorm:"column:password_hash"`
	FirstLogin    bool   `gorm:"column:first_login"`
}

type Ticket struct {
	ID               uint   `gorm:"primaryKey"`
	TicketID         string `gorm:"unique;not null"`
	Subject          string `gorm:"not null"`
	TicketDetails    string `gorm:"not null"`
	TicketStatus     string `gorm:"not null"`
	Priority         string `gorm:"not null"`
	ContactID        uint   `gorm:"not null"`
	ProductID        uint   `gorm:"not null"`
	AssignedEngineer *uint  `gorm:"column:assigned_engineer"`
	Channel          string `gorm:"default:'Web'"`
}

func main() {
	_ = godotenv.Load(".env.email")
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=globx_hd port=5432 sslmode=disable TimeZone=Asia/Kolkata"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	password := "Password@123"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}
	hashStr := string(hash)

	// Ensure engineer role exists
	var engRole MasterRole
	if err := db.Table("master_roles").Where("LOWER(TRIM(role_name)) = ?", "engineer").First(&engRole).Error; err != nil {
		engRole = MasterRole{ID: 3, RoleName: "engineer"}
		db.Table("master_roles").Save(&engRole)
	}

	// Ensure designation exists
	var desig MasterUserDesignation
	if err := db.Table("master_user_designations").First(&desig).Error; err != nil {
		desig = MasterUserDesignation{ID: 1, DesignationName: "Support Engineer"}
		db.Table("master_user_designations").Save(&desig)
	}

	// Seed Engineer 1
	var eng1 User
	if err := db.Table("users").Where("username = ?", "engineer_test").First(&eng1).Error; err != nil {
		eng1 = User{
			EmployeeID:    "ENG001",
			Username:      "engineer_test",
			Email:         "engineer1@globx.co.in",
			FirstName:     "Alex",
			LastName:      "Rivera",
			RoleID:        engRole.ID,
			DesignationID: desig.ID,
			PasswordHash:  hashStr,
			FirstLogin:    false,
		}
		db.Table("users").Create(&eng1)
		fmt.Printf("✅ Created Engineer 1: %s (ID: %d)\n", eng1.Username, eng1.ID)
	} else {
		eng1.PasswordHash = hashStr
		eng1.FirstLogin = false
		db.Table("users").Save(&eng1)
		fmt.Printf("✅ Updated Engineer 1: %s (ID: %d)\n", eng1.Username, eng1.ID)
	}

	// Seed Engineer 2
	var eng2 User
	if err := db.Table("users").Where("username = ?", "engineer2_test").First(&eng2).Error; err != nil {
		eng2 = User{
			EmployeeID:    "ENG002",
			Username:      "engineer2_test",
			Email:         "engineer2@globx.co.in",
			FirstName:     "Samantha",
			LastName:      "Chen",
			RoleID:        engRole.ID,
			DesignationID: desig.ID,
			PasswordHash:  hashStr,
			FirstLogin:    false,
		}
		db.Table("users").Create(&eng2)
		fmt.Printf("✅ Created Engineer 2: %s (ID: %d)\n", eng2.Username, eng2.ID)
	} else {
		eng2.PasswordHash = hashStr
		eng2.FirstLogin = false
		db.Table("users").Save(&eng2)
		fmt.Printf("✅ Updated Engineer 2: %s (ID: %d)\n", eng2.Username, eng2.ID)
	}

	// Check tickets and assign
	var tickets []Ticket
	db.Table("tickets").Order("id ASC").Find(&tickets)
	if len(tickets) >= 2 {
		// Assign first ticket to eng1
		db.Table("tickets").Where("id = ?", tickets[0].ID).Update("assigned_engineer", eng1.ID)
		fmt.Printf("📌 Ticket #%d (%s) assigned to %s (Engineer 1)\n", tickets[0].ID, tickets[0].TicketID, eng1.Username)

		// Assign second ticket to eng2
		db.Table("tickets").Where("id = ?", tickets[1].ID).Update("assigned_engineer", eng2.ID)
		fmt.Printf("📌 Ticket #%d (%s) assigned to %s (Engineer 2)\n", tickets[1].ID, tickets[1].TicketID, eng2.Username)
	} else {
		fmt.Println("ℹ️ Fewer than 2 tickets exist. You can create tickets in the UI or via manager.")
	}

	fmt.Println("\n🎉 Demo Setup Complete!")
	fmt.Printf("Demo Engineer 1: username=%s, password=%s\n", eng1.Username, password)
	fmt.Printf("Demo Engineer 2: username=%s, password=%s\n", eng2.Username, password)
}
