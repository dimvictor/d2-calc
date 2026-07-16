package main

type opfunc func(nums ...int) int
type operations map[byte]opfunc

type Calculator struct {
	Ops operations
}

func NewCalc() Calculator {
	ops := map[byte]opfunc{
		'+': add,
		'-': sub,
		'*': mult,
		'/': div,
	}

	return Calculator{ops}
}

func add(nums ...int) (res int) {

	for _, n := range nums {
		res += n
	}

	return
}

func sub(nums ...int) (res int) {
	if len(nums) == 0 {
		return
	}

	res = nums[0]
	for _, n := range nums[1:] {
		res -= n
	}

	return
}

func mult(nums ...int) (res int) {
	if len(nums) == 0 {
		return
	}

	res = nums[0]
	for _, n := range nums[1:] {
		if n == 0 {
			return 0
		}

		res *= n
	}

	return
}

func div(nums ...int) (res int) {
	if len(nums) == 0 {
		return
	}

	res = nums[0]
	for _, n := range nums[1:] {
		if n == 0 {
			return 0
		}

		res /= n
	}

	return
}
