package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/karthiknadar1204/go-todo/initializers"
	"github.com/karthiknadar1204/go-todo/models"
)

func CreateBlog(c *fiber.Ctx) error {
	var payload models.BlogInput
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "fail", "message": err.Error()})
	}
	newBlog := models.Blog{
		Title:       payload.Title,
		Description: payload.Description,
		Image:       payload.Image,
		UserID:      c.Locals("user").(uint),
	}
	result := initializers.DB.Create(&newBlog)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "fail", "message": "Failed to create blog"})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"status": "success", "blog": newBlog})
}

func GetAllBlogs(c *fiber.Ctx) error{
	var blogs []models.Blog
	result := initializers.DB.Preload("User").Find(&blogs)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status":"fail","message":"Failed to get blogs"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status":"success","blogs":blogs})
}

func GetBlogById(c *fiber.Ctx) error{
	var blog models.Blog
	result := initializers.DB.Preload("User").First(&blog, c.Params("id"))
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status":"fail","message":"Failed to get blog"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status":"success","blog":blog})
}

func UpdateBlog(c *fiber.Ctx) error{
	var payload models.BlogInput
	if err:=c.BodyParser(&payload); err!=nil{
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status":"fail","message":err.Error()})
	}
	var blog models.Blog
	result := initializers.DB.First(&blog, c.Params("id"))
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status":"fail","message":"Failed to update blog"})
	}
	blog.Title = payload.Title
	blog.Description = payload.Description
	blog.Image = payload.Image
	result = initializers.DB.Save(&blog)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status":"fail","message":"Failed to update blog"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status":"success","blog":blog})
}

func DeleteBlog(c *fiber.Ctx) error{
	var blog models.Blog
	result := initializers.DB.First(&blog, c.Params("id"))
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status":"fail","message":"Failed to delete blog"})
	}
	result = initializers.DB.Delete(&blog)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status":"fail","message":"Failed to delete blog"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status":"success","message":"Blog deleted successfully"})
}