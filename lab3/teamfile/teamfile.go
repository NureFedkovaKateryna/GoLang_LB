package teamfile

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Team struct {
	Name    string
	City    string
	Players int
	Points  int
}

func parse(line string) (Team, error) {
	f := strings.Split(line, ";")
	if len(f) != 4 {
		return Team{}, errors.New("очікується 4 поля через ';'")
	}
	players, err := strconv.Atoi(strings.TrimSpace(f[2]))
	if err != nil {
		return Team{}, errors.New("кількість гравців не є числом")
	}
	points, err := strconv.Atoi(strings.TrimSpace(f[3]))
	if err != nil {
		return Team{}, errors.New("кількість очок не є числом")
	}
	return Team{strings.TrimSpace(f[0]), strings.TrimSpace(f[1]), players, points}, nil
}

func Read(path string) ([]Team, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var teams []Team
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		t, err := parse(line)
		if err != nil {
			return nil, fmt.Errorf("рядок %d: %v", i+1, err)
		}
		teams = append(teams, t)
	}
	return teams, nil
}

func Write(path string, teams []Team) error {
	var sb strings.Builder
	for _, t := range teams {
		sb.WriteString(fmt.Sprintf("%s;%s;%d;%d\n", t.Name, t.City, t.Players, t.Points))
	}
	return os.WriteFile(path, []byte(sb.String()), 0644)
}

func Print(path string) error {
	teams, err := Read(path)
	if err != nil {
		return err
	}
	fmt.Printf("\nФайл %s:\n", path)
	fmt.Printf("%-3s %-12s %-12s %8s %6s\n", "№", "Назва", "Місто", "Гравців", "Очок")
	for i, t := range teams {
		fmt.Printf("%-3d %-12s %-12s %8d %6d\n", i+1, t.Name, t.City, t.Players, t.Points)
	}
	if len(teams) == 0 {
		fmt.Println("(файл порожній)")
	}
	return nil
}

func DeleteByPoints(path string, minPoints int) (int, error) {
	teams, err := Read(path)
	if err != nil {
		return 0, err
	}
	var kept []Team
	for _, t := range teams {
		if t.Points >= minPoints {
			kept = append(kept, t)
		}
	}
	return len(teams) - len(kept), Write(path, kept)
}

func AddToStart(path string, items []Team) error {
	teams, err := Read(path)
	if err != nil {
		return err
	}
	return Write(path, append(items, teams...))
}
