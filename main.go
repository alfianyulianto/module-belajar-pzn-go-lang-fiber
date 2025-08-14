package main

import (
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/mustache/v2"
	"time"
)

func main() {
	var app *fiber.App = fiber.New(
		// INFO: di dalam fiber.New() terdapat paramete fiber.Config
		fiber.Config{
			IdleTimeout:  5 * time.Second, // waktu tunggu untuk ke request selanjutnya
			ReadTimeout:  5 * time.Second, // durasi untuk menulis response
			WriteTimeout: 5 * time.Second, // durasi untuk membaca full request termasu body

			//INFO: Pre Fork
			Prefork: true, // untuk menjalankan beberapa aplikasi Fiber dalam port yang sama

			//INFO: Template Engine
			Views: mustache.New("./template", ".mustache"),
		},
	)

	//INFO: Middleware
	app.Use(func(ctx *fiber.Ctx) error {
		fmt.Println("I'm middleware before processing request")
		err := ctx.Next()
		fmt.Println("I'm middleware after processing request")
		return err
	})
	app.Use("/api", func(ctx *fiber.Ctx) error {
		fmt.Println("I'm middleware before prefix /api processing request")
		err := ctx.Next()
		fmt.Println("I'm middleware after prefix /api processing request")
		return err
	})

	//INFO: Routing
	app.Get("/", func(ctx *fiber.Ctx) error {
		return ctx.SendString("Hello, World In Fiber Web Framework")
	})
	app.Get("/api/hello", func(ctx *fiber.Ctx) error {
		return ctx.SendString("Hello, World With Prefix API")
	})

	//INFO: Pre Fork
	if fiber.IsChild() {
		fmt.Println("I'm child process")
	} else {
		fmt.Println("I'm parent process")
	}

	//INFO: Template Engin
	app.Get("/template", func(ctx *fiber.Ctx) error {
		//INFO: fiber.Map{} merupakan alias dari map[string]interface{}
		return ctx.Render("index", fiber.Map{
			"title":   "Hello Title",
			"header":  "Hello Header",
			"content": "Hello Content",
		})
	})

	err := app.Listen(":3000")
	if err != nil {
		panic(err)
	}

}
