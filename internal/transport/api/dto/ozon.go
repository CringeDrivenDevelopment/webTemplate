package dto

import "time"

type CreationAvailabilityResponse struct {
	Allowed bool `json:"allowed"`
	Geocode struct {
		Point struct {
			Lat float64 `json:"lat"`
			Lon float64 `json:"lon"`
		} `json:"point"`
		ViewPort struct {
			LeftLowerCorner struct {
				Lat float64 `json:"lat"`
				Lon float64 `json:"lon"`
			} `json:"leftLowerCorner"`
			RightUpperCorner struct {
				Lat float64 `json:"lat"`
				Lon float64 `json:"lon"`
			} `json:"rightUpperCorner"`
		} `json:"viewPort"`
		IsHouse     bool   `json:"isHouse"`
		Locality    string `json:"locality"`
		LocalityUid string `json:"localityUid"`
		FullText    string `json:"fullText"`
		CityUuid    string `json:"cityUuid"`
		RegionUuid  string `json:"regionUuid"`
		ClusterId   int    `json:"clusterId"`
		CountryUuid string `json:"countryUuid"`
		Street      string `json:"street"`
		House       string `json:"house"`
	} `json:"geocode"`
	Tariffs struct {
		Mb struct {
			MinGmv         int    `json:"minGmv"`
			Support        int    `json:"support"`
			CurrencySymbol string `json:"currencySymbol"`
			FlexSupport    []struct {
				Support    int `json:"support"`
				FlexMinGmv []struct {
					For    int `json:"for"`
					MinGmv int `json:"minGmv"`
				} `json:"flexMinGmv"`
				TotalSupport int `json:"totalSupport"`
			} `json:"flexSupport"`
		} `json:"mb"`
	} `json:"tariffs"`
	DiffTariffs struct {
		MaxBrand struct {
			Now struct {
				Percent           float64   `json:"percent"`
				UpperBound        int       `json:"upperBound"`
				PointFormat       string    `json:"pointFormat"`
				AcceptPeriodStart time.Time `json:"acceptPeriodStart"`
				StartAt           time.Time `json:"startAt"`
			} `json:"now"`
		} `json:"MaxBrand"`
		Corporate struct {
			Now struct {
				Percent           float64   `json:"percent"`
				UpperBound        int       `json:"upperBound"`
				PointFormat       string    `json:"pointFormat"`
				AcceptPeriodStart time.Time `json:"acceptPeriodStart"`
				StartAt           time.Time `json:"startAt"`
			} `json:"now"`
		} `json:"Corporate"`
	} `json:"diffTariffs"`
	TariffPercent   int    `json:"tariffPercent"`
	RecID           string `json:"recId"`
	IsHomePointZone bool   `json:"isHomePointZone"`
	Flags           []struct {
		Type    string      `json:"type"`
		Show    bool        `json:"show"`
		Options interface{} `json:"options"`
	} `json:"flags"`
	NearestPoints []interface{} `json:"nearestPoints"`
}

type ScrapeRequest struct {
	Lat float64 `json:"lat" query:"lat"`
	Lon float64 `json:"lon" query:"lon"`
}
