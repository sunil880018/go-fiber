package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/basicauth"
)

type User struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func SignUp(c *fiber.Ctx) error {
	var user User
	if err := c.BodyParser(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "User signed up successfully",
		"user":    user.Email,
	})
}

func Login(c *fiber.Ctx) error {
	var user User
	if err := c.BodyParser(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if user.Email == "" || user.Password == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid email or password",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "User logged in successfully",
		"user":    user.Email,
	})
}

// Protected route (requires BasicAuth)
func GetUsers(c *fiber.Ctx) error {
	users := []string{"seema", "arun"}
	return c.JSON(fiber.Map{"users": users})
}

func main() {
	app := fiber.New()

	// Public routes
	app.Post("/signup", SignUp)
	app.Post("/login", Login)

	// Protected routes group
	protected := app.Group("/admin", basicauth.New(basicauth.Config{
		Users: map[string]string{
			"admin": "password", // 🔒 BasicAuth credentials username:password
		},
	}))

	protected.Get("/users", GetUsers)

	app.Listen(":3000")
}

// curl --location 'http://localhost:3000/admin/users' \
// --header 'Authorization: Basic YWRtaW46cGFzc3dvcmQ='
