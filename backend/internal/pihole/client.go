package pihole

import (
	"fmt"
	"net/http"
)

type Client struct {
	BaseURL string
	APIKey  string
}

func (c *Client) Disable(seconds int) error {
	url := fmt.Sprintf("%s/admin/api.php?disable=%d&auth=%s",
		c.BaseURL, seconds, c.APIKey)

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}
