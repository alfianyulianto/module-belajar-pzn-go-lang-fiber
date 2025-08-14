package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/mustache/v2"
	"github.com/stretchr/testify/assert"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var app = fiber.New()

// INFO: Routing
func TestRoutingHelloWorld(t *testing.T) {
	app.Get("/", func(ctx *fiber.Ctx) error {
		return ctx.SendString("Hello, World In Fiber Web Framework")
	})

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello, World In Fiber Web Framework", string(bytes))
}

//INFO: Ctx (Context)

func TestCtx(t *testing.T) {
	app.Get("/hello", func(ctx *fiber.Ctx) error {
		//INFO: ctx.Query untuk mendapatkan key dari sebuah paths
		name := ctx.Query("name", "Guest")
		return ctx.SendString("Hello " + name)
	})

	request := httptest.NewRequest(http.MethodGet, "/hello", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello Guest", string(bytes))

	//INFO:------------------------------------------------------------------------------
	request = httptest.NewRequest(http.MethodGet, "/hello?name=Alfian", nil)
	response, err = app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err = io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello Alfian", string(bytes))
}

// INFO: HTTP Request
func TestHTTPRequest(t *testing.T) {
	app.Get("/request", func(ctx *fiber.Ctx) error {
		//INFO: untuk menadapatkan data dari Header
		firstName := ctx.Get("firstName")

		//INFO: untuk mendapatkan data dari Cookie
		lastName := ctx.Cookies("lastName")
		return ctx.SendString("Hello " + firstName + " " + lastName)
	})

	request := httptest.NewRequest(http.MethodGet, "/request", nil)
	request.Header.Set("firstName", "Alfian")                            // untuk menambahkan Header
	request.AddCookie(&http.Cookie{Name: "lastName", Value: "Yulianto"}) // untuk menambahkan cookie
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello Alfian Yulianto", string(bytes))
}

//INFO: Route Parameter

func TestRouteParameter(t *testing.T) {
	app.Get("/users/:userId/orders/:orderId", func(ctx *fiber.Ctx) error {
		//INFO: ctx.Params() untuk mengambil parameter via path URL
		userId := ctx.Params("userId")
		orderId := ctx.Params("orderId")
		return ctx.SendString("Get Order " + orderId + " From User " + userId)
	})

	request := httptest.NewRequest(http.MethodGet, "/users/alfian/orders/2", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Get Order 2 From User alfian", string(bytes))
}

//INFO: Request Form

func TestRequestForm(t *testing.T) {
	app.Post("/hello", func(ctx *fiber.Ctx) error {
		//INFO: ctx.FormValue() digunakan untuk mendapatkan nilai dari Form Request (body)
		name := ctx.FormValue("name")
		return ctx.SendString("Hello " + name)
	})

	body := strings.NewReader("name=Alfian")
	request := httptest.NewRequest(http.MethodPost, "/hello", body)

	//INFO: digunakan untuk menandai bahwa ini dikirim dalam bentuk Form
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello Alfian", string(bytes))

}

// INFO: Multipart Form
//
//go:embed source/contoh.txt
var contohFile []byte

func TestMultipartForm(t *testing.T) {
	app.Post("/upload", func(ctx *fiber.Ctx) error {
		//INFO: ctx.FormFile() untuk menagambil file dari Form
		file, err := ctx.FormFile("file")
		if err != nil {
			return err
		}

		//INFO: ctx.SaveFile() untuk menyipan file
		err = ctx.SaveFile(file, "./target/"+file.Filename)
		if err != nil {
			return err
		}

		return ctx.SendString("Success Upload")
	})

	//INFO: untuk membuat file
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	file, err := writer.CreateFormFile("file", "contoh.txt")
	assert.Nil(t, err)
	file.Write(contohFile)
	writer.Close()

	request := httptest.NewRequest(http.MethodPost, "/upload", body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Success Upload", string(bytes))
}

// INFO: Request Body
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func TestRequestBody(t *testing.T) {
	app.Post("/login", func(ctx *fiber.Ctx) error {
		//INFO: ctx.Body akan mengembalikan sebuah body
		body := ctx.Body() // balikannya sebuha []byte

		//INFO: konversi dari tipe data JSON ke tipe data Struct
		loginRequest := LoginRequest{}
		err := json.Unmarshal(body, &loginRequest)
		if err != nil {
			return err
		}

		return ctx.SendString("Success Login " + loginRequest.Username)
	})

	body := strings.NewReader(`{"username":"Alfian","password":"rahasia"}`)
	request := httptest.NewRequest(http.MethodPost, "/login", body)

	//INFO: mengriim data dalam bentuk JSON
	request.Header.Set("Content-Type", "application/json")

	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Success Login Alfian", string(bytes))
}

// INFO: Body Parser
type RegisterRequest struct {
	Username string `json:"username" xml:"username" form:"username"`
	Password string `json:"password" xml:"password" form:"password"`
	Name     string `json:"name" xml:"name" form:"name"`
}

func TestBodyParser(t *testing.T) {
	app.Post("/register", func(ctx *fiber.Ctx) error {
		registerRequest := &RegisterRequest{}
		err := ctx.BodyParser(registerRequest)
		if err != nil {
			return err
		}
		return ctx.SendString("Success Register " + registerRequest.Name)
	})

	body := strings.NewReader(`{"username":"Alfian","password":"rahasia", "name":"Alfian Yulianto"}`)
	request := httptest.NewRequest(http.MethodPost, "/register", body)
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Success Register Alfian Yulianto", string(bytes))

	//INFO:-----------------------------------------------------------------------
	body = strings.NewReader("username=Alfian&password=rahasia&name=Alfian Yulianto")
	request = httptest.NewRequest(http.MethodPost, "/register", body)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err = app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err = io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Success Register Alfian Yulianto", string(bytes))

	//INFO:-----------------------------------------------------------------------
	registerRequest := &RegisterRequest{Username: "Alfian", Password: "rahasia", Name: "Alfian Yulianto"}
	xmlByte, err := xml.Marshal(registerRequest)
	assert.Nil(t, err)
	request = httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(string(xmlByte)))
	request.Header.Set("Content-Type", "application/xml")
	response, err = app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err = io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Success Register Alfian Yulianto", string(bytes))
}

//INFO: HTTP Response

func TestHTTPResponse(t *testing.T) {
	app.Get("/user", func(ctx *fiber.Ctx) error {

		//INFO: fiber.Map merupakan alias ke map[string]interface{}
		return ctx.JSON(fiber.Map{
			"username": "Alfian",
			"name":     "Alfian Yulianto",
		})
	})

	request := httptest.NewRequest(http.MethodGet, "/user", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)

	//INFO: default JSON diurutkan berdasarkan key nya
	assert.Equal(t, `{"name":"Alfian Yulianto","username":"Alfian"}`, string(bytes))
}

// INFO: Download File
func TestDownloadFile(t *testing.T) {
	app.Get("/download", func(ctx *fiber.Ctx) error {
		return ctx.Download("./source/contoh.txt", "contoh.txt")
	})

	request := httptest.NewRequest(http.MethodGet, "/download", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Equal(t, "attachment; filename=\"contoh.txt\"", response.Header.Get("Content-Disposition"))

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "This is sample text", string(bytes))
}

func TestRoutingGroup(t *testing.T) {
	helloWorld := func(ctx *fiber.Ctx) error {
		return ctx.SendString("Hello World")
	}

	//INFO: variable api serta web ini mirip dengan fiber.App jadi kita bisa menggunakan method yang ada di dalamnya
	api := app.Group("/api")
	api.Get("/hello", helloWorld)
	api.Get("/world", helloWorld)

	web := app.Group("/web")
	web.Get("/hello", helloWorld)
	web.Get("/world", helloWorld)

	request := httptest.NewRequest(http.MethodGet, "/api/hello", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello World", string(bytes))
}

// INFO: Static
func TestStatic(t *testing.T) {
	app.Static("/public", "./source")

	request := httptest.NewRequest(http.MethodGet, "/public/contoh.txt", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "This is sample text", string(bytes))
}

//INFO: Error Handling

func TestErroHandling(t *testing.T) {
	app = fiber.New(
		fiber.Config{
			//INFO: untuk mamanage error, paramter kedua dari error yang dikirim olel fiber
			ErrorHandler: func(ctx *fiber.Ctx, err error) error {
				//INFO:ctx.Status untuk mengganti status error
				ctx.Status(fiber.StatusInternalServerError)
				return ctx.SendString("Error : " + err.Error())

			},
		})

	app.Get("/error", func(ctx *fiber.Ctx) error {
		return errors.New("ups")
	})

	request := httptest.NewRequest(http.MethodGet, "/error", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusInternalServerError, response.StatusCode)
	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Error : ups", string(bytes))
}

func TestTemplateEngineMustache(t *testing.T) {
	app = fiber.New(fiber.Config{
		Views: mustache.New("./template", ".mustache"),
	})

	app.Get("/view", func(ctx *fiber.Ctx) error {
		return ctx.Render("index", fiber.Map{
			"title":   "Hello Title",
			"header":  "Hello Header",
			"content": "Hello Content",
		})
	})

	request := httptest.NewRequest(http.MethodGet, "/view", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	fmt.Println(string(bytes))
	assert.Nil(t, err)
	assert.Contains(t, string(bytes), "Hello Title")
	assert.Contains(t, string(bytes), "Hello Header")
	assert.Contains(t, string(bytes), "Hello Content")
}

//INFO: HTTP Client

func TestHTTPClient(t *testing.T) {
	client := fiber.AcquireClient()
	defer fiber.ReleaseClient(client) // kembalikan ke pool

	//INFO: kita akan melakukan request ke example.com
	agent := client.Get("https://example.com/")
	status, response, errors := agent.String()
	fmt.Println(response)
	assert.Nil(t, errors)
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, response, "Example Domain")

}
