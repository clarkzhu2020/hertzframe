package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"hertzframe/framework/cache"
	"hertzframe/framework/config"
	"hertzframe/framework/queue"
	"hertzframe/framework/redis"
	"hertzframe/framework/session"
)

// User represents a user model
type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

// Example job for queue demonstration
type WelcomeEmailJob struct {
	*queue.BaseJob
	UserID    int    `json:"user_id"`
	UserEmail string `json:"user_email"`
	UserName  string `json:"user_name"`
}

func NewWelcomeEmailJob(userID int, email, name string) *WelcomeEmailJob {
	return &WelcomeEmailJob{
		BaseJob:   queue.NewBaseJob("WelcomeEmailJob", "emails"),
		UserID:    userID,
		UserEmail: email,
		UserName:  name,
	}
}

func (job *WelcomeEmailJob) Handle() error {
	fmt.Printf("📧 Sending welcome email to %s (%s)\n", job.UserName, job.UserEmail)
	time.Sleep(1 * time.Second) // Simulate email sending
	fmt.Printf("✅ Welcome email sent to %s\n", job.UserName)
	return nil
}

func (job *WelcomeEmailJob) GetMaxRetries() int {
	return 3
}

// Example: Redis Services Usage with HertzFrame
func main() {
	fmt.Println("HertzFrame Redis Integration Examples")
	fmt.Println("====================================")

	// Initialize configuration
	config.Initialize()

	// Initialize Redis
	redisConfig := &redis.Config{
		Host:     "127.0.0.1",
		Port:     "6379",
		Password: "",
		Database: 0,
		PoolSize: 10,
	}

	err := redis.Initialize(redisConfig)
	if err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}

	// Run examples
	runRedisClientExamples()
	runCacheExamples()
	runQueueExamples()
	runSessionExamples()

	fmt.Println("\n✅ Redis integration examples completed!")
}

func runRedisClientExamples() {
	fmt.Println("\n1. Redis Client Examples:")
	ctx := context.Background()

	client := redis.GetClient()

	// Basic string operations
	fmt.Println("🔧 Basic String Operations:")
	err := client.Set(ctx, "greeting", "Hello, Redis!", 5*time.Minute)
	if err != nil {
		fmt.Printf("   ❌ Set error: %v\n", err)
	} else {
		fmt.Printf("   ✅ Set key 'greeting'\n")
	}

	value, err := client.Get(ctx, "greeting")
	if err != nil {
		fmt.Printf("   ❌ Get error: %v\n", err)
	} else {
		fmt.Printf("   📖 Got value: %s\n", value)
	}

	// Counter operations
	fmt.Println("\n🔢 Counter Operations:")
	count, err := client.Incr(ctx, "page_views")
	if err != nil {
		fmt.Printf("   ❌ Incr error: %v\n", err)
	} else {
		fmt.Printf("   📈 Page views: %d\n", count)
	}

	count, err = client.IncrBy(ctx, "page_views", 10)
	if err != nil {
		fmt.Printf("   ❌ IncrBy error: %v\n", err)
	} else {
		fmt.Printf("   📈 Page views after +10: %d\n", count)
	}

	// Hash operations
	fmt.Println("\n📋 Hash Operations:")
	_, err = client.HSet(ctx, "user:1001", "name", "John Doe", "email", "john@example.com")
	if err != nil {
		fmt.Printf("   ❌ HSet error: %v\n", err)
	} else {
		fmt.Printf("   ✅ Set user hash fields\n")
	}

	userData, err := client.HGetAll(ctx, "user:1001")
	if err != nil {
		fmt.Printf("   ❌ HGetAll error: %v\n", err)
	} else {
		fmt.Printf("   👤 User data: %+v\n", userData)
	}

	// List operations
	fmt.Println("\n📝 List Operations:")
	length, err := client.LPush(ctx, "tasks", "Task 1", "Task 2", "Task 3")
	if err != nil {
		fmt.Printf("   ❌ LPush error: %v\n", err)
	} else {
		fmt.Printf("   ✅ Added %d tasks to list\n", length)
	}

	task, err := client.RPop(ctx, "tasks")
	if err != nil {
		fmt.Printf("   ❌ RPop error: %v\n", err)
	} else {
		fmt.Printf("   📤 Popped task: %s\n", task)
	}
}

func runCacheExamples() {
	fmt.Println("\n2. Cache Service Examples:")
	ctx := context.Background()

	// Initialize memory cache for demo (Redis cache would be initialized by service provider)
	memoryDriver := cache.NewMemoryDriver("demo_cache")
	cache.Initialize(memoryDriver, "demo")

	// Basic caching
	fmt.Println("💾 Basic Caching:")
	user := User{
		ID:       123,
		Name:     "Alice Smith",
		Email:    "alice@example.com",
		Username: "alice_smith",
	}

	err := cache.Put(ctx, "user:123", user, 1*time.Hour)
	if err != nil {
		fmt.Printf("   ❌ Cache put error: %v\n", err)
	} else {
		fmt.Printf("   ✅ Cached user data\n")
	}

	var cachedUser User
	err = cache.Get(ctx, "user:123", &cachedUser)
	if err != nil {
		fmt.Printf("   ❌ Cache get error: %v\n", err)
	} else {
		fmt.Printf("   📖 Retrieved user: %s (%s)\n", cachedUser.Name, cachedUser.Email)
	}

	// Remember pattern
	fmt.Println("\n🧠 Remember Pattern:")
	userData, err := cache.Remember(ctx, "user:456", 30*time.Second, func() (interface{}, error) {
		fmt.Printf("   🔍 Fetching user from database...\n")
		// Simulate database fetch
		time.Sleep(100 * time.Millisecond)
		return User{
			ID:       456,
			Name:     "Bob Johnson",
			Email:    "bob@example.com",
			Username: "bob_johnson",
		}, nil
	})

	if err != nil {
		fmt.Printf("   ❌ Remember error: %v\n", err)
	} else if user, ok := userData.(User); ok {
		fmt.Printf("   💡 Remembered user: %s\n", user.Name)
	}

	// Second call should use cached data
	userData, err = cache.Remember(ctx, "user:456", 30*time.Second, func() (interface{}, error) {
		fmt.Printf("   🔍 This should not be called (cached)\n")
		return nil, nil
	})
	if err == nil {
		fmt.Printf("   🎯 Used cached data for user:456\n")
	}

	// Multiple operations
	fmt.Println("\n📦 Multiple Operations:")
	values := map[string]interface{}{
		"setting:theme":    "dark",
		"setting:language": "en",
		"setting:timezone": "UTC",
	}

	err = cache.PutMany(ctx, values, 10*time.Minute)
	if err != nil {
		fmt.Printf("   ❌ PutMany error: %v\n", err)
	} else {
		fmt.Printf("   ✅ Cached multiple settings\n")
	}

	keys := []string{"setting:theme", "setting:language", "setting:timezone"}
	results, err := cache.GetMany(ctx, keys)
	if err != nil {
		fmt.Printf("   ❌ GetMany error: %v\n", err)
	} else {
		fmt.Printf("   📋 Retrieved settings: %+v\n", results)
	}

	// Increment operations
	fmt.Println("\n🔢 Cache Increment Operations:")
	newValue, err := cache.Increment(ctx, "counter", 1)
	if err != nil {
		fmt.Printf("   ❌ Increment error: %v\n", err)
	} else {
		fmt.Printf("   📈 Counter value: %d\n", newValue)
	}

	newValue, err = cache.Increment(ctx, "counter", 5)
	if err != nil {
		fmt.Printf("   ❌ Increment error: %v\n", err)
	} else {
		fmt.Printf("   📈 Counter after +5: %d\n", newValue)
	}
}

func runQueueExamples() {
	fmt.Println("\n3. Queue Service Examples:")

	// Initialize memory queue for demo
	memoryDriver := queue.NewInMemoryDriver()
	queueInstance := queue.NewQueue(memoryDriver, "default")
	queue.InitializeWithManager(queueInstance)

	// Register job type
	queueInstance.RegisterJob(&WelcomeEmailJob{})

	fmt.Println("📬 Queue Operations:")

	// Create and dispatch jobs
	job1 := NewWelcomeEmailJob(1001, "alice@example.com", "Alice Smith")
	err := queue.Push(job1)
	if err != nil {
		fmt.Printf("   ❌ Dispatch error: %v\n", err)
	} else {
		fmt.Printf("   ✅ Dispatched welcome email job for Alice\n")
	}

	job2 := NewWelcomeEmailJob(1002, "bob@example.com", "Bob Johnson")
	err = queue.Push(job2)
	if err != nil {
		fmt.Printf("   ❌ Dispatch error: %v\n", err)
	} else {
		fmt.Printf("   ✅ Dispatched welcome email job for Bob\n")
	}

	// Delayed job
	job3 := NewWelcomeEmailJob(1003, "charlie@example.com", "Charlie Brown")
	err = queue.Later(2*time.Second, job3)
	if err != nil {
		fmt.Printf("   ❌ Later error: %v\n", err)
	} else {
		fmt.Printf("   ⏰ Scheduled delayed job for Charlie\n")
	}

	// Check queue size
	size, err := queue.Size("default")
	if err != nil {
		fmt.Printf("   ❌ Size error: %v\n", err)
	} else {
		fmt.Printf("   📊 Queue size: %d jobs\n", size)
	}

	// Start worker and process jobs
	fmt.Println("\n👷 Processing Jobs:")
	_ = queue.StartWorker("default", 1)

	// Wait a bit for jobs to process
	time.Sleep(4 * time.Second)

	// Stop worker
	queue.StopWorker("default")
	fmt.Printf("   🛑 Worker stopped\n")

	// Check final queue size
	size, err = queue.Size("default")
	if err != nil {
		fmt.Printf("   ❌ Size error: %v\n", err)
	} else {
		fmt.Printf("   📊 Final queue size: %d jobs\n", size)
	}
}

func runSessionExamples() {
	fmt.Println("\n4. Session Management Examples:")

	// Initialize memory session for demo
	memoryDriver := session.NewMemoryDriver()
	session.Initialize(memoryDriver, "hertzframe_session", 30*time.Minute)

	fmt.Println("🔐 Session Operations:")

	// Start a new session
	sess, err := session.Start("")
	if err != nil {
		fmt.Printf("   ❌ Session start error: %v\n", err)
		return
	}

	fmt.Printf("   ✅ Started session: %s\n", sess.ID())

	// Store session data
	sess.Put("user_id", 123)
	sess.Put("username", "alice_smith")
	sess.Put("email", "alice@example.com")
	sess.Put("login_time", time.Now())

	fmt.Printf("   📝 Stored user data in session\n")

	// Retrieve session data
	userID := sess.Get("user_id")
	username := sess.Get("username")
	fmt.Printf("   📖 Retrieved data - UserID: %v, Username: %v\n", userID, username)

	// Check if keys exist
	if sess.Has("user_id") {
		fmt.Printf("   ✅ User is logged in\n")
	}

	// Flash messages
	fmt.Println("\n💫 Flash Messages:")
	sess.Flash("success", "User profile updated successfully!")
	sess.Flash("info", "Welcome back, Alice!")

	// Get flash messages
	flashBag := sess.GetFlashBag()
	for key, value := range flashBag {
		fmt.Printf("   📢 Flash %s: %v\n", key, value)
	}

	// Session metadata
	fmt.Println("\n📋 Session Info:")
	fmt.Printf("   🆔 Session ID: %s\n", sess.ID())
	fmt.Printf("   🟢 Is Started: %v\n", sess.IsStarted())
	fmt.Printf("   ⏱️ Max Lifetime: %v\n", sess.GetMaxInactiveInterval())

	// Get all session data
	allData := sess.All()
	fmt.Printf("   📊 All session data: %+v\n", allData)

	// Save session
	err = sess.Save()
	if err != nil {
		fmt.Printf("   ❌ Session save error: %v\n", err)
	} else {
		fmt.Printf("   💾 Session saved successfully\n")
	}

	// Test session retrieval
	fmt.Println("\n🔄 Session Retrieval:")
	sameSess, err := session.Start(sess.ID())
	if err != nil {
		fmt.Printf("   ❌ Session retrieval error: %v\n", err)
	} else {
		retrievedUsername := sameSess.Get("username")
		fmt.Printf("   ✅ Retrieved session data - Username: %v\n", retrievedUsername)
	}

	// Session regeneration (security)
	fmt.Println("\n🔒 Security Operations:")
	oldID := sess.ID()
	err = sess.Regenerate()
	if err != nil {
		fmt.Printf("   ❌ Regenerate error: %v\n", err)
	} else {
		fmt.Printf("   🔄 Regenerated session ID: %s -> %s\n", oldID, sess.ID())
	}

	// Session cleanup
	fmt.Println("\n🧹 Session Cleanup:")
	sess.Forget("temp_data")
	fmt.Printf("   🗑️ Removed temporary data\n")

	// Session statistics
	manager := session.GetManager()
	sessionCount := manager.GetSessionCount()
	fmt.Printf("   📊 Active sessions: %d\n", sessionCount)
}
