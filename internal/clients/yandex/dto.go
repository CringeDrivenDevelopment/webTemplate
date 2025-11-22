package yandex

type YandexMapBuildingRequest struct {
	Params []struct {
		Lat         float64 `json:"lat" example:"55.76882877845294"`
		Lng         float64 `json:"lng" example:"37.59213967390482"`
		CountryCode string  `json:"countryCode" example:"RU"`
	} `json:"params"`
	Path string `json:"path" example:"/tpl-partner/brand-map"`
}

type YandexMapBuildingResponse struct {
	Results []struct {
		Data struct {
			PointAvailability struct {
				Tariff            string `json:"tariff" example:"LIGHTNING"`
				AdditionalPayment int    `json:"additionalPayment" example:"230000"`
				TargetTurnover    int    `json:"targetTurnover" example:"3000000"`
				OneTimePayment    int    `json:"oneTimePayment" example:"300000"`
				Currency          string `json:"currency" example:"RUB"`
			} `json:"pointAvailability"`
			Address string `json:"address" example:"Россия, Москва, Большая Садовая улица, 5к2"`
			City    string `json:"city" example:"Москва"`
		} `json:"data"`
	} `json:"results"`
}
