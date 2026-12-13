package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"text/template"
)

// Generator untuk membuat boilerplate code
// Usage: go run cmd/generator.go <entity-name>

type EntityData struct {
	Name       string // User
	NameLower  string // user
	NamePlural string // users
}

const controllerTemplate = `package controllers

import (
	"spektra-backend/pkg"
	"spektra-backend/src/modules/services"
	"spektra-backend/src/dtos"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type {{.Name}}Controller struct {
	service services.{{.Name}}Service
}

func New{{.Name}}Controller(db *gorm.DB) *{{.Name}}Controller {
	return &{{.Name}}Controller{
		service: services.New{{.Name}}Service(db),
	}
}

func (ctrl *{{.Name}}Controller) GetAll(c *gin.Context) {
	pagination := pkg.GetPagination(c)
	
	items, total, err := ctrl.service.GetAll(pagination.Limit, pagination.Offset)
	if err != nil {
		pkg.InternalServerErrorResponse(c, "Failed to get {{.NameLower}}", err.Error())
		return
	}

	meta := pkg.PaginationMeta{
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		TotalRows:  total,
		TotalPages: pkg.CalculateTotalPages(total, pagination.Limit),
	}

	pkg.PaginatedSuccessResponse(c, "{{.Name}} retrieved successfully", items, meta)
}

func (ctrl *{{.Name}}Controller) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		pkg.BadRequestResponse(c, "Invalid ID", err.Error())
		return
	}

	item, err := ctrl.service.GetByID(uint(id))
	if err != nil {
		pkg.NotFoundResponse(c, "{{.Name}} not found")
		return
	}

	pkg.SuccessResponse(c, "{{.Name}} retrieved successfully", item)
}

func (ctrl *{{.Name}}Controller) Create(c *gin.Context) {
	var req dtos.Create{{.Name}}Request
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	if err := pkg.ValidateStruct(req); err != nil {
		pkg.ValidationErrorResponse(c, pkg.FormatValidationErrors(err))
		return
	}

	item, err := ctrl.service.Create(&req)
	if err != nil {
		pkg.InternalServerErrorResponse(c, "Failed to create {{.NameLower}}", err.Error())
		return
	}

	pkg.CreatedResponse(c, "{{.Name}} created successfully", item)
}

func (ctrl *{{.Name}}Controller) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		pkg.BadRequestResponse(c, "Invalid ID", err.Error())
		return
	}

	var req dtos.Update{{.Name}}Request
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	if err := pkg.ValidateStruct(req); err != nil {
		pkg.ValidationErrorResponse(c, pkg.FormatValidationErrors(err))
		return
	}

	item, err := ctrl.service.Update(uint(id), &req)
	if err != nil {
		pkg.InternalServerErrorResponse(c, "Failed to update {{.NameLower}}", err.Error())
		return
	}

	pkg.SuccessResponse(c, "{{.Name}} updated successfully", item)
}

func (ctrl *{{.Name}}Controller) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		pkg.BadRequestResponse(c, "Invalid ID", err.Error())
		return
	}

	if err := ctrl.service.Delete(uint(id)); err != nil {
		pkg.InternalServerErrorResponse(c, "Failed to delete {{.NameLower}}", err.Error())
		return
	}

	pkg.SuccessResponse(c, "{{.Name}} deleted successfully", nil)
}
`

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run cmd/generator.go <entity-name>")
	}

	entityName := os.Args[1]
	entityName = strings.Title(entityName)

	data := EntityData{
		Name:       entityName,
		NameLower:  strings.ToLower(entityName),
		NamePlural: strings.ToLower(entityName) + "s",
	}

	// Generate controller
	generateFile("src/modules/controllers", entityName, "controller", controllerTemplate, data)

	fmt.Println("✓ Files generated successfully!")
	fmt.Printf("  - src/modules/controllers/%s_controller.go\n", data.NameLower)
	fmt.Println("\nNext steps:")
	fmt.Println("  1. Create model in src/modules/models/")
	fmt.Println("  2. Create repository in src/modules/repositories/")
	fmt.Println("  3. Create service in src/modules/services/")
	fmt.Println("  4. Create DTOs in src/dtos/")
	fmt.Println("  5. Add routes in src/routes/routes.go")
}

func generateFile(dir, name, suffix, tmpl string, data EntityData) {
	filename := fmt.Sprintf("%s/%s_%s.go", dir, data.NameLower, suffix)

	t := template.Must(template.New(suffix).Parse(tmpl))

	file, err := os.Create(filename)
	if err != nil {
		log.Fatalf("Failed to create file: %v", err)
	}
	defer file.Close()

	if err := t.Execute(file, data); err != nil {
		log.Fatalf("Failed to execute template: %v", err)
	}
}
