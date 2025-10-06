package main

import (
	"log"
	// "gorm.io/gorm"
	// "gorm.io/driver/mysql"
	"github.com/gofiber/fiber/v2"
)


func main(){
	

	app := fiber.New()

	app.Get("/",func(c *fiber.Ctx) error {
		return c.SendString("Hello , World 😊")
	})

	log.Fatal(app.Listen(":8000"))
}