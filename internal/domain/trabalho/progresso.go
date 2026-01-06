package trabalho

import "time"

func Progresso(inicio time.Time, prazo int, agora time.Time) int {
	if prazo <= 0 {
		return 0
	}

	dataFinal := CalcularDataFinal(inicio, prazo)

	if agora.After(dataFinal) {
		return 100
	}

	decorridos := ContarDiasUteis(inicio, agora)
	p := int(float64(decorridos) / float64(prazo) * 100)

	if p > 100 {
		return 100
	}
	if p < 0 {
		return 0
	}

	return p
}