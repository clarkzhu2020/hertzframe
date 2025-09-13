package database

import (
	"fmt"
	"math/rand"
	"reflect"
	"time"
)

// Factory represents a model factory
type Factory struct {
	model     interface{}
	count     int
	state     string
	states    map[string]map[string]interface{}
	defaults  map[string]interface{}
	afterMake []func(interface{})
}

// ModelFactoryManager manages all model factories
type ModelFactoryManager struct {
	factories map[string]*Factory
}

// NewFactoryManager creates a new factory manager
func NewFactoryManager() *ModelFactoryManager {
	rand.Seed(time.Now().UnixNano())
	return &ModelFactoryManager{
		factories: make(map[string]*Factory),
	}
}

// Define registers a factory for a model
func (fm *ModelFactoryManager) Define(model interface{}, defaults map[string]interface{}) *Factory {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	factory := &Factory{
		model:     model,
		count:     1,
		defaults:  defaults,
		states:    make(map[string]map[string]interface{}),
		afterMake: make([]func(interface{}), 0),
	}

	fm.factories[modelType.Name()] = factory
	return factory
}

// Make creates instances without saving to database
func (fm *ModelFactoryManager) Make(modelName string, count int, overrides ...map[string]interface{}) ([]interface{}, error) {
	factory, exists := fm.factories[modelName]
	if !exists {
		return nil, fmt.Errorf("factory not found for model: %s", modelName)
	}

	return factory.Make(count, overrides...)
}

// Create creates and saves instances to database
func (fm *ModelFactoryManager) Create(modelName string, count int, overrides ...map[string]interface{}) ([]interface{}, error) {
	factory, exists := fm.factories[modelName]
	if !exists {
		return nil, fmt.Errorf("factory not found for model: %s", modelName)
	}

	return factory.Create(count, overrides...)
}

// State adds a state to the factory
func (f *Factory) State(name string, attributes map[string]interface{}) *Factory {
	f.states[name] = attributes
	return f
}

// Count sets the number of instances to create
func (f *Factory) Count(count int) *Factory {
	f.count = count
	return f
}

// WithState applies a state to the factory
func (f *Factory) WithState(state string) *Factory {
	newFactory := *f
	newFactory.state = state
	return &newFactory
}

// AfterMaking adds a callback to execute after making instances
func (f *Factory) AfterMaking(callback func(interface{})) *Factory {
	f.afterMake = append(f.afterMake, callback)
	return f
}

// Make creates instances without saving to database
func (f *Factory) Make(count int, overrides ...map[string]interface{}) ([]interface{}, error) {
	instances := make([]interface{}, count)

	for i := 0; i < count; i++ {
		instance, err := f.makeInstance(overrides...)
		if err != nil {
			return nil, err
		}
		instances[i] = instance
	}

	return instances, nil
}

// Create creates and saves instances to database
func (f *Factory) Create(count int, overrides ...map[string]interface{}) ([]interface{}, error) {
	instances, err := f.Make(count, overrides...)
	if err != nil {
		return nil, err
	}

	db, err := GetDefaultConnection()
	if err != nil {
		return nil, fmt.Errorf("failed to get database connection: %v", err)
	}

	for _, instance := range instances {
		if err := db.Create(instance).Error; err != nil {
			return nil, fmt.Errorf("failed to create instance: %v", err)
		}
	}

	return instances, nil
}

// makeInstance creates a single instance
func (f *Factory) makeInstance(overrides ...map[string]interface{}) (interface{}, error) {
	// Create new instance of the model
	modelType := reflect.TypeOf(f.model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	instance := reflect.New(modelType).Interface()

	// Apply defaults
	if err := f.applyAttributes(instance, f.defaults); err != nil {
		return nil, err
	}

	// Apply state if specified
	if f.state != "" {
		if stateAttrs, exists := f.states[f.state]; exists {
			if err := f.applyAttributes(instance, stateAttrs); err != nil {
				return nil, err
			}
		}
	}

	// Apply overrides
	for _, override := range overrides {
		if err := f.applyAttributes(instance, override); err != nil {
			return nil, err
		}
	}

	// Execute after make callbacks
	for _, callback := range f.afterMake {
		callback(instance)
	}

	return instance, nil
}

// applyAttributes applies attributes to an instance
func (f *Factory) applyAttributes(instance interface{}, attributes map[string]interface{}) error {
	val := reflect.ValueOf(instance)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	for fieldName, value := range attributes {
		field := val.FieldByName(fieldName)
		if !field.IsValid() || !field.CanSet() {
			continue
		}

		// Handle different value types
		switch v := value.(type) {
		case func() interface{}:
			field.Set(reflect.ValueOf(v()))
		case string:
			if field.Kind() == reflect.String {
				field.SetString(v)
			}
		case int:
			if field.Kind() >= reflect.Int && field.Kind() <= reflect.Int64 {
				field.SetInt(int64(v))
			} else if field.Kind() >= reflect.Uint && field.Kind() <= reflect.Uint64 {
				field.SetUint(uint64(v))
			}
		case uint:
			if field.Kind() >= reflect.Uint && field.Kind() <= reflect.Uint64 {
				field.SetUint(uint64(v))
			}
		case bool:
			if field.Kind() == reflect.Bool {
				field.SetBool(v)
			}
		default:
			fieldValue := reflect.ValueOf(value)
			if fieldValue.Type().ConvertibleTo(field.Type()) {
				field.Set(fieldValue.Convert(field.Type()))
			}
		}
	}

	return nil
}

// Faker provides fake data generation
type Faker struct {
	rand *rand.Rand
}

// NewFaker creates a new faker instance
func NewFaker() *Faker {
	return &Faker{
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Name generates a fake name
func (f *Faker) Name() string {
	names := []string{"John Doe", "Jane Smith", "Bob Johnson", "Alice Brown", "Charlie Wilson", "Diana Davis", "Eve Miller", "Frank Moore"}
	return names[f.rand.Intn(len(names))]
}

// Email generates a fake email
func (f *Faker) Email() string {
	domains := []string{"example.com", "test.com", "demo.org", "sample.net"}
	names := []string{"user", "test", "demo", "sample", "admin", "john", "jane"}
	return fmt.Sprintf("%s%d@%s", names[f.rand.Intn(len(names))], f.rand.Intn(1000), domains[f.rand.Intn(len(domains))])
}

// Username generates a fake username
func (f *Faker) Username() string {
	prefixes := []string{"user", "test", "demo", "admin", "guest"}
	return fmt.Sprintf("%s_%d", prefixes[f.rand.Intn(len(prefixes))], f.rand.Intn(10000))
}

// Text generates fake text
func (f *Faker) Text(length int) string {
	words := []string{"lorem", "ipsum", "dolor", "sit", "amet", "consectetur", "adipiscing", "elit", "sed", "do", "eiusmod", "tempor", "incididunt"}
	text := ""
	for i := 0; i < length; i++ {
		if i > 0 {
			text += " "
		}
		text += words[f.rand.Intn(len(words))]
	}
	return text
}

// GetFactory returns a specific factory by model name
func (fm *ModelFactoryManager) GetFactory(modelName string) (*Factory, bool) {
	factory, exists := fm.factories[modelName]
	return factory, exists
}

// NumberBetween generates a random number between min and max
func (f *Faker) NumberBetween(min, max int) int {
	return min + f.rand.Intn(max-min+1)
}
