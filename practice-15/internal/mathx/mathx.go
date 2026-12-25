package mathx

import "errors"

func Sum(a, b int) int {
	return a + b
}

func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("divide by zero")
	}
	return a / b, nil
}

// MustDivide — пример функции с валидационной паникой для пункта со звёздочкой.
func MustDivide(a, b int) int {
	res, err := Divide(a, b)
	if err != nil {
		panic(err)
	}
	return res
}
