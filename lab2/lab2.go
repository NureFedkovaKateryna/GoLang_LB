package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

var scanner = bufio.NewScanner(os.Stdin)

func readLine() string {
	if !scanner.Scan() {
		fmt.Println("\nВведення завершено.")
		os.Exit(0)
	}
	return scanner.Text()
}

func readIntRange(prompt string, lo, hi int) int {
	for {
		fmt.Print(prompt)
		v, err := strconv.Atoi(strings.TrimSpace(readLine()))
		if err == nil && v >= lo && v <= hi {
			return v
		}
		fmt.Printf("Помилка: введіть ціле число від %d до %d.\n", lo, hi)
	}
}

func readFloats(prompt string, count int) []float64 {
	fmt.Println(prompt)
	res := make([]float64, 0, count)
	for len(res) < count {
		for _, f := range strings.Fields(readLine()) {
			v, err := strconv.ParseFloat(f, 64)
			if err != nil {
				fmt.Printf("Пропущено некоректне значення %q\n", f)
				continue
			}
			res = append(res, v)
			if len(res) == count {
				break
			}
		}
	}
	return res
}


const cells = 10

func inputLock() [cells]int {
	var lock [cells]int
	p1 := readIntRange("Позиція першого кубика (1-10): ", 1, cells)
	lock[p1-1] = readIntRange("Кількість точок на ньому (1-6): ", 1, 6)

	p2 := readIntRange("Позиція другого кубика (1-10): ", 1, cells)
	for p2 == p1 {
		fmt.Println("Ця комірка вже зайнята.")
		p2 = readIntRange("Позиція другого кубика (1-10): ", 1, cells)
	}
	lock[p2-1] = readIntRange("Кількість точок на ньому (1-6): ", 1, 6)
	return lock
}

func solveLock(start [cells]int) [][cells]int {
	var res [][cells]int
	for a := 1; a <= 6; a++ {
		for b := 1; b <= 6; b++ {
			for c := 1; c <= 6; c++ {
				if a+b+c != 10 {
					continue
				}
				triple := [3]int{a, b, c}
				var code [cells]int
				ok := true
				for i := range code {
					code[i] = triple[i%3]
					if start[i] != 0 && start[i] != code[i] {
						ok = false
					}
				}
				if ok {
					res = append(res, code)
				}
			}
		}
	}
	return res
}

func printLock(code [cells]int) {
	fmt.Println(code)
}

func task1() {
	start := inputLock()
	solutions := solveLock(start)

	if len(solutions) == 0 {
		fmt.Println("Код розгадати неможливо.")
		return
	}
	fmt.Printf("Знайдено варіантів коду: %d\n", len(solutions))
	for _, s := range solutions {
		printLock(s)
	}
}

const (
	carsInPark = 20
	parksCount = 3
	daysInWeek = 7
)

var dayNames = [daysInWeek]string{"Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Нд"}
var brands = []string{"Mercedes Benz", "Man", "Daf", "Volvo", "Scania"}

type Car struct {
	Number string
	Brand string
	Km [daysInWeek]float64
	Revenue [daysInWeek]float64
}

type Park struct {
	Name string
	Cars [carsInPark]Car
}

func (p *Park) Fill(num int, r *rand.Rand) {
	for i := range p.Cars {
		c := &p.Cars[i]
		c.Number = fmt.Sprintf("AX%d%03dKK", num, i+1)
		c.Brand = brands[r.Intn(len(brands))]
		for d := 0; d < daysInWeek; d++ {
			c.Km[d] = float64(100 + r.Intn(500))
			c.Revenue[d] = float64(1000 + r.Intn(5000))
		}
	}
}

func (p *Park) KmOnDay(day int) float64 {
	sum := 0.0
	for i := range p.Cars {
		sum += p.Cars[i].Km[day]
	}
	return sum
}

func (p *Park) TotalKm() float64 {
	sum := 0.0
	for d := 0; d < daysInWeek; d++ {
		sum += p.KmOnDay(d)
	}
	return sum
}

func (p *Park) RevenueOnDay(day int) float64 {
	sum := 0.0
	for i := range p.Cars {
		sum += p.Cars[i].Revenue[day]
	}
	return sum
}

func (p *Park) AddBrandRevenue(byBrand map[string]float64) {
	for i := range p.Cars {
		c := &p.Cars[i]
		for d := 0; d < daysInWeek; d++ {
			byBrand[c.Brand] += c.Revenue[d]
		}
	}
}

func printKmTable(parks *[parksCount]Park) {
	fmt.Printf("%-10s", "Автопарк")
	for _, name := range dayNames {
		fmt.Printf("%8s", name)
	}
	fmt.Println()
	for i := range parks {
		fmt.Printf("%-10s", parks[i].Name)
		for d := 0; d < daysInWeek; d++ {
			fmt.Printf("%8.0f", parks[i].KmOnDay(d))
		}
		fmt.Println()
	}
}

func bestPark(parks *[parksCount]Park) *Park {
	best := &parks[0]
	for i := range parks {
		if parks[i].TotalKm() > best.TotalKm() {
			best = &parks[i]
		}
	}
	return best
}

func bestDay(parks *[parksCount]Park) (int, float64) {
	bestD, bestSum := 0, -1.0
	for d := 0; d < daysInWeek; d++ {
		sum := 0.0
		for i := range parks {
			sum += parks[i].RevenueOnDay(d)
		}
		if sum > bestSum {
			bestD, bestSum = d, sum
		}
	}
	return bestD, bestSum
}

func bestBrand(parks *[parksCount]Park) (string, float64) {
	byBrand := make(map[string]float64)
	for i := range parks {
		parks[i].AddBrandRevenue(byBrand)
	}
	bestB, bestSum := "", -1.0
	for _, b := range brands {
		if byBrand[b] > bestSum {
			bestB, bestSum = b, byBrand[b]
		}
	}
	return bestB, bestSum
}

func (c *Car) TotalKm() float64 {
	sum := 0.0
	for _, km := range c.Km {
		sum += km
	}
	return sum
}

func (c *Car) TotalRevenue() float64 {
	sum := 0.0
	for _, rev := range c.Revenue {
		sum += rev
	}
	return sum
}

func (p *Park) PrintCars() {
	fmt.Printf("%s:\n", p.Name)
	fmt.Printf("  %-3s %-10s %-15s %10s %10s\n", "№", "Держномер", "Марка", "Км", "Виручка")
	for i := range p.Cars {
		c := &p.Cars[i]
		fmt.Printf("  %-3d %-10s %-15s %10.0f %10.0f\n", i+1, c.Number, c.Brand, c.TotalKm(), c.TotalRevenue())
	}
}

func task2() {
	r := rand.New(rand.NewSource(1))
	var parks [parksCount]Park
	for i := range parks {
		parks[i].Name = fmt.Sprintf("Автопарк %d", i+1)
		parks[i].Fill(i+1, r)
	}

	for i := range parks {
		parks[i].PrintCars()
		fmt.Println()
	}

	fmt.Println("Загальний кілометраж по днях:")
	printKmTable(&parks)

	p := bestPark(&parks)
	fmt.Printf("\nНайбільший автопробіг: %s (%.0f км)\n", p.Name, p.TotalKm())

	d, sum := bestDay(&parks)
	fmt.Printf("Найбільша виручка у день тижня: %s (%.0f)\n", dayNames[d], sum)

	b, sum := bestBrand(&parks)
	fmt.Printf("Найприбутковіша марка: %s (%.0f)\n", b, sum)
}

func swapBlocks(m [][]float64, n int) [][]float64 {
	res := make([][]float64, 2*n)
	for i := range res {
		res[i] = make([]float64, 2*n)
	}
	for i := 0; i < n; i++ {
		for j := 0; j < 2*n; j++ {
			res[i][j] = m[i+n][j]
			res[i+n][j] = m[i][j]
		}
	}
	return res
}

func printMatrix(m [][]float64) {
	for _, row := range m {
		for _, v := range row {
			fmt.Printf("%8.2f", v)
		}
		fmt.Println()
	}
}

func task3() {
	n := readIntRange("Введіть n (розмір матриці 2n x 2n): ", 1, 50)
	size := 2 * n

	m := make([][]float64, size)
	for i := range m {
		m[i] = readFloats(fmt.Sprintf("Введіть %d чисел для рядка %d:", size, i+1), size)
	}

	fmt.Println("Початкова матриця:")
	printMatrix(m)
	fmt.Println("Нова матриця:")
	printMatrix(swapBlocks(m, n))
}

type StringTask interface {
	Run(line string) string
}

const vowels = "аеєиіїоуюяАЕЄИІЇОУЮЯaeiouAEIOU"
const letterA = "аАaA"

func isOneOf(r rune, set string) bool {
	for _, c := range set {
		if c == r {
			return true
		}
	}
	return false
}

func splitWords(line string) []string {
	var words []string
	var cur []rune
	for _, r := range line {
		if r == ' ' {
			if len(cur) > 0 {
				words = append(words, string(cur))
				cur = nil
			}
			continue
		}
		cur = append(cur, r)
	}
	if len(cur) > 0 {
		words = append(words, string(cur))
	}
	return words
}

func joinWords(words []string) string {
	res := ""
	for i, w := range words {
		if i > 0 {
			res += " "
		}
		res += w
	}
	return res
}

type RemoveVowelWords struct{}

func (RemoveVowelWords) Run(line string) string {
	var kept []string
	for _, w := range splitWords(line) {
		if !isOneOf([]rune(w)[0], vowels) {
			kept = append(kept, w)
		}
	}
	return joinWords(kept)
}

type LongestAWord struct{}

func (LongestAWord) Run(line string) string {
	best, bestLen := "", 0
	for _, w := range splitWords(line) {
		r := []rune(w)
		if len(r) >= 2 && isOneOf(r[1], letterA) && len(r) >= bestLen {
			best, bestLen = w, len(r)
		}
	}
	if bestLen == 0 {
		return "Слів з другою літерою «а» немає"
	}
	return best
}

type Word10 struct {
	letters [10]rune
	n       int
}

func newWord10(s string) (Word10, bool) {
	var w Word10
	for _, r := range s {
		if w.n == len(w.letters) {
			return w, false
		}
		w.letters[w.n] = r
		w.n++
	}
	return w, true
}

func (w Word10) String() string {
	return string(w.letters[:w.n])
}

type LongestAWord10 struct{}

func (LongestAWord10) Run(line string) string {
	var best Word10
	for _, text := range splitWords(line) {
		w, ok := newWord10(text)
		if !ok {
			return "Помилка: слово \"" + text + "\" довше за 10 символів"
		}
		if w.n >= 2 && isOneOf(w.letters[1], letterA) && w.n >= best.n {
			best = w
		}
	}
	if best.n == 0 {
		return "Слів з другою літерою «а» немає"
	}
	return best.String()
}

func task4() {
	fmt.Print("Завдання 1. Введіть рядок: ")
	line := readLine()
	var t StringTask = RemoveVowelWords{}
	fmt.Printf("Результат: %q\n", t.Run(line))

	fmt.Print("\nЗавдання 2. Введіть рядок: ")
	line = readLine()
	tasks := []StringTask{LongestAWord10{}, LongestAWord{}}
	for i, t := range tasks {
		fmt.Printf("%d) %s\n", i+1, t.Run(line))
	}
}

func main() {
	fmt.Println("=== Завдання 1 ===")
	task1()
	fmt.Println("\n=== Завдання 2 ===")
	task2()
	fmt.Println("\n=== Завдання 3 ===")
	task3()
	fmt.Println("\n=== Завдання 4 ===")
	task4()
}