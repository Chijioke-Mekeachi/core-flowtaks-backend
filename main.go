package main

import (
	"flowtaks/src/db"
	"flowtaks/src/script"
	"fmt"
	"net/http"
	"log"
	"github.com/joho/godotenv"
	"github.com/gin-gonic/gin"
)



func TestAll(c *gin.Context){
	SMTP, err := script.TestSMTP()
	if err != nil{
		fmt.Println("STMP Failed", err)
	}
	AI, err := script.TestOpenAI()
	if err != nil{
		fmt.Println("AI Failed ", err)
	}
	OAUTH, err := script.TestGoogleOAuth()
	if err != nil{
		fmt.Println("OAUTH failed", err)
	}
	DB, err := db.ConnectDatabase()
	if err != nil{
		fmt.Println("DATABSE FAILED", err)
	}
	c.JSON(http.StatusOK, gin.H{
		"message":"Health status of the External APIs and DB",
		"SMTP": SMTP,
		"AI":AI,
		"OAUTH":OAUTH,
		"DB":DB,
	})
}



func main(){
	err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file:", err)
    }
	router := gin.Default()
	// default page
	router.GET("/", func (c * gin.Context){
		c.JSON(http.StatusOK, gin.H{
			"message":"Flowtaks API",
		})
	})
	router.GET("/health",TestAll)

	router.Run(":8000")

}