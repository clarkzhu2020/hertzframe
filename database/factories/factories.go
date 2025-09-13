package factories

import (
	"hertzframe/app/models"
	"hertzframe/framework/database"
)

// RegisterFactories registers all model factories
func RegisterFactories() {
	factory := database.GetFactoryManager()
	faker := database.NewFaker()

	// User factory
	factory.Define(&models.User{}, map[string]interface{}{
		"Username": func() interface{} { return faker.Username() },
		"Email":    func() interface{} { return faker.Email() },
		"Name":     func() interface{} { return faker.Name() },
		"Age":      func() interface{} { return faker.NumberBetween(18, 80) },
	}).State("admin", map[string]interface{}{
		"Username": "admin",
		"Email":    "admin@example.com",
		"Name":     "Administrator",
	}).State("young", map[string]interface{}{
		"Age": func() interface{} { return faker.NumberBetween(18, 25) },
	})

	// Post factory
	factory.Define(&models.Post{}, map[string]interface{}{
		"Title":   func() interface{} { return faker.Text(5) },
		"Content": func() interface{} { return faker.Text(20) },
		"UserID":  func() interface{} { return uint(faker.NumberBetween(1, 10)) },
	}).State("published", map[string]interface{}{
		"Status": "published",
	}).State("draft", map[string]interface{}{
		"Status": "draft",
	})
}
