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
	// In-memory user store (as per requirement: "database should be only a list")
	users = []User{
		{ID: 1, Username: "admin", Password: "admin123", Email: "admin@example.com"},
		{ID: 2, Username: "user", Password: "user123", Email: "user@example.com"},
	}
	mu          sync.RWMutex
	nextUserID  = 3
	jwtSecret   = []byte(os.Getenv("JWT_SECRET"))
	tokenExpiry = 24 * time.Hour
	cookieName  = "token"
)

// User model
type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
	Email    string `json:"email"`
}

// Claims represents JWT claims
type Claims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// GenerateToken creates a new JWT token
func GenerateToken(user User) (string, error) {
	claims := Claims{
		UserID:   user.ID,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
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

// POST /register - Register a new user
func register(c *gin.Context) {
	var newUser User
	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	// Check if username already exists
	for _, u := range users {
		if u.Username == newUser.Username {
			c.JSON(http.StatusConflict, gin.H{"error": "Username already exists"})
			return
		}
	}

	// Add new user
	newUser.ID = nextUserID
	nextUserID++
	users = append(users, newUser)

	c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully", "user_id": newUser.ID})
}

// POST /login - Login and get JWT token in cookie
func login(c *gin.Context) {
	var creds struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&creds); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mu.RLock()
	defer mu.RUnlock()

	// Find user
	var user User
	var found bool
	for _, u := range users {
		if u.Username == creds.Username && u.Password == creds.Password {
			user = u
			found = true
			break
		}
	}

	if !found {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Generate token
	token, err := GenerateToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// Set cookie
	c.SetCookie(cookieName, token, int(tokenExpiry.Seconds()), "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "Login successful", "username": user.Username})
}

// POST /logout - Clear JWT cookie
func logout(c *gin.Context) {
	c.SetCookie(cookieName, "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "Logout successful"})
}

// GET /users - Get all users (protected)
func getUsers(c *gin.Context) {
	mu.RLock()
	defer mu.RUnlock()

	// Return users without passwords
	var result []gin.H
	for _, u := range users {
		result = append(result, gin.H{
			"id":       u.ID,
			"username": u.Username,
			"email":    u.Email,
		})
	}

	c.JSON(http.StatusOK, gin.H{"users": result})
}

// GET /users/:id - Get user by ID (protected)
func getUserByID(c *gin.Context) {
	id := c.Param("id")
	var userID int
	_, err := fmt.Sscanf(id, "%d", &userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	mu.RLock()
	defer mu.RUnlock()

	for _, u := range users {
		if u.ID == userID {
			c.JSON(http.StatusOK, gin.H{
				"id":       u.ID,
				"username": u.Username,
				"email":    u.Email,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}

// PUT /users/:id - Update user (protected)
func updateUser(c *gin.Context) {
	id := c.Param("id")
	var userID int
	_, err := fmt.Sscanf(id, "%d", &userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var updateData struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	for i, u := range users {
		if u.ID == userID {
			if updateData.Email != "" {
				users[i].Email = updateData.Email
			}
			if updateData.Password != "" {
				users[i].Password = updateData.Password
			}
			c.JSON(http.StatusOK, gin.H{"message": "User updated successfully", "user": users[i]})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}

// DELETE /users/:id - Delete user (protected)
func deleteUser(c *gin.Context) {
	id := c.Param("id")
	var userID int
	_, err := fmt.Sscanf(id, "%d", &userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	for i, u := range users {
		if u.ID == userID {
			users = append(users[:i], users[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}

func main() {
	r := gin.Default()

	// Public routes
	r.POST("/register", register)
	r.POST("/login", login)
	r.POST("/logout", logout)

	// Protected routes
	protected := r.Group("/")
	protected.Use(AuthMiddleware())
	{
		protected.GET("/users", getUsers)
		protected.GET("/users/:id", getUserByID)
		protected.PUT("/users/:id", updateUser)
		protected.DELETE("/users/:id", deleteUser)
	}

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "user"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	r.Run(":" + port)
}
