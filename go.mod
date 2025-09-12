module hertzframe

go 1.20

require (
	github.com/cloudwego/hertz v0.10.2
	github.com/spf13/viper v1.9.2
	github.com/gorilla/mux v1.8.0
	github.com/jinzhu/copier v1.7.0
	gorm.io/driver/mysql v1.6.0
	gorm.io/driver/postgres v1.6.0
	gorm.io/driver/sqlite v1.6.0
	gorm.io/gorm v1.30.5
)

replace (
	hertzframe/config => ./config
	hertzframe/providers => ./providers
	hertzframe/database => ./database
	hertzframe/middleware => ./middleware
)
