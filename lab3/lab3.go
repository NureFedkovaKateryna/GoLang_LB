package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"labs/lab3/equation"
	"labs/lab3/numfile"
	"labs/lab3/teamfile"
)

var reader = bufio.NewReader(os.Stdin)

func readLine(prompt string) string {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		panic("кінець вводу")
	}
	return strings.TrimSpace(line)
}

func readInt(prompt string) int {
	for {
		v, err := strconv.Atoi(readLine(prompt))
		if err == nil && v >= 0 {
			return v
		}
		fmt.Println("Помилка: введіть невід'ємне ціле число.")
	}
}

func readText(prompt string) string {
	for {
		s := readLine(prompt)
		if s != "" && !strings.Contains(s, ";") {
			return s
		}
		fmt.Println("Помилка: рядок не може бути порожнім або містити ';'.")
	}
}

func task1() {
	nums := []int{1, 4, 9, 16, 25, 36, 49, 64, 81, 100, 7, 15}

	if err := numfile.WriteNumbers("numbers.txt", nums); err != nil {
		fmt.Println("Помилка:", err)
		return
	}
	numfile.Show("numbers.txt")

	if err := numfile.WriteSqrtFile("numbers.txt", "roots.txt"); err != nil {
		fmt.Println("Помилка:", err)
		return
	}
	numfile.Show("roots.txt")

	count, err := numfile.CountOddSquares("numbers.txt")
	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}
	fmt.Println("Кількість квадратів непарних чисел:", count)

	fmt.Println("Неіснуючий файл ->", numfile.WriteSqrtFile("none.txt", "x.txt"))
	numfile.WriteNumbers("bad.txt", []int{4, -9})
	fmt.Println("Від'ємне число  ->", numfile.WriteSqrtFile("bad.txt", "x.txt"))
	os.Remove("bad.txt")
}

func task2() {
	const path = "teams.txt"

	teams := []teamfile.Team{
		{Name: "Динамо", City: "Київ", Players: 25, Points: 45},
		{Name: "Шахтар", City: "Донецьк", Players: 24, Points: 52},
		{Name: "Зоря", City: "Луганськ", Players: 23, Points: 30},
		{Name: "Дніпро-1", City: "Дніпро", Players: 26, Points: 38},
		{Name: "Карпати", City: "Львів", Players: 22, Points: 18},
	}

	if err := teamfile.Write(path, teams); err != nil {
		fmt.Println("Помилка:", err)
		return
	}

	if err := teamfile.Print(path); err != nil {
		fmt.Println("Помилка:", err)
		return
	}

	minPoints := readInt("\nВведіть мінімальну кількість очок: ")
	removed, err := teamfile.DeleteByPoints(path, minPoints)
	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}
	fmt.Println("Видалено команд:", removed)

	k := readInt("Скільки команд додати на початок (K): ")
	items := make([]teamfile.Team, k)
	for i := range items {
		fmt.Printf("Команда %d\n", i+1)
		items[i].Name = readText("  Назва: ")
		items[i].City = readText("  Місто: ")
		items[i].Players = readInt("  Кількість гравців: ")
		items[i].Points = readInt("  Кількість очок: ")
	}
	if err := teamfile.AddToStart(path, items); err != nil {
		fmt.Println("Помилка:", err)
		return
	}

	if err := teamfile.Print(path); err != nil {
		fmt.Println("Помилка:", err)
	}
}

func task3() {
	file, err := os.Create("result.txt")
	if err != nil {
		fmt.Println("Помилка створення файлу:", err)
		return
	}
	defer file.Close()
	out := io.MultiWriter(os.Stdout, file)

	segs := equation.Scan(equation.Left, equation.Right, equation.ScanStep, 4)
	results := equation.SolveAll(segs, equation.Methods())
	equation.WriteReport(out, segs, results)

	fmt.Println("\nРезультат записано у файл result.txt")
}

func run(name string, task func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Паніка у %s: %v\n", name, r)
		}
	}()
	fmt.Printf("\n===== %s =====\n", name)
	task()
}

func main() {
	run("Завдання 1", task1)
	run("Завдання 2", task2)
	run("Завдання 3", task3)
}
