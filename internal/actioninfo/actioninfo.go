package actioninfo

import (
	"fmt"
)

// DataParser интерфейс для работы с данными активностей
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info обрабатывает набор данных и выводит информацию
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			fmt.Printf("Ошибка парсинга данных '%s': %v\n", data, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			fmt.Printf("Ошибка получения информации: %v\n", err)
			continue
		}

		fmt.Println(info)
	}
}
