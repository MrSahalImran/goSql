package main

import (
    "context"
    "database/sql"
    "fmt" 

    "github.com/gofiber/fiber/v2"

    "goSql/models"
   "github.com/aarondl/sqlboiler/v4/boil" 
    "github.com/aarondl/sqlboiler/v4/queries/qm"
)


func BookHandlers(route fiber.Router) {
   
    route.Get("/", func(c *fiber.Ctx) error {
        title := c.Query("title")
        status := c.Query("status")
        author := c.Query("author")
        year := c.QueryInt("year")

        userId := int(c.Locals("userId").(float64))

        queryMods := []qm.QueryMod{
            qm.Where(fmt.Sprintf("%s = ?", models.BookColumns.UserID), userId),
        }

        if title != "" {
            queryMods = append(queryMods, qm.Where(fmt.Sprintf("%s LIKE ?", models.BookColumns.Title), "%"+title+"%"))
        }
        if status != "" {
            queryMods = append(queryMods, qm.Where(fmt.Sprintf("%s = ?", models.BookColumns.Status), status))
        }
        if author != "" {
            queryMods = append(queryMods, qm.Where(fmt.Sprintf("%s = ?", models.BookColumns.Author), author))
        }
        if year != 0 {
            queryMods = append(queryMods, qm.Where(fmt.Sprintf("%s = ?", models.BookColumns.Year), year))
        }

        books, err := models.Books(queryMods...).All(context.Background(), DB)
        if err != nil {
           
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fmt.Sprintf("Failed to fetch books: %v", err.Error())})
        }

        return c.Status(fiber.StatusOK).JSON(books)
    })

    route.Get("/:id", func(c *fiber.Ctx) error {
        bookId, err := c.ParamsInt("id")
        if err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid book ID"})
        }
        userId := int(c.Locals("userId").(float64))
        
        book, err := models.Books(
            qm.Where(fmt.Sprintf("%s = ?", models.BookColumns.ID), bookId),
            qm.And(fmt.Sprintf("%s = ?", models.BookColumns.UserID), userId),
        ).One(context.Background(), DB)

        if err == sql.ErrNoRows {
            return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Book not found"})
        } else if err != nil {
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
        }

        return c.Status(fiber.StatusOK).JSON(book)
    })

    route.Post("/", func(c *fiber.Ctx) error {
        book := new(models.Book)
        book.UserID = int(c.Locals("userId").(float64)) // Set the user ID before parsing

        if err := c.BodyParser(book); err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
        }

        if book.Status == "" {
            book.Status = string(ToRead) 
        }


        err := book.Insert(context.Background(), DB, boil.Infer())
        
        if err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("Failed to insert book: %v", err.Error())})
        }
        
        return c.Status(fiber.StatusCreated).JSON(book)
    })

    route.Put("/:id", func(c *fiber.Ctx) error {
        bookId, err := c.ParamsInt("id")
        if err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid book ID"})
        }
        userId := int(c.Locals("userId").(float64))

        existingBook, err := models.Books(
            qm.Where(fmt.Sprintf("%s = ?", models.BookColumns.ID), bookId),
            qm.And(fmt.Sprintf("%s = ?", models.BookColumns.UserID), userId),
        ).One(context.Background(), DB)

        if err == sql.ErrNoRows {
            return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Book not found"})
        } else if err != nil {
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
        }

        var updates models.Book
        if err := c.BodyParser(&updates); err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
        }
        
    
        rowsAffected, err := updates.Update(context.Background(), DB, boil.Infer())
        
        if err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("Failed to update book: %v", err.Error())})
        }

        if rowsAffected == 0 {
             return c.Status(fiber.StatusNotModified).JSON(fiber.Map{"message": "No changes detected"})
        }
        
       
        existingBook.Title = updates.Title 
        existingBook.Status = updates.Status

        return c.Status(fiber.StatusOK).JSON(existingBook)
    })


    route.Delete("/:id", func(c *fiber.Ctx) error {
        bookId, err := c.ParamsInt("id")
        if err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid book ID"})
        }
        userId := int(c.Locals("userId").(float64))
    
        bookToDelete := models.Book{
            ID: bookId,
            UserID: userId,
        }

        rowsAffected, err := bookToDelete.Delete(context.Background(), DB)
        
        if err != nil {
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
        }
        
        if rowsAffected == 0 {
            return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Book not found or unauthorized"})
        }

        return c.SendStatus(fiber.StatusNoContent)
    })
}