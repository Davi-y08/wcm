package trabalho

import "time"

func isDiaUtil(d time.Time) bool{
	wd := d.Weekday()
	return wd != time.Saturday && wd != time.Sunday
}

func CalcularDataFinal(inicio time.Time, prazo int) time.Time {
	diasUteis := 0
	data := inicio

	for diasUteis < prazo {
		if isDiaUtil(data) {
			diasUteis++
		}
		if diasUteis < prazo {
			data = data.AddDate(0, 0, 1)
		}
	}

	return data
}


func ContarDiasUteis(inicio, fim time.Time) int {
	dias := 0
	data := inicio

	for data.Before(fim) {
		if isDiaUtil(data) {
			dias++
		}
		data = data.AddDate(0, 0, 1)
	}

	return dias
}
