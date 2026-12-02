package equation

import (
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"sync"
)

const (
	Left     = -3.0
	Right    = 3.0
	Eps      = 1e-5
	ScanStep = 0.1
	maxIter  = 1000
)

func F(x float64) float64  { return x*x - x - 5 }
func DF(x float64) float64 { return 2*x - 1 }

type Segment struct{ A, B float64 }

type Result struct {
	Seg    Segment
	Method string
	Root   float64
	Iter   int
	Err    error
}

type Method struct {
	Name string
	Run  func(a, b float64) (root float64, iter int, err error)
}

func Methods() []Method {
	return []Method{
		{"Хорд", Chord},
		{"Ітерацій", Iterations},
	}
}

func Scan(a, b, h float64, workers int) []Segment {
	n := int(math.Round((b - a) / h))
	ch := make(chan Segment)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := w; i < n; i += workers {
				x1 := a + float64(i)*h
				x2 := a + float64(i+1)*h
				if F(x1)*F(x2) < 0 {
					ch <- Segment{x1, x2}
				}
			}
		}(w)
	}
	go func() {
		wg.Wait()
		close(ch)
	}()

	var segs []Segment
	for s := range ch {
		segs = append(segs, s)
	}
	sort.Slice(segs, func(i, j int) bool { return segs[i].A < segs[j].A })
	return segs
}

func Chord(a, b float64) (float64, int, error) {
	c, x := b, a
	if F(a) > 0 {
		c, x = a, b
	}
	for i := 1; i <= maxIter; i++ {
		den := F(c) - F(x)
		if den == 0 {
			panic("ділення на нуль у методі хорд")
		}
		next := x - F(x)*(c-x)/den
		if math.Abs(next-x) < Eps {
			return next, i, nil
		}
		x = next
	}
	return 0, maxIter, errors.New("метод хорд не збігся")
}

func Iterations(a, b float64) (float64, int, error) {
	k := math.Max(math.Abs(DF(a)), math.Abs(DF(b)))
	s := 1.0
	if DF((a+b)/2) < 0 {
		s = -1.0
	}
	q := math.Max(math.Abs(1-s*DF(a)/k), math.Abs(1-s*DF(b)/k))
	if q >= 1 {
		return 0, 0, errors.New("умова збіжності |phi'| < 1 не виконується")
	}

	x := (a + b) / 2
	for i := 1; i <= maxIter; i++ {
		next := x - s*F(x)/k
		if math.Abs(next-x) < Eps {
			return next, i, nil
		}
		x = next
	}
	return 0, maxIter, errors.New("метод ітерацій не збігся")
}

func Solve(seg Segment, m Method) (res Result) {
	res = Result{Seg: seg, Method: m.Name}
	defer func() {
		if r := recover(); r != nil {
			res.Err = fmt.Errorf("паніка: %v", r)
		}
	}()
	res.Root, res.Iter, res.Err = m.Run(seg.A, seg.B)
	return res
}

func SolveAll(segs []Segment, methods []Method) []Result {
	ch := make(chan Result)
	var wg sync.WaitGroup
	for _, s := range segs {
		for _, m := range methods {
			wg.Add(1)
			go func(s Segment, m Method) {
				defer wg.Done()
				ch <- Solve(s, m)
			}(s, m)
		}
	}
	go func() {
		wg.Wait()
		close(ch)
	}()

	var results []Result
	for r := range ch {
		results = append(results, r)
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Seg.A != results[j].Seg.A {
			return results[i].Seg.A < results[j].Seg.A
		}
		return results[i].Method < results[j].Method
	})
	return results
}

func ExactRoot(x float64) float64 {
	r1 := (1 - math.Sqrt(21)) / 2
	r2 := (1 + math.Sqrt(21)) / 2
	if math.Abs(x-r1) < math.Abs(x-r2) {
		return r1
	}
	return r2
}

func WriteReport(w io.Writer, segs []Segment, results []Result) {
	fmt.Fprintf(w, "Рівняння: x^2 - x - 5 = 0 на [%.0f; %.0f], eps = %g\n", Left, Right, Eps)
	fmt.Fprintf(w, "Відрізки локалізації (крок %.1f):", ScanStep)
	for _, s := range segs {
		fmt.Fprintf(w, " [%.1f; %.1f]", s.A, s.B)
	}
	fmt.Fprintln(w)

	fmt.Fprintf(w, "\n%-16s %-9s %-12s %-9s %-10s %-10s\n",
		"Відрізок", "Метод", "Корінь", "Ітерацій", "|f(x)|", "Похибка")
	for _, r := range results {
		seg := fmt.Sprintf("[%.1f; %.1f]", r.Seg.A, r.Seg.B)
		if r.Err != nil {
			fmt.Fprintf(w, "%-16s %-9s помилка: %v\n", seg, r.Method, r.Err)
			continue
		}
		fmt.Fprintf(w, "%-16s %-9s %-12.8f %-9d %-10.2e %-10.2e\n",
			seg, r.Method, r.Root, r.Iter, math.Abs(F(r.Root)), math.Abs(r.Root-ExactRoot(r.Root)))
	}

	fmt.Fprintln(w, "\nПорівняння:")
	n := len(Methods())
	for i := 0; i+n <= len(results); i += n {
		a, b := results[i], results[i+1]
		if a.Err != nil || b.Err != nil {
			continue
		}
		fmt.Fprintf(w, "Відрізок [%.1f; %.1f]: ", a.Seg.A, a.Seg.B)
		switch {
		case a.Iter < b.Iter:
			fmt.Fprintf(w, "менше ітерацій - %s (%d проти %d); ", a.Method, a.Iter, b.Iter)
		case a.Iter > b.Iter:
			fmt.Fprintf(w, "менше ітерацій - %s (%d проти %d); ", b.Method, b.Iter, a.Iter)
		default:
			fmt.Fprintf(w, "однакова кількість ітерацій (%d); ", a.Iter)
		}
		errA := math.Abs(a.Root - ExactRoot(a.Root))
		errB := math.Abs(b.Root - ExactRoot(b.Root))
		switch {
		case errA < errB:
			fmt.Fprintf(w, "точніший - %s\n", a.Method)
		case errA > errB:
			fmt.Fprintf(w, "точніший - %s\n", b.Method)
		default:
			fmt.Fprintln(w, "точність однакова")
		}
	}
}
