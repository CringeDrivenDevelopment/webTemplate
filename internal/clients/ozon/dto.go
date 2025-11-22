package ozon

type PointInfo struct {
	Allowed bool `json:"allowed"`
	Tariffs struct {
		Mb struct {
			MinGmv      int `json:"minGmv"`
			Support     int `json:"support"`
			FlexSupport []struct {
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
				Percent int `json:"percent"`
			} `json:"now"`
		} `json:"MaxBrand"`
	} `json:"diffTariffs"`
}
