package handlers

import (
	"github.com/gofiber/fiber/v2"
	"go.etcd.io/bbolt"
	"kahama-eye-care/models"
)

type ProductHandler struct {
	db *bbolt.DB
}

func NewProductHandler(db *bbolt.DB) *ProductHandler {
	return &ProductHandler{db: db}
}

func (h *ProductHandler) RegisterRoutes(router fiber.Router) {
	// Public catalog endpoints
	router.Get("/catalog", h.GetCatalog)
	// Admin endpoints (basic CRUD)
	admin := router.Group("/admin")
	admin.Post("/products", h.CreateProduct)
	admin.Get("/products", h.ListProducts)
	admin.Get("/products/:id", h.GetProduct)
	admin.Put("/products/:id", h.UpdateProduct)
	admin.Delete("/products/:id", h.DeleteProduct)
}

type CreateProductReq struct {
	SKU         string           `json:"sku"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Category    string           `json:"category"`
	Images      []string         `json:"images"`
	Stock       int              `json:"stock"`
	Price       models.PriceTiers `json:"price"`
}

func (h *ProductHandler) CreateProduct(c *fiber.Ctx) error {
	var req CreateProductReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}
	p := &models.Product{
		SKU:         req.SKU,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		Images:      req.Images,
		Stock:       req.Stock,
		Price:       req.Price,
	}
	if err := p.Save(h.db); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to save"})
	}
	return c.Status(fiber.StatusCreated).JSON(p)
}

func (h *ProductHandler) ListProducts(c *fiber.Ctx) error {
	category := c.Query("category")
	items, err := models.GetAllProducts(h.db, category)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list"})
	}
	return c.JSON(items)
}

func (h *ProductHandler) GetProduct(c *fiber.Ctx) error {
	id := c.Params("id")
	p, err := models.GetProduct(h.db, id)
	if err != nil {
		if err == models.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch"})
	}
	return c.JSON(p)
}

func (h *ProductHandler) UpdateProduct(c *fiber.Ctx) error {
	id := c.Params("id")
	p, err := models.GetProduct(h.db, id)
	if err != nil {
		if err == models.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch"})
	}
	var req CreateProductReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}
	p.SKU = req.SKU
	p.Name = req.Name
	p.Description = req.Description
	p.Category = req.Category
	p.Images = req.Images
	p.Stock = req.Stock
	p.Price = req.Price
	if err := p.Save(h.db); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update"})
	}
	return c.JSON(p)
}

func (h *ProductHandler) DeleteProduct(c *fiber.Ctx) error {
	id := c.Params("id")
	return h.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("products"))
		if b == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "bucket missing"})
		}
		if err := b.Delete([]byte(id)); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete"})
		}
		return c.SendStatus(fiber.StatusNoContent)
	})
}

// GetCatalog returns products with price resolved based on role
func (h *ProductHandler) GetCatalog(c *fiber.Ctx) error {
	role := c.Query("role", "individual")
	category := c.Query("category")
	items, err := models.GetAllProducts(h.db, category)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list"})
	}
	// Resolve price per role

type CatalogItem struct {
	ID          string  `json:"id"`
	SKU         string  `json:"sku"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Image       string  `json:"image"`
	Stock       int     `json:"stock"`
	Price       float64 `json:"price"`
}
	response := make([]CatalogItem, 0, len(items))
	for _, p := range items {
		price := p.Price.Retail
		if role == string(models.RoleDoctor) {
			price = p.Price.Professional
		} else if role == string(models.RoleFacility) {
			price = p.Price.Wholesale
		}
		img := ""
		if len(p.Images) > 0 { img = p.Images[0] }
		response = append(response, CatalogItem{
			ID: p.ID,
			SKU: p.SKU,
			Name: p.Name,
			Description: p.Description,
			Category: p.Category,
			Image: img,
			Stock: p.Stock,
			Price: price,
		})
	}
	return c.JSON(response)
}