package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	cases := []struct {
		description   string
		requestedSize int
		expectedSize  int
	}{
		{description: "отрицательный размер даёт пустой слайс", requestedSize: -5, expectedSize: 0},
		{description: "нулевой размер даёт пустой слайс", requestedSize: 0, expectedSize: 0},
		{description: "генерирует одно положительное число", requestedSize: 1, expectedSize: 1},
		{description: "генерирует тысячу положительных чисел", requestedSize: 1000, expectedSize: 1000},
	}

	for _, testCase := range cases {
		t.Run(testCase.description, func(t *testing.T) {
			numbers := generateRandomElements(testCase.requestedSize)
			if len(numbers) != testCase.expectedSize {
				t.Fatalf("длина слайса %d, ожидалось %d", len(numbers), testCase.expectedSize)
			}
			for position, number := range numbers {
				if number <= 0 {
					t.Fatalf("число по индексу %d должно быть положительным, получено %d", position, number)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	cases := []struct {
		description string
		input       []int
		expected    int
	}{
		{description: "возвращает ноль для nil", input: nil, expected: 0},
		{description: "возвращает ноль для пустого слайса", input: []int{}, expected: 0},
		{description: "возвращает единственный элемент", input: []int{7}, expected: 7},
		{description: "находит максимум в начале", input: []int{9, 3, 5}, expected: 9},
		{description: "находит максимум в конце", input: []int{3, 5, 9}, expected: 9},
		{description: "все числа равны", input: []int{5, 5, 5}, expected: 5},
	}

	for _, testCase := range cases {
		t.Run(testCase.description, func(t *testing.T) {
			actual := maximum(testCase.input)
			if actual != testCase.expected {
				t.Fatalf("maximum(%v) вернула %d, ожидалось %d", testCase.input, actual, testCase.expected)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	cases := []struct {
		description string
		input       []int
		expected    int
	}{
		{description: "возвращает ноль для nil", input: nil, expected: 0},
		{description: "возвращает ноль для пустого слайса", input: []int{}, expected: 0},
		{description: "находит максимум в коротком слайсе", input: []int{4, 9, 7}, expected: 9},
		{description: "по одному числу в каждой части", input: []int{9, 2, 3, 4, 5, 6, 7, 8}, expected: 9},
		{description: "учитывает остаток в последней части", input: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, expected: 10},
	}

	for _, testCase := range cases {
		t.Run(testCase.description, func(t *testing.T) {
			actual := maxChunks(testCase.input)
			if actual != testCase.expected {
				t.Fatalf("maxChunks(%v) вернула %d, ожидалось %d", testCase.input, actual, testCase.expected)
			}
		})
	}
}
