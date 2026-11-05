package main

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)

func task1() {
	var a, b, x, y, z float64

	fmt.Print("Введіть розміри отвору A та B: ")
	fmt.Scan(&a, &b)

	fmt.Print("Введіть розміри цегли x, y, z: ")
	fmt.Scan(&x, &y, &z)

	passes := (x <= a && y <= b) || (x <= b && y <= a) ||
		(x <= a && z <= b) || (x <= b && z <= a) ||
		(y <= a && z <= b) || (y <= b && z <= a)

	if passes {
		fmt.Println("Цегла пройде крізь отвір")
	} else {
		fmt.Println("Цегла не пройде крізь отвір")
	}
}


func task2() {
	holidays := map[int]map[int]string{
		1: {
			1:  "Новий рік",
			7:  "Різдво Христове (за юліанським календарем)",
			22: "День Соборності України",
		},
		2: {
			14: "День святого Валентина",
		},
		3: {
			8: "Міжнародний жіночий день",
		},
		4: {
			1: "День сміху",
		},
		5: {
			1: "День праці",
			8: "День пам'яті та перемоги над нацизмом у Другій світовій війні",
		},
		6: {
			1:  "Міжнародний день захисту дітей",
			28: "День Конституції України",
		},
		7: {
			15: "День Української Державності",
		},
		8: {
			23: "День Державного Прапора України",
			24: "День Незалежності України",
		},
		9: {
			1: "День знань",
		},
		10: {
			1: "День захисників і захисниць України",
		},
		11: {
			21: "День Гідності та Свободи",
		},
		12: {
			19: "День святого Миколая",
			25: "Різдво Христове",
			31: "Новорічний вечір",
		},
	}

	monthNames := map[int]string{
		1: "січня", 2: "лютого", 3: "березня", 4: "квітня",
		5: "травня", 6: "червня", 7: "липня", 8: "серпня",
		9: "вересня", 10: "жовтня", 11: "листопада", 12: "грудня",
	}

	var month int
	fmt.Print("Введіть номер місяця (1-12): ")
	if _, err := fmt.Scan(&month); err != nil {
		fmt.Println("Помилка: потрібно ввести ціле число.")
		return
	}

	name, ok := monthNames[month]
	if !ok {
		fmt.Println("Помилка: номер місяця має бути від 1 до 12.")
		return
	}

	fmt.Printf("Свята в цьому місяці:\n")
	for day := 1; day <= 31; day++ {
		if title, found := holidays[month][day]; found {
			fmt.Printf("  %d %s - %s\n", day, name, title)
		}
	}
}

func task3() {
	const (
		a, b           = 1.7, 2.3
		xStart, xEnd   = -1.0, 1.0
		hx             = 0.9
		yStart, yEnd   = -2.0, 2.0
		hy             = 1.0
		eps            = 1e-9
	)

	fmt.Println("-----------------------------------")
	fmt.Printf("|%9s|%9s|%12s|\n", "x", "y", "z")
	fmt.Println("-----------------------------------")

	for x := xStart; x <= xEnd+eps; x += hx {
		for y := yStart; y <= yEnd+eps; y += hy {
			var z string
			if x*y > 0 {
				underRoot := a*x*x + b*math.Pow(y, 3)
				if underRoot > 0 {
					z = fmt.Sprintf("%.4f", math.Log(math.Sqrt(underRoot)))
				} else {
					z = "не визн."
				}
			} else {
				z = fmt.Sprintf("%.4f", math.Pow(a, x)+math.Pow(b, y))
			}
			fmt.Printf("|%9.2f|%9.2f|%12s|\n", x, y, z)
		}
	}

	fmt.Println("-----------------------------------")
}

func readInt(prompt string) int {
	for {
		fmt.Print(prompt)
		line, _ := reader.ReadString('\n')
		v, err := strconv.Atoi(strings.TrimSpace(line))
		if err == nil {
			return v
		}
		fmt.Println("Помилка: введіть ціле число.")
	}
}


func readInts(prompt string, count int) []int {
	fmt.Println(prompt)
	res := make([]int, 0, count)
	for len(res) < count {
		line, _ := reader.ReadString('\n')
		for _, f := range strings.Fields(line) {
			v, err := strconv.Atoi(f)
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

func deleteN(arr []int, k, n int) ([]int, error) {
	if k < 1 || k > len(arr) {
		return arr, errors.New("номер K виходить за межі масиву")
	}
	if n < 1 {
		return arr, errors.New("N має бути додатним")
	}
	start := k - 1
	end := start + n
	if end > len(arr) {
		return arr, fmt.Errorf("недостатньо елементів: з позиції %d доступно лише %d", k, len(arr)-start)
	}
	return append(arr[:start], arr[end:]...), nil
}


func addToStart(arr, items []int) []int {
	res := make([]int, 0, len(items)+len(arr))
	res = append(res, items...)
	return append(res, arr...)
}


func swapMinMax(arr []int) error {
	if len(arr) == 0 {
		return errors.New("масив порожній")
	}
	minI, maxI := 0, 0
	for i, v := range arr {
		if v < arr[minI] {
			minI = i
		}
		if v > arr[maxI] {
			maxI = i
		}
	}
	arr[minI], arr[maxI] = arr[maxI], arr[minI]
	fmt.Printf("Поміняно: min=%d (поз. %d) <-> max=%d (поз. %d)\n",
		arr[maxI], minI+1, arr[minI], maxI+1)
	return nil
}


func findFirstEven(arr []int) (int, int, bool) {
	for i, v := range arr {
		if v%2 == 0 {
			return i + 1, v, true
		}
	}
	return 0, 0, false
}


func printArray(arr []int) {
	if len(arr) == 0 {
		fmt.Println("Масив: [] (порожній)")
		return
	}
	fmt.Println("Масив:", arr)
}


func printMenu() {
	fmt.Println("\n===== МЕНЮ =====")
	fmt.Println("1 - Видалити N елементів, починаючи з номера K")
	fmt.Println("2 - Додати K елементів на початок масиву")
	fmt.Println("3 - Поміняти місцями мінімальний і максимальний елементи")
	fmt.Println("4 - Знайти перший парний елемент")
	fmt.Println("5 - Показати масив")
	fmt.Println("0 - Вихід")
}

func task4() {
	size := readInt("Введіть розмір масиву: ")
	for size < 0 {
		size = readInt("Розмір не може бути від'ємним. Повторіть: ")
	}
	arr := readInts(fmt.Sprintf("Введіть %d цілих чисел:", size), size)
	printArray(arr)

	for {
		printMenu()
		switch readInt("Ваш вибір: ") {
		case 1:
			k := readInt("K (номер першого елемента для видалення, з 1): ")
			n := readInt("N (кількість елементів): ")
			res, err := deleteN(arr, k, n)
			if err != nil {
				fmt.Println("Помилка:", err)
			} else {
				arr = res
				printArray(arr)
			}
		case 2:
			k := readInt("K (кількість елементів для додавання): ")
			if k < 1 {
				fmt.Println("Помилка: K має бути додатним")
				continue
			}
			items := readInts(fmt.Sprintf("Введіть %d чисел:", k), k)
			arr = addToStart(arr, items)
			printArray(arr)
		case 3:
			if err := swapMinMax(arr); err != nil {
				fmt.Println("Помилка:", err)
			} else {
				printArray(arr)
			}
		case 4:
			if pos, val, ok := findFirstEven(arr); ok {
				fmt.Printf("Перший парний елемент: %d (позиція %d)\n", val, pos)
			} else {
				fmt.Println("Парних елементів немає")
			}
		case 5:
			printArray(arr)
		case 0:
			fmt.Println("Завершення роботи.")
			return
		default:
			fmt.Println("Невідомий пункт меню")
		}
	}
}

func task5() {
	rows := readInt("Введіть кількість рядків: ")
	cols := readInt("Введіть кількість стовпців: ")
	if rows < 1 || cols < 1 {
		fmt.Println("Помилка: розміри мають бути додатними.")
		return
	}

	matrix := make([][]int, rows)
	for i := range matrix {
		matrix[i] = readInts(fmt.Sprintf("Введіть %d чисел для рядка %d:", cols, i+1), cols)
	}

	fmt.Println("Матриця:")
	for _, row := range matrix {
		fmt.Println(row)
	}

	found := false
	for j := 0; j < cols; j++ {
		evenProduct := false
		for i := 0; i < rows; i++ {
			if matrix[i][j] < 0 && matrix[i][j]%2 == 0 {
				evenProduct = true
				break
			}
		}
		if !evenProduct {
			continue
		}

		fmt.Printf("Стовпець %d (добуток від'ємних парний):", j+1)
		for i := 0; i < rows; i++ {
			if matrix[i][j] > 0 && matrix[i][j]%7 == 0 {
				fmt.Printf(" %d", matrix[i][j])
				found = true
			}
		}
		fmt.Println()
	}

	if !found {
		fmt.Println("Підходящих елементів не знайдено")
	}
}

func task6() {
	fmt.Print("Введіть рядок: ")
	line, _ := reader.ReadString('\n')

	words := strings.Fields(line)
	for i, w := range words {
		r := []rune(w)
		words[i] = string(append(r[1:], r[0]))
	}

	fmt.Println("Результат:", strings.Join(words, " "))
}

type Student struct {
	Name string
	Kurs int
	Rating float64
}

func printStudents(students []Student) {
	for i, s := range students {
		fmt.Printf("%d. %s, курс %d, рейтинг %.2f\n", i+1, s.Name, s.Kurs, s.Rating)
	}
}

func task7() {
	n := readInt("Введіть кількість студентів: ")
	if n < 1 {
		fmt.Println("Помилка: кількість має бути додатною.")
		return
	}

	students := make([]Student, n)
	for i := range students {
		fmt.Printf("Студент %d\n", i+1)
		fmt.Print("  Ім'я: ")
		name, _ := reader.ReadString('\n')
		students[i].Name = strings.TrimSpace(name)
		students[i].Kurs = readInt("  Курс: ")
		for {
			fmt.Print("  Рейтинг: ")
			line, _ := reader.ReadString('\n')
			r, err := strconv.ParseFloat(strings.TrimSpace(line), 64)
			if err == nil {
				students[i].Rating = r
				break
			}
			fmt.Println("Помилка: введіть число.")
		}
	}

	fmt.Println("\nУсі студенти:")
	printStudents(students)

	fmt.Println("\nСтуденти п'ятого курсу:")
	found := false
	for _, s := range students {
		if s.Kurs == 5 {
			fmt.Printf("  %s, рейтинг %.2f\n", s.Name, s.Rating)
			found = true
		}
	}
	if !found {
		fmt.Println("  Таких студентів немає")
	}

	k1 := readInt("\nВведіть K1: ")
	k2 := readInt("Введіть K2: ")
	if k1 < 1 || k2 < k1 || k2 > len(students) {
		fmt.Println("Помилка: має бути 1 <= K1 <= K2 <= кількість студентів.")
		return
	}

	students = append(students[:k1-1], students[k2:]...)

	fmt.Println("\nМасив після видалення:")
	printStudents(students)
}

func main() {
	task1()
	task2()
	task3()
	task4()
	task5()
	task6()
	task7()
}