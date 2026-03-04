package main

import (
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var (
	// In-memory order store
	orders = []Order{
		{ID: 1, UserID: 1, Product: "Product A", Amount: 100.00, Status: "pending", CreatedAt: time.Now()},
		{ID: 2, UserID: 1, Product: "Product B", Amount: 200.00, Status: "completed", CreatedAt: time.Now()},
		{ID: 3, UserID: 2, Product: "Product C", Amount: 150.00, Status: "pending", CreatedAt: time.Now()},
	}
	mu          sync.RWMutex
	nextOrderID = 4
	jwtSecret   = []byte(os.Getenv("JWT_SECRET"))
	cookieName  = "token"
)

// Order model
type Order struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Product   string    `json:"product"`
	Amount    float64   `json:"amount"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// Claims represents JWT claims
type Claims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// AuthMiddleware validates JWT token from cookie
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, err := c.Cookie(cookieName)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Set user info in context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}

// POST /orders - Create a new order (protected)
func createOrder(c *gin.Context) {
	var newOrder Order
	if err := c.ShouldBindJSON(&newOrder); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user_id from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	newOrder.ID = nextOrderID
	newOrder.UserID = userID.(int)
	newOrder.Status = "pending"
	newOrder.CreatedAt = time.Now()
	nextOrderID++
	orders = append(orders, newOrder)

	c.JSON(http.StatusCreated, gin.H{"message": "Order created successfully", "order": newOrder})
}

// GET /orders - Get all orders (protected)
func getOrders(c *gin.Context) {
	mu.RLock()
	defer mu.RUnlock()

	// Get user_id from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Filter orders by user_id
	var userOrders []Order
	for _, o := range orders {
		if o.UserID == userID.(int) {
			userOrders = append(userOrders, o)
		}
	}

	c.JSON(http.StatusOK, gin.H{"orders": userOrders})
}

// GET /orders/:id - Get order by ID (protected)
func getOrderByID(c *gin.Context) {
	id := c.Param("id")
	var orderID int
	_, err := fmt.Sscanf(id, "%d", &orderID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	mu.RLock()
	defer mu.RUnlock()

	// Get user_id from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	for _, o := range orders {
		if o.ID == orderID && o.UserID == userID.(int) {
			c.JSON(http.StatusOK, gin.H{"order": o})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
}

// PUT /orders/:id - Update order (protected)
func updateOrder(c *gin.Context) {
	id := c.Param("id")
	var orderID int
	_, err := fmt.Sscanf(id, "%d", &orderID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	var updateData struct {
		Product string  `json:"product"`
		Amount  float64 `json:"amount"`
		Status  string  `json:"status"`
	}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	// Get user_id from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	for i, o := range orders {
		if o.ID == orderID && o.UserID == userID.(int) {
			if updateData.Product != "" {
				orders[i].Product = updateData.Product
			}
			if updateData.Amount > 0 {
				orders[i].Amount = updateData.Amount
			}
			if updateData.Status != "" {
				orders[i].Status = updateData.Status
			}
			c.JSON(http.StatusOK, gin.H{"message": "Order updated successfully", "order": orders[i]})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
}

// DELETE /orders/:id - Delete order (protected)
func deleteOrder(c *gin.Context) {
	id := c.Param("id")
	var orderID int
	_, err := fmt.Sscanf(id, "%d", &orderID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	// Get user_id from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	for i, o := range orders {
		if o.ID == orderID && o.UserID == userID.(int) {
			orders = append(orders[:i], orders[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "Order deleted successfully"})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
}

func main() {
	r := gin.Default()

	// Protected routes (all order operations require authentication)
	protected := r.Group("/")
	protected.Use(AuthMiddleware())
	{
		protected.POST("/orders", createOrder)
		protected.GET("/orders", getOrders)
		protected.GET("/orders/:id", getOrderByID)
		protected.PUT("/orders/:id", updateOrder)
		protected.DELETE("/orders/:id", deleteOrder)
	}

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "order"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}
	r.Run(":" + port)
}
