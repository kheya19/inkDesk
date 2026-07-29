package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

type Quote struct {
	Quote      string   `json:"quote"`
	Author     string   `json:"author"`
	Work       string   `json:"work"`
	Categories []string `json:"categories"`
}

// This is what we'll store in the database.
type QuoteResponse struct {
	Quote  string `json:"quote"`
	Author string `json:"author"`
}

func FetchQuote(category string) (*Quote, error) {
	url := fmt.Sprintf(
		"https://api.api-ninjas.com/v2/quotes?category=%s&limit=1&max_length=80",
		category,
	)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("X-Api-Key", os.Getenv("QUOTE_API_KEY"))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	log.Println("Status:", resp.Status)
	log.Println("Response Body:", string(body))

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var quotes []Quote
	if err := json.Unmarshal(body, &quotes); err != nil {
		return nil, err
	}

	if len(quotes) == 0 {
		return nil, fmt.Errorf("no quotes found")
	}

	return &quotes[0], nil
}
