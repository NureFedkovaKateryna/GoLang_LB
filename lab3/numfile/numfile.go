package numfile

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func WriteNumbers(path string, nums []int) error {
	var sb strings.Builder
	for _, n := range nums {
		sb.WriteString(strconv.Itoa(n) + "\n")
	}
	return os.WriteFile(path, []byte(sb.String()), 0644)
}

func ReadNumbers(path string) ([]int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var nums []int
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("рядок %d: %q не є цілим числом", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}

func Show(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	fmt.Printf("%s: %s\n", path, strings.Join(strings.Fields(string(data)), " "))
	return nil
}

func SqrtInt(n int) float64 {
	if n < 0 {
		panic(fmt.Sprintf("корінь з від'ємного числа %d", n))
	}
	return math.Sqrt(float64(n))
}

func WriteSqrtFile(src, dst string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("паніка: %v", r)
		}
	}()

	nums, err := ReadNumbers(src)
	if err != nil {
		return err
	}
	var sb strings.Builder
	for _, n := range nums {
		sb.WriteString(fmt.Sprintf("%.4f\n", SqrtInt(n)))
	}
	return os.WriteFile(dst, []byte(sb.String()), 0644)
}

func CountOddSquares(path string) (int, error) {
	nums, err := ReadNumbers(path)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, n := range nums {
		if n < 0 {
			continue
		}
		r := int(math.Round(math.Sqrt(float64(n))))
		if r*r == n && r%2 == 1 {
			count++
		}
	}
	return count, nil
}
