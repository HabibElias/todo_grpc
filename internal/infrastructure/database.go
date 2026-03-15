package database

import (
	"log"

	"github.com/HabibElias/todo_grpc/internal/domain/entities"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Migrate() {
	err := DB.AutoMigrate(
		&entities.Todo{},
	)

	if err != nil {
		log.Fatal("Migration failed:", err)
		return
	}

}

// Todo: Implement seeding
func Seed() {
	// seedFile, err := os.ReadFile("./data.json")
	// if err != nil {
	// 	log.Fatalf("can't read file, error: %s", err)
	// 	return
	// }

	// err = Seeder(seedFile)
	// if err != nil {
	// 	log.Fatalf("can't seed file, error: %s", err)
	// 	return
	// }
}
