package container

import (
	"fmt"
	"reflect"
	"sync"
)

// Container represents a simple dependency injection container
type Container struct {
	services map[string]interface{}
	bindings map[string]ServiceBinding
	lock     sync.RWMutex
}

// ServiceBinding represents a service binding in the container
type ServiceBinding struct {
	Name      string
	Interface string
	Target    string
	Tags      []string
}

// NewContainer creates a new container instance
func NewContainer() *Container {
	return &Container{
		services: make(map[string]interface{}),
		bindings: make(map[string]ServiceBinding),
	}
}

// Bind binds a service to the container
func (c *Container) Bind(key string, concrete interface{}) {
	c.lock.Lock()
	defer c.lock.Unlock()

	concreteType := reflect.TypeOf(concrete)
	targetType := ""

	// Handle different types properly
	if concreteType.Kind() == reflect.Ptr && concreteType.Elem().Kind() == reflect.Struct {
		targetType = concreteType.Elem().String()
	} else if concreteType.Kind() == reflect.Func {
		targetType = "function"
	} else {
		targetType = concreteType.String()
	}

	c.bindings[key] = ServiceBinding{
		Name:      key,
		Interface: concreteType.String(),
		Target:    targetType,
		Tags:      []string{},
	}
}

// Singleton binds a service to the container as a singleton
func (c *Container) Singleton(key string, concrete interface{}) {
	c.lock.Lock()
	defer c.lock.Unlock()

	concreteType := reflect.TypeOf(concrete)
	targetType := ""

	// Handle different types properly
	if concreteType.Kind() == reflect.Ptr && concreteType.Elem().Kind() == reflect.Struct {
		targetType = concreteType.Elem().String()
	} else if concreteType.Kind() == reflect.Func {
		targetType = "function"
	} else {
		targetType = concreteType.String()
	}

	c.bindings[key] = ServiceBinding{
		Name:      key,
		Interface: concreteType.String(),
		Target:    targetType,
		Tags:      []string{"shared"},
	}
}

// Make resolves a service from the container
func (c *Container) Make(key string) (interface{}, error) {
	c.lock.RLock()
	binding, exists := c.bindings[key]
	c.lock.RUnlock()

	if !exists {
		return nil, fmt.Errorf("binding not found for %s", key)
	}

	// Check if the service is shared and already instantiated
	var service interface{}
	var err error

	if contains(binding.Tags, "shared") {
		c.lock.Lock()
		defer c.lock.Unlock()

		if service, exists = c.services[key]; exists {
			return service, nil
		}

		// Create a new instance if not exists
		service, err = c.resolve(key, binding)
		if err != nil {
			return nil, err
		}

		// Cache the shared instance
		c.services[key] = service
	} else {
		// Create a new instance each time for non-shared bindings
		service, err = c.resolve(key, binding)
		if err != nil {
			return nil, err
		}
	}

	return service, nil
}

// contains checks if a string is present in a slice
func contains(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}

// resolve resolves a service from the container
func (c *Container) resolve(key string, binding ServiceBinding) (interface{}, error) {
	// For now, we'll store the concrete instance/factory in the binding's target
	// This is a simplified approach - in a real container you'd have better factory support
	return nil, fmt.Errorf("binding resolution not fully implemented for key: %s", key)
}

// resolveInstance resolves an instance from the container
func (c *Container) resolveInstance(key string, concrete interface{}) (interface{}, error) {
	concreteType := reflect.TypeOf(concrete)

	// If it's a pointer to a struct, we need to create a new instance
	if concreteType.Kind() == reflect.Ptr {
		concreteType = concreteType.Elem()
	}

	// Check if the type is a function or interface
	if concreteType.Kind() != reflect.Struct {
		return concrete, nil
	}

	// Create a new instance of the concrete type
	instance := reflect.New(concreteType).Interface()

	// If it's a pointer to a struct, we need to create a new instance
	if concreteType.Kind() == reflect.Ptr {
		concreteType = concreteType.Elem()
	}

	// Get all fields that need to be injected
	// This is a simplified implementation - in a real implementation we'd use reflection
	// to automatically inject dependencies based on constructor parameters or tags
	return instance, nil
}

// Has checks if a service has been bound to the container
func (c *Container) Has(key string) bool {
	c.lock.RLock()
	defer c.lock.RUnlock()
	_, exists := c.bindings[key]
	return exists
}

// Instance sets a shared instance in the container
func (c *Container) Instance(key string, instance interface{}) {
	c.lock.Lock()
	defer c.lock.Unlock()

	c.services[key] = instance
}
