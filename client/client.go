package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Client struct {
	client *http.Client
}

func NewClient() *Client {
	client := http.Client{}
	return &Client{
		client: &client,
	}
}

func (c *Client) GetForecast() (Forecast, error) {
	var forecast Forecast
	resp, err := c.client.Get("https://my.meteoblue.com/packages/basic-1h?lat=47.215912&lon=38.852879&apikey=vJoIMsRPVUd9HWEK&format=json&forecast_days=1&history_days=1")
	if err != nil {
		return forecast, fmt.Errorf("get forecast err: %w", err)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return forecast, fmt.Errorf("read foreact err: %w", err)
	}

	err = json.Unmarshal(data, &forecast)
	if err != nil {
		return forecast, fmt.Errorf("unmarshal forecast err: %w", err)
	}

	return forecast, nil
}
