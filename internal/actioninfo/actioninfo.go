package actioninfo

import (
	"fmt"
	"log"
)

// DataParser разбирает данные активности и формирует отчёт.
type DataParser interface {
	Parse(dataString string) error
	ActionInfo() (string, error)
}

// Info выводит отчёты обо всех корректных записях активности.
func Info(dataset []string, dp DataParser) {
	for _, dataString := range dataset {
		if err := dp.Parse(dataString); err != nil {
			log.Printf("ошибка разбора данных %q: %v", dataString, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка формирования отчёта для %q: %v", dataString, err)
			continue
		}
		fmt.Println(info)
	}
}
