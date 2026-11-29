package script

import (
    "fmt"
    "net/http"
    "os"
    "strings"
    "time"
)

func TestOpenAI() (string, error) {
    apiKey := os.Getenv("OPENAI_API_KEY")

    if apiKey == "" {
        return "", fmt.Errorf("OPENAI_API_KEY environment variable is missing")
    }

    req, err := http.NewRequest(
        http.MethodGet,
        "https://api.openai.com/v1/models",
        nil,
    )
    if err != nil {
        return "", fmt.Errorf("OpenAI request error: %w", err)
    }

    req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiKey))

    client := &http.Client{
        Timeout: 15 * time.Second,
    }

    resp, err := client.Do(req)
    if err != nil {
        return "", fmt.Errorf("OpenAI connection failed: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return "", fmt.Errorf("OpenAI authentication failed: HTTP %s", resp.Status)
    }

    return "OpenAI API connected successfully", nil
}