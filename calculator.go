package main

type Calculator struct{}

func (c Calculator) Add(a, b int) int {
	return a + b
}

func (c Calculator) Sub(a, b int) int {
	return a - b
}

func (c Calculator) Mult(a, b int) int {
	return a * b
}

func (c Calculator) Div(a, b int) int {
	return a / b
}
