package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// Create a new fiber app
	app := fiber.New()

	// Define a route for the root URL
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Bingo!")
	})
	// Define a route for /hello that accepts a name query parameter
	app.Get("/hello", func(c *fiber.Ctx) error {
		name := c.Query("name", "Anik")
		return c.JSON(fiber.Map{
			"status":      "success",
			"status_code": 200,
			"data":        fmt.Sprintf("Hello, %s!", name),
		})
	})

	// GET /users/123 (path param)
	app.Get("/users/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		return c.JSON(fiber.Map{
			"user_id": id,
		})
	})

	app.Post("/users", func(c *fiber.Ctx) error {
		type User struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		}

		var body User
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status":      "failed",
				"status_code": 400,
				"message":     "Cannot parse JSON",
			})
		}
		// Here you would normally save to DB
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"status":      "success",
			"status_code": 201,
			"message":     "User created",
			"data":        body,
		})
	})

	app.Put("/users/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		type UpdateUser struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		}

		var body UpdateUser

		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status":      "Cannot parse JSON",
				"status_code": 400,
				"message":     err.Error(),
			})
		}
		// Here you would normally update the user in DB
		return c.JSON(fiber.Map{
			"status":      "success",
			"status_code": 200,
			"message":     fmt.Sprintf("User %s updated", id),
			"data":        body,
		})
	})

	app.Delete("users/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		return c.JSON(fiber.Map{
			"message": "User Deleted",
			"id":      id,
		})
	})

	app.Static("/static", "./public")

	fmt.Println("Server is running on http://localhost:8008")
	if err := app.Listen(":8008"); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
