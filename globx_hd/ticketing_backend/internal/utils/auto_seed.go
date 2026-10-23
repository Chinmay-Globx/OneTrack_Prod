package utils

import (
	"fmt"
	"log"

	"github.com/Chinmay-Globx/ticketing-backend/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AutoSeedDemoData automatically checks and creates default roles, designations,
// and test accounts on backend startup so testing works out of the box.
func AutoSeedDemoData(db *gorm.DB) {
	fmt.Println("🌱 Checking and auto-seeding demo users & roles...")

	// 1. Ensure Master Roles exist
	roles := []struct {
		ID   uint
		Name string
	}{
		{1, "admin"},
		{2, "manager"},
		{3, "engineer"},
		{4, "superadmin"},
	}
	for _, r := range roles {
		var existing models.MasterRole
		if err := db.Where("id = ? OR LOWER(TRIM(role_name)) = ?", r.ID, r.Name).First(&existing).Error; err != nil {
			role := models.MasterRole{ID: r.ID, RoleName: r.Name}
			db.Create(&role)
		}
	}

	// 2. Ensure User Designation exists
	var desig models.MasterUserDesignation
	if err := db.First(&desig).Error; err != nil {
		desig = models.MasterUserDesignation{
			DesignationName: "Technical Support Engineer",
		}
		if err := db.Create(&desig).Error; err != nil {
			log.Printf("⚠️ Could not create default designation: %v", err)
		}
	}

	// Bcrypt hash for 'Password@123'
	hash, err := bcrypt.GenerateFromPassword([]byte("Password@123"), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("⚠️ Password hash error: %v", err)
		return
	}
	hashStr := string(hash)

	// 3. Demo Users for all roles
	demoUsers := []struct {
		EmployeeID string
		Username   string
		Email      string
		FirstName  string
		LastName   string
		RoleID     uint
	}{
		{"EMP001", "admin_test", "admin@globx.co.in", "Admin", "User", 1},
		{"EMP002", "chinmay@manager", "manager@globx.co.in", "Chinmay", "Manager", 2},
		{"ENG001", "engineer_test", "engineer1@globx.co.in", "Alex", "Rivera", 3},
		{"ENG002", "engineer2_test", "engineer2@globx.co.in", "Samantha", "Chen", 3},
	}

	for _, u := range demoUsers {
		var user models.User
		if err := db.Where("username = ? OR email = ?", u.Username, u.Email).First(&user).Error; err != nil {
			newUser := models.User{
				EmployeeID:    u.EmployeeID,
				Username:      u.Username,
				Email:         u.Email,
				FirstName:     u.FirstName,
				LastName:      u.LastName,
				RoleID:        u.RoleID,
				DesignationID: desig.ID,
				PasswordHash:  hashStr,
				FirstLogin:    false,
			}
			if err := db.Create(&newUser).Error; err != nil {
				log.Printf("⚠️ Failed to auto-seed user %s: %v", u.Username, err)
			} else {
				fmt.Printf("✅ Demo User Created: %s (Password: Password@123)\n", u.Username)
			}
		} else {
			// Ensure password and first_login are configured for easy testing
			user.PasswordHash = hashStr
			user.FirstLogin = false
			user.RoleID = u.RoleID
			db.Save(&user)
		}
	}

	// 4. Ensure Contact Designation and Demo Customer exist
	var contactDesig models.MasterContactDesignation
	if err := db.First(&contactDesig).Error; err != nil {
		contactDesig = models.MasterContactDesignation{
			DesignationName: "Client Representative",
		}
		db.Create(&contactDesig)
	}

	var contact models.Contact
	if err := db.Where("email = ?", "customer@example.com").First(&contact).Error; err != nil {
		cEmail := "customer@example.com"
		newContact := models.Contact{
			FirstName:     "Demo",
			LastName:      "Customer",
			Email:         &cEmail,
			Mobile:        "9876543210",
			ContactType:   "Private",
			CustomerCode:  "001",
			DesignationID: contactDesig.ID,
			PasswordHash:  &hashStr,
			FirstLogin:    false,
		}
		if err := db.Create(&newContact).Error; err == nil {
			fmt.Printf("✅ Demo Customer Created: %s (Password: Password@123)\n", cEmail)
		}
	} else {
		contact.PasswordHash = &hashStr
		contact.FirstLogin = false
		db.Save(&contact)
	}

	// 5. Ensure tickets are assigned between engineer_test and engineer2_test for testing
	var eng1, eng2 models.User
	db.Where("username = ?", "engineer_test").First(&eng1)
	db.Where("username = ?", "engineer2_test").First(&eng2)

	if eng1.ID > 0 && eng2.ID > 0 {
		var tickets []models.Ticket
		db.Order("id ASC").Find(&tickets)
		if len(tickets) >= 2 {
			db.Model(&models.Ticket{}).Where("id = ?", tickets[0].ID).Update("assigned_engineer", eng1.ID)
			db.Model(&models.Ticket{}).Where("id = ?", tickets[1].ID).Update("assigned_engineer", eng2.ID)
			fmt.Printf("📌 Assigned ticket #%d to %s and ticket #%d to %s\n", tickets[0].ID, eng1.Username, tickets[1].ID, eng2.Username)
		}
	}

	fmt.Println("✅ Demo users ready: 'engineer_test' & 'engineer2_test' with password 'Password@123'")
}
