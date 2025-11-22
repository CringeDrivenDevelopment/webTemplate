package dto

type YandexMapRequest struct {
	Params []struct {
		MaxLat float64 `json:"maxLat"`
		MinLat float64 `json:"minLat"`
		MinLon float64 `json:"minLon"`
		MaxLon float64 `json:"maxLon"`
		Zoom   int     `json:"zoom"`
	} `json:"params"`
	Path string `json:"path"`
}

type YandexMapResponse struct {
	Results []struct {
		Data []struct {
			Id   int     `json:"id"`
			Lat  float64 `json:"lat"`
			Lon  float64 `json:"lon"`
			Type string  `json:"type"`
		} `json:"data"`
	} `json:"results"`
}

type YandexMapBuildingRequest struct {
	Params []struct {
		Lat         float64 `json:"lat"`
		Lng         float64 `json:"lng"`
		CountryCode string  `json:"countryCode"`
	} `json:"params"`
	Path string `json:"path"`
}

type YandexMapBuildingResponse struct {
	Results []struct {
		Data struct {
			PointAvailability struct {
				Tariff            string `json:"tariff"`
				AdditionalPayment int    `json:"additionalPayment"`
				TargetTurnover    int    `json:"targetTurnover"`
				OneTimePayment    int    `json:"oneTimePayment"`
				Currency          string `json:"currency"`
			} `json:"pointAvailability"`
			Address string `json:"address"`
			City    string `json:"city"`
		} `json:"data"`
	} `json:"results"`
}
