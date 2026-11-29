package script

import (
    "fmt"
    "net/smtp"
    "os"
)

func TestSMTP() (string, error) {
    email := os.Getenv("SMTP_USERNAME")
    password := os.Getenv("SMTP_PASSWORD")
    host := os.Getenv("SMTP_HOST")
    port := os.Getenv("SMTP_PORT")

    if email == "" || password == "" || host == "" || port == "" {
        return "", fmt.Errorf("SMTP environment variables are missing")
    }

    auth := smtp.PlainAuth("", email, password, host)

    message := []byte(
        "From: " + email + "\r\n" +
            "To: " + email + "\r\n" +
            "Subject: SMTP Connection Test\r\n" +
            "\r\n" +
            "SMTP is working successfully!",
    )

    err := smtp.SendMail(
        host+":"+port,
        auth,
        email,
        []string{email},
        message,
    )

    if err != nil {
        return "SMTP failed", err
    }

    return "SMTP connected successfully", nil
}