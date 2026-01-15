package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {

		err := dp.Parse(data)

		if err != nil {
			log.Printf("ошибка парсинга данных '%s': %v", data, err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка получения информации об активности: %v", err)
			continue
		}

		fmt.Println(info)

	}
}
