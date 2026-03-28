package client

type Forecast struct {
	Data1h struct {
		Time         []string  `json:"time"`
		Snowfraction []float64 `json:"snowfraction"`
		Windspeed    []float64 `json:"windspeed"`
		Temperature  []float64 `json:"temperature"`
		Pictocode    []int8    `json:"pictocode"`
		IsDaylight   []int8    `json:"isdaylight"`
	} `json:"data_1h"`
}
