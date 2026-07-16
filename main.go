package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

var calc = NewCalc()

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		var sign byte
		expr := scanner.Text()
		nums := make([]int, 0)
		num := make([]byte, 0)

		for i := 0; i < len(expr); i++ {
			ch := expr[i]

			if ch == ' ' {
				continue
			}

			if ch >= 48 && ch <= 57 {
				num = append(num, ch)
				continue
			}

			if _, ok := calc.Ops[ch]; ok {
				v, err := strconv.ParseInt(string(num), 10, 0)
				if err != nil {
					fmt.Printf("%v from %v\n", err, num)
					break
				}
				nums = append(nums, int(v))
				num = []byte{}

				if sign > 0 && sign != ch {
					opfun := calc.Ops[sign]
					res := opfun(nums...)
					nums = []int{res}
				}
				sign = ch

			} else {
				fmt.Printf("Unrecognized sign: %v\n", string(ch))
				break
			}
		}

		if len(nums) == 0 {
			fmt.Println(0)
			continue
		}

		if len(num) > 0 {
			v, err := strconv.ParseInt(string(num), 10, 0)
			if err != nil {
				fmt.Printf("%v from %v\n", err, num)
				break
			}

			nums = append(nums, int(v))
			num = []byte{}
		}

		if len(nums) > 1 {
			opfun := calc.Ops[sign]
			nums = []int{opfun(nums...)}
		}

		fmt.Println(nums[0])
		nums = []int{}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("%v from scanner\n", err)
	}
}
