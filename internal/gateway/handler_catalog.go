package gateway

import (
	"strconv"

	"github.com/gin-gonic/gin"
	pb "minimall-protocol/gen/go/pb"
)

func (h *Handler) createCategory(c *gin.Context) {
	var body struct {
		CategoryID string `json:"categoryID"`
		Name       string `json:"name"`
		ParentID   string `json:"parentID"`
		SortOrder  int32  `json:"sortOrder"`
	}
	if !bindJSON(c, &body) {
		return
	}
	resp, err := h.clients.Product.CreateCategory(c.Request.Context(), &pb.CreateCategoryRequest{
		CategoryId: body.CategoryID, Name: body.Name, ParentId: body.ParentID, SortOrder: body.SortOrder,
	})
	respondPB(c, resp, err)
}

func (h *Handler) listCategories(c *gin.Context) {
	resp, err := h.clients.Product.ListCategories(c.Request.Context(), &pb.Empty{})
	respondPB(c, resp, err)
}

func (h *Handler) createBrand(c *gin.Context) {
	var body struct {
		BrandID string `json:"brandID"`
		Name    string `json:"name"`
	}
	if !bindJSON(c, &body) {
		return
	}
	resp, err := h.clients.Product.CreateBrand(c.Request.Context(), &pb.CreateBrandRequest{
		BrandId: body.BrandID, Name: body.Name,
	})
	respondPB(c, resp, err)
}

func (h *Handler) listBrands(c *gin.Context) {
	resp, err := h.clients.Product.ListBrands(c.Request.Context(), &pb.Empty{})
	respondPB(c, resp, err)
}

func (h *Handler) createSpu(c *gin.Context) {
	var body struct {
		SpuID       string `json:"spuID"`
		Title       string `json:"title"`
		CategoryID  string `json:"categoryID"`
		BrandID     string `json:"brandID"`
		Description string `json:"description"`
		Status      string `json:"status"`
	}
	if !bindJSON(c, &body) {
		return
	}
	resp, err := h.clients.Product.CreateSpu(c.Request.Context(), &pb.CreateSpuRequest{
		SpuId: body.SpuID, Title: body.Title, CategoryId: body.CategoryID,
		BrandId: body.BrandID, Description: body.Description, Status: body.Status,
	})
	respondPB(c, resp, err)
}

func (h *Handler) listSpus(c *gin.Context) {
	q := &pb.SpuQuery{
		CategoryId: c.Query("categoryID"),
		BrandId:    c.Query("brandID"),
		Status:     c.Query("status"),
	}
	if p := c.Query("page"); p != "" {
		if n, err := strconv.Atoi(p); err == nil {
			q.Page = int32(n)
		}
	}
	if ps := c.Query("pageSize"); ps != "" {
		if n, err := strconv.Atoi(ps); err == nil {
			q.PageSize = int32(n)
		}
	}
	resp, err := h.clients.Product.ListSpus(c.Request.Context(), q)
	respondPB(c, resp, err)
}

func (h *Handler) getSpu(c *gin.Context) {
	resp, err := h.clients.Product.GetSpu(c.Request.Context(), &pb.GetSpuRequest{SpuId: c.Param("spuID")})
	respondPB(c, resp, err)
}

func (h *Handler) listSkusBySpu(c *gin.Context) {
	resp, err := h.clients.Product.ListSkusBySpu(c.Request.Context(), &pb.ListSkusBySpuRequest{SpuId: c.Param("spuID")})
	respondPB(c, resp, err)
}

func (h *Handler) createSku(c *gin.Context) {
	var body struct {
		SkuID  string `json:"skuID"`
		SpuID  string `json:"spuID"`
		Spec   string `json:"spec"`
		Price  int64  `json:"price"`
		Status string `json:"status"`
	}
	if !bindJSON(c, &body) {
		return
	}
	resp, err := h.clients.Product.CreateSku(c.Request.Context(), &pb.CreateSkuRequest{
		SkuId: body.SkuID, SpuId: body.SpuID, Spec: body.Spec, Price: body.Price, Status: body.Status,
	})
	respondPB(c, resp, err)
}

func (h *Handler) getSku(c *gin.Context) {
	resp, err := h.clients.Product.GetSku(c.Request.Context(), &pb.GetSkuRequest{SkuId: c.Param("skuID")})
	respondPB(c, resp, err)
}

func (h *Handler) updateSkuStatus(c *gin.Context) {
	var body struct {
		Status string `json:"status"`
	}
	if !bindJSON(c, &body) {
		return
	}
	resp, err := h.clients.Product.UpdateSkuStatus(c.Request.Context(), &pb.UpdateSkuStatusRequest{
		SkuId: c.Param("skuID"), Status: body.Status,
	})
	respondPB(c, resp, err)
}

func (h *Handler) createProduct(c *gin.Context) {
	var body struct {
		ProductID  string `json:"productID"`
		Name       string `json:"name"`
		Price      int64  `json:"price"`
		CategoryID string `json:"categoryID"`
		BrandID    string `json:"brandID"`
		Spec       string `json:"spec"`
	}
	if !bindJSON(c, &body) {
		return
	}
	resp, err := h.clients.Product.CreateProduct(c.Request.Context(), &pb.CreateProductRequest{
		ProductId: body.ProductID, Name: body.Name, Price: body.Price,
		CategoryId: body.CategoryID, BrandId: body.BrandID, Spec: body.Spec,
	})
	respondPB(c, resp, err)
}

func (h *Handler) listProducts(c *gin.Context) {
	q := &pb.ListProductsQuery{
		CategoryId: c.Query("categoryID"),
		BrandId:    c.Query("brandID"),
		Status:     c.Query("status"),
	}
	if p := c.Query("page"); p != "" {
		if n, err := strconv.Atoi(p); err == nil {
			q.Page = int32(n)
		}
	}
	if ps := c.Query("pageSize"); ps != "" {
		if n, err := strconv.Atoi(ps); err == nil {
			q.PageSize = int32(n)
		}
	}
	resp, err := h.clients.Product.ListProducts(c.Request.Context(), q)
	respondPB(c, resp, err)
}

func (h *Handler) getProduct(c *gin.Context) {
	resp, err := h.clients.Product.GetProduct(c.Request.Context(), &pb.GetProductRequest{ProductId: c.Param("productID")})
	respondPB(c, resp, err)
}

func (h *Handler) listProductRatings(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	resp, err := h.clients.Rating.ListProductRatings(c.Request.Context(), &pb.ListProductRatingsQuery{
		ProductId: c.Param("productID"),
		Page:      int32(page),
		PageSize:  int32(pageSize),
	})
	respondPB(c, resp, err)
}

func (h *Handler) getProductImageUploadURL(c *gin.Context) {
	resp, err := h.clients.Product.GetImageUploadURL(c.Request.Context(), &pb.GetProductRequest{ProductId: c.Param("productID")})
	respondPB(c, resp, err)
}

func (h *Handler) confirmProductImage(c *gin.Context) {
	var body struct {
		ObjectKey string `json:"objectKey"`
	}
	if !bindJSON(c, &body) {
		return
	}
	resp, err := h.clients.Product.ConfirmProductImage(c.Request.Context(), &pb.ConfirmProductImageRequest{
		ProductId: c.Param("productID"), ObjectKey: body.ObjectKey,
	})
	respondPB(c, resp, err)
}

func setupCatalogRoutes(r *gin.Engine, protected *gin.RouterGroup, requireAdmin gin.HandlerFunc, h *Handler) {
	r.POST("/categories", h.createCategory)
	r.GET("/categories", h.listCategories)
	r.POST("/brands", h.createBrand)
	r.GET("/brands", h.listBrands)
	r.POST("/spus", h.createSpu)
	r.GET("/spus", h.listSpus)
	r.GET("/spus/:spuID", h.getSpu)
	r.GET("/spus/:spuID/skus", h.listSkusBySpu)
	r.POST("/skus", h.createSku)
	r.GET("/skus/:skuID", h.getSku)
	r.PATCH("/skus/:skuID/status", h.updateSkuStatus)

	// Legacy sellable API: product_id == sku_id
	r.POST("/products", requireAdmin, h.createProduct)
	r.GET("/products", h.listProducts)
	r.GET("/storefront/home", h.storefrontHome)
	r.GET("/storefront/products", h.storefrontProducts)
	r.GET("/products/:productID", h.getProduct)
	r.GET("/products/:productID/ratings", h.listProductRatings)
	protected.POST("/products/:productID/image/upload-url", h.getProductImageUploadURL)
	protected.POST("/products/:productID/image/confirm", h.confirmProductImage)
}
