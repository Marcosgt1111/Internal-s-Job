package organization

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/store"
)

const (
	maxNameRunes = 80
	// Teto para barrar erros de digitação: R$ 1 milhão por mês.
	maxSalaryCents = 100_000_000
)

// cleanName tira espaços das pontas e repetidos. O banco compara os nomes sem diferenciar
// maiúsculas (função name_key).
func cleanName(text string) (string, error) {
	name := strings.Join(strings.Fields(text), " ")
	if name == "" || utf8.RuneCountInString(name) > maxNameRunes || strings.ContainsFunc(name, unicode.IsControl) {
		return "", httpapi.InvalidField("invalid_name", "Informe o nome, com até 80 caracteres.")
	}
	if strings.ContainsFunc(name, isInvisible) {
		return "", httpapi.InvalidField("invalid_name", "O nome tem caracteres invisíveis ou emojis não aceitos. Apague e digite de novo, sem colar.")
	}
	return name, nil
}

// isInvisible acha o que não aparece na tela ou muda a direção do texto. Com isso, dois nomes
// diferentes no banco pareceriam iguais. Alguns emojis compostos usam esses caracteres.
func isInvisible(r rune) bool {
	const brailleBlank = '\u2800'
	return !unicode.IsGraphic(r) || r == brailleBlank ||
		unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

func checkSalary(cents int64) error {
	if cents <= 0 || cents > maxSalaryCents {
		return httpapi.InvalidField("invalid_salary", "Informe um valor maior que zero, até R$ 1.000.000,00.")
	}
	return nil
}

func checkLevel(level store.PositionLevel) error {
	switch level {
	case store.PositionLevelJunior, store.PositionLevelPleno, store.PositionLevelSenior, store.PositionLevelSpecialist:
		return nil
	}
	return httpapi.InvalidField("invalid_level", "Escolha o nível.")
}
