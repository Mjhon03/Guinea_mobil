//go:build tools

package deps

import (
	_ "github.com/gofiber/fiber/v2"
	_ "github.com/golang-migrate/migrate/v4"
	_ "github.com/streadway/amqp"
	_ "github.com/stretchr/testify/assert"
	_ "gorm.io/driver/postgres"
	_ "gorm.io/gorm"
)
