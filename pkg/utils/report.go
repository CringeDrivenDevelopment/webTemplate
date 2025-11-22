package utils

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"backend/internal/models"
)

func OzonSupport(pointInfoOzon models.OzonResult) []string {
	recomendation := strings.Builder{}
	resp := make([]string, 0)
	for j, flexSupport := range pointInfoOzon.FlexSupport {
		days := slices.MaxFunc(flexSupport.FlexMinGmv, func(a, b struct {
			For    int
			MinGmv int
		},
		) int {
			return cmp.Compare(a.For, b.For)
		})
		months := days.For/30 + 1
		if j > 0 {
			recomendation.WriteString(fmt.Sprintf(" или гарантирует за первые %d месяцев (%d дня) доход в размере %d рублей если поддерживаете с", flexSupport.Support, months, days.For))
		} else {
			recomendation.WriteString(fmt.Sprintf("OZON гарантирует за первые %d месяцев (%d дня) доход в размере %d рублей если поддерживаете с", flexSupport.Support, months, days.For))
		}
		prevMonth := 0
		for i, flex := range flexSupport.FlexMinGmv {
			monthIndex := flex.For/30 + 1
			if flex.MinGmv == 0 {
				prevMonth = monthIndex
				continue
			}
			if i > 1 {
				recomendation.WriteString(fmt.Sprintf(", с %d-го месяца оборот от %d", prevMonth, flex.MinGmv))
			} else {
				recomendation.WriteString(fmt.Sprintf(" %d-го месяца оборот от %d", prevMonth, flex.MinGmv))
			}
		}
		resp = append(resp, recomendation.String())
	}
	return resp
}

func WBScore(optimalRent int, pointInfoWB models.WBResult) float64 {
	var res float64
	paybackPeriodWB := float64(optimalRent) / float64(pointInfoWB.Profit)
	switch {
	case paybackPeriodWB < 2:
		res = 5
	case paybackPeriodWB > 2 && paybackPeriodWB < 4:
		res = 4
		if pointInfoWB.SubsidySize > 0 {
			res += 0.5
		}
	case paybackPeriodWB >= 4 && paybackPeriodWB < 6:
		res = 3
		if pointInfoWB.SubsidySize > 0 {
			res += 0.5
		}
	case paybackPeriodWB >= 6 && paybackPeriodWB < 9:
		res = 2
		if pointInfoWB.SubsidySize > 0 {
			res += 0.5
		}
	case paybackPeriodWB >= 9 && paybackPeriodWB < 12:
		res = 1
		if pointInfoWB.SubsidySize > 0 {
			res += 0.5
		}
	case paybackPeriodWB >= 12:
		res = 0
		if pointInfoWB.SubsidySize > 0 {
			res += 0.5
		}
	}
	return res
}

func OzonScore(optimalRent int, pointInfoOzon models.OzonResult) float64 {
	var res float64

	paybackPeriodOzon := float64(optimalRent) / float64(pointInfoOzon.Turnover*pointInfoOzon.Percent)
	switch {
	case paybackPeriodOzon < 2:
		res = 5
	case paybackPeriodOzon > 2 && paybackPeriodOzon < 4:
		res = 4
		if pointInfoOzon.FlexSupport != nil {
			res += 1
		}
	case paybackPeriodOzon >= 4 && paybackPeriodOzon < 6:
		res = 3
		if pointInfoOzon.FlexSupport != nil {
			res += 1
		}
	case paybackPeriodOzon >= 6 && paybackPeriodOzon < 9:
		res = 2
		if pointInfoOzon.FlexSupport != nil {
			res += 1
		}
	case paybackPeriodOzon >= 9 && paybackPeriodOzon < 12:
		res = 1
		if pointInfoOzon.FlexSupport != nil {
			res += 1
		}
	case paybackPeriodOzon >= 12:
		res = 0
		if pointInfoOzon.FlexSupport != nil {
			res += 1
		}
	}
	return res
}
