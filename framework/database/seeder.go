package database

import (
	"fmt"
	"reflect"

	"gorm.io/gorm"
)

// Seeder represents a database seeder
type Seeder interface {
	Run(*gorm.DB) error
}

// DatabaseSeederManager manages all seeders
type DatabaseSeederManager struct {
	seeders []Seeder
	db      *gorm.DB
}

// NewSeederManager creates a new seeder manager
func NewSeederManager(db *gorm.DB) *DatabaseSeederManager {
	return &DatabaseSeederManager{
		seeders: make([]Seeder, 0),
		db:      db,
	}
}

// Register adds a seeder to the manager
func (sm *DatabaseSeederManager) Register(seeder Seeder) {
	sm.seeders = append(sm.seeders, seeder)
}

// Run executes all registered seeders
func (sm *DatabaseSeederManager) Run() error {
	for _, seeder := range sm.seeders {
		seederName := reflect.TypeOf(seeder).Elem().Name()
		fmt.Printf("Seeding: %s\n", seederName)

		if err := seeder.Run(sm.db); err != nil {
			return fmt.Errorf("seeder %s failed: %v", seederName, err)
		}

		fmt.Printf("Seeded: %s\n", seederName)
	}

	fmt.Println("Database seeding completed successfully")
	return nil
}

// RunSpecific runs a specific seeder by name
func (sm *DatabaseSeederManager) RunSpecific(seederName string) error {
	for _, seeder := range sm.seeders {
		if reflect.TypeOf(seeder).Elem().Name() == seederName {
			fmt.Printf("Seeding: %s\n", seederName)
			if err := seeder.Run(sm.db); err != nil {
				return fmt.Errorf("seeder %s failed: %v", seederName, err)
			}
			fmt.Printf("Seeded: %s\n", seederName)
			return nil
		}
	}

	return fmt.Errorf("seeder not found: %s", seederName)
}

// BaseSeeder provides common functionality for seeders
type BaseSeeder struct {
	DB      *gorm.DB
	Factory *ModelFactoryManager
}

// NewBaseSeeder creates a new base seeder
func NewBaseSeeder(db *gorm.DB) *BaseSeeder {
	return &BaseSeeder{
		DB:      db,
		Factory: GetFactoryManager(),
	}
}

// Call runs another seeder
func (bs *BaseSeeder) Call(seeder Seeder) error {
	return seeder.Run(bs.DB)
}
