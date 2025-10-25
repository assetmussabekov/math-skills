package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
)

func calculateAverage(numbers []float64) float64 {
	sum := 0.0
	for _, num := range numbers {
		sum += num
	}
	return sum / float64(len(numbers))
}

func calculateMedian(numbers []float64) float64 {
	sort.Float64s(numbers)
	n := len(numbers)
	if n%2 == 0 {
		return (numbers[n/2-1] + numbers[n/2]) / 2
	}
	return numbers[n/2]
}

func calculateVariance(numbers []float64, avg float64) float64 {
	sum := 0.0
	for _, num := range numbers {
		sum += math.Pow(num-avg, 2)
	}
	return sum / float64(len(numbers))
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <input-file.txt>")
		os.Exit(1)
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	var numbers []float64
	scanner := bufio.NewScanner(file)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		num, err := strconv.ParseFloat(line, 64)
		if err != nil {
			fmt.Printf("Error on line %d: Invalid input '%s'\n", lineNumber, line)
			os.Exit(1)
		}
		numbers = append(numbers, num)
	}

	if len(numbers) == 0 {
		fmt.Println("Error: No valid numbers found in the file.")
		os.Exit(1)
	}

	avg := calculateAverage(numbers)
	median := calculateMedian(numbers)
	variance := calculateVariance(numbers, avg)
	stdDev := math.Sqrt(variance)

	fmt.Printf("Average: %d\nMedian: %d\nVariance: %d\nStandard Deviation: %d\n",
		int(math.Round(avg)),
		int(math.Round(median)),
		int(math.Round(variance)),
		int(math.Round(stdDev)),
	)
}
