package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter grams of fat / grams of carbs / grams of protein separated by spaces")
	fmt.Println("Example: 10 10 10 ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	macros := strings.Split(input, " ")

	fmt.Println("Enter desired ratio")
	fmt.Println("Example: 4 (for 4:1)")
	input2, _ := reader.ReadString('\n')
	input2 = strings.TrimSpace(input2)
	ratio := strings.Split(input2, ":")

	extraFat := calculateExtraFat(macros, ratio[0])
	if extraFat > 0 {
		fmt.Println("Grams of fat to add:")
		fmt.Println(extraFat)
		fmt.Println("Calories from extra fat (MCT/Avocado oil)")
		fmt.Println(extraFat * 8.3)
	} else {
		fmt.Println("Congratulations! You're at ratio.")
	}
}

func calculateExtraFat(macros []string, ratio string) float64 { // 19, 10, 3
	f, _ := strconv.ParseFloat(macros[0], 64) // current fat
	c, _ := strconv.ParseFloat(macros[1], 64) // carbs
	p, _ := strconv.ParseFloat(macros[2], 64) // protein
	r, _ := strconv.ParseFloat(ratio, 64)     // carbs
	fmt.Printf("Current ratio is %v\n", (f / (c + p)))
	var x float64
	// solve for x (additional fat)
	// f + x / (p + c) = r
	extraFat := (r * (p + c)) - f
	if extraFat > 20 { // 20 grams of oil is maximum for one meal.
		fmt.Println("Too many carbs for this meal")
		// solve for x (less carbs/protein)
		// f / (p + c - x) = r
		x = (((20 + f) / r) - p) - c
		fmt.Printf("Try subtracting %v gram(s) of carbs/protein\n", math.Abs(float64(x)))
	}
	return extraFat
}
