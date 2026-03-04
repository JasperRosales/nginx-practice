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
	// In-memory payment store
	payments = []Payment{
		{ID: 1, UserID: 1, OrderID: 1, Amount: 100.00, Method: "credit_card", Status: "completed", CreatedAt: time.Now()},
		{ID: 2, UserID: 1, OrderID: 2, Amount: 200.00, Method: "paypal", Status: "completed", CreatedAt: time.Now()},
		{ID: 3, UserID: 2, OrderID: 3, Amount: 150.00, Method: "credit_card", Status: "pending", CreatedAt: time.Now()},
	}
	mu            sync.RWMutex
	nextPaymentID = 4
	jwtSecret     = []byte(os.Getenv("JWT_SECRET"))
	cookieName    = "token"
)

// Payment model
type Payment struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	OrderID   int       `json:"order_id"`
	Amount    float64   `json:"amount"`
	Method    string    `json:"method"`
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

// POST /payments - Create a new payment (protected)
func createPayment(c *gin.Context) {
	var newPayment Payment
	if err := c.ShouldBindJSON(&newPayment); err != nil {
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

	newPayment.ID = nextPaymentID
	newPayment.UserID = userID.(int)
	newPayment.Status = "pending"
	newPayment.CreatedAt = time.Now()
	nextPaymentID++
	payments = append(payments, newPayment)

	c.JSON(http.StatusCreated, gin.H{"message": "Payment created successfully", "payment": newPayment})
}

// GET /payments - Get all payments (protected)
func getPayments(c *gin.Context) {
	mu.RLock()
	defer mu.RUnlock()

	// Get user_id from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Filter payments by user_id
	var userPayments []Payment
	for _, p := range payments {
		if p.UserID == userID.(int) {
			userPayments = append(userPayments, p)
		}
	}

	c.JSON(http.StatusOK, gin.H{"payments": userPayments})
}

// GET /payments/:id - Get payment by ID (protected)
func getPaymentByID(c *gin.Context) {
	id := c.Param("id")
	var paymentID int
	_, err := fmt.Sscanf(id, "%d", &paymentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment ID"})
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

	for _, p := range payments {
		if p.ID == paymentID && p.UserID == userID.(int) {
			c.JSON(http.StatusOK, gin.H{"payment": p})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
}

// PUT /payments/:id - Update payment (protected)
func updatePayment(c *gin.Context) {
	id := c.Param("id")
	var paymentID int
	_, err := fmt.Sscanf(id, "%d", &paymentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment ID"})
		return
	}

	var updateData struct {
		Method string `json:"method"`
		Status string `json:"status"`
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

	for i, p := range payments {
		if p.ID == paymentID && p.UserID == userID.(int) {
			if updateData.Method != "" {
				payments[i].Method = updateData.Method
			}
			if updateData.Status != "" {
				payments[i].Status = updateData.Status
			}
			c.JSON(http.StatusOK, gin.H{"message": "Payment updated successfully", "payment": payments[i]})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
}

// DELETE /payments/:id - Delete payment (protected)
func deletePayment(c *gin.Context) {
	id := c.Param("id")
	var paymentID int
	_, err := fmt.Sscanf(id, "%d", &paymentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment ID"})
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

	for i, p := range payments {
		if p.ID == paymentID && p.UserID == userID.(int) {
			payments = append(payments[:i], payments[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "Payment deleted successfully"})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
}

func main() {
	r := gin.Default()

	// Protected routes (all payment operations require authentication)
	protected := r.Group("/")
	protected.Use(AuthMiddleware())
	{
		protected.POST("/payments", createPayment)
		protected.GET("/payments", getPayments)
		protected.GET("/payments/:id", getPaymentByID)
		protected.PUT("/payments/:id", updatePayment)
		protected.DELETE("/payments/:id", deletePayment)
	}

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "payment"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}
	r.Run(":" + port)
}
