package main

import (
	"flowtaks/src/db"
	"flowtaks/src/script"
	"fmt"
	"github.com/gin-gonic/gin"
	// "github.com/joho/godotenv"
	"log"
	"net/http"
	"os"
)

func TestAll(c *gin.Context) {
	SMTP, err := script.TestSMTP()
	if err != nil {
		fmt.Println("STMP Failed", err)
	}
	AI, err := script.TestOpenAI()
	if err != nil {
		fmt.Println("AI Failed ", err)
	}
	OAUTH, err := script.TestGoogleOAuth()
	if err != nil {
		fmt.Println("OAUTH failed", err)
	}
	DB, err := db.ConnectDatabase()
	if err != nil {
		fmt.Println("DATABSE FAILED", err)
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Health status of the External APIs and DB",
		"SMTP":    SMTP,
		"AI":      AI,
		"OAUTH":   OAUTH,
		"DB":      DB,
	})
}

func main() {
	// err := godotenv.Load()
	// err := godotenv.Load()
	// if err != nil {
	// 	log.Println(".env file not found; using environment variables")
	// }
	router := gin.Default()
	// default page
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Flowtaks API",
		})
	})
	router.GET("/health", TestAll)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}

}
