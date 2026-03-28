package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os/signal"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/mrLandyrev/weather/client"
)

type ResponseForecast struct {
	Time       int64   `json:"time"`
	Temp       float64 `json:"temp"`
	Wind       float64 `json:"wind"`
	Pict       int8    `json:"pict"`
	IsDaylight bool    `json:"isDaylight"`
}

func format(forecast client.Forecast) []ResponseForecast {
	res := make([]ResponseForecast, 0, len(forecast.Data1h.Time))
	for i := range forecast.Data1h.Time {
		t, _ := time.Parse("2006-01-02 15:04", forecast.Data1h.Time[i])
		res = append(res, ResponseForecast{
			Time:       t.UnixMilli(),
			Temp:       forecast.Data1h.Temperature[i],
			Wind:       forecast.Data1h.Windspeed[i],
			Pict:       forecast.Data1h.Pictocode[i],
			IsDaylight: forecast.Data1h.IsDaylight[i] == 1,
		})
	}
	return res
}

func filter(forecast []ResponseForecast, bound time.Time) []ResponseForecast {
	res := make([]ResponseForecast, 0, 5)
	for i := range len(forecast) {
		if forecast[i].Time > bound.UnixMilli() {
			res = append(res, forecast[i])
		}
		if len(res) == 5 {
			return res
		}
	}
	return res
}

func main() {
	c := client.NewClient()
	mqttOptions := mqtt.NewClientOptions()
	mqttOptions.AddBroker(fmt.Sprintf("%s:%d", "host.docker.internal", 1883))
	mqttClient := mqtt.NewClient(mqttOptions)
	mqttClient.Connect().Wait()

	ctx, _ := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	ticker := time.NewTicker(time.Minute * 30)

	go func() {
		for {
			bound := time.Now().Add(time.Second * 3600 * -3)
			forecast, _ := c.GetForecast()
			data, _ := json.Marshal(filter(format(forecast), bound))
			mqttClient.Publish("/weather/forecast", 0, true, data).Wait()
			<-ticker.C
		}
	}()

	<-ctx.Done()
}
