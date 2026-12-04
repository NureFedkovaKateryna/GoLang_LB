package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"flag"
	"fmt"
	"html/template"
	"log"
	mrand "math/rand"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Product struct {
	ID       int
	Name     string
	Price    float64
	Category string
}

type Item struct {
	Name  string
	Price float64
	Qty   int
}

type Order struct {
	ID       int
	Customer string
	Date     time.Time
	Items    []Item
}

func (o Order) Total() float64 {
	t := 0.0
	for _, i := range o.Items {
		t += i.Price * float64(i.Qty)
	}
	return t
}

type CartLine struct {
	ID    int
	Name  string
	Price float64
	Qty   int
	Sum   float64
}

type Store struct {
	mu       sync.Mutex
	products []Product
	nextID   int
	orders   []Order
	nextOrd  int
	carts    map[string]map[int]int
}

var st = &Store{carts: map[string]map[int]int{}, nextID: 1, nextOrd: 1}

func (s *Store) seed() {
	names := []struct {
		n, c string
		p    float64
	}{
		{"Ноутбук", "Комп'ютери", 32000}, {"Мишка", "Аксесуари", 450}, {"Клавіатура", "Аксесуари", 1200},
		{"Монітор", "Комп'ютери", 7800}, {"Навушники", "Аудіо", 2300}, {"Колонка", "Аудіо", 1900},
		{"Смартфон", "Телефони", 21000}, {"Чохол", "Аксесуари", 350}, {"Зарядний пристрій", "Аксесуари", 650},
		{"Флешка 64GB", "Накопичувачі", 400}, {"Веб-камера", "Комп'ютери", 1700}, {"Роутер", "Мережа", 1500},
	}
	for _, x := range names {
		s.products = append(s.products, Product{s.nextID, x.n, x.p, x.c})
		s.nextID++
	}
	r := mrand.New(mrand.NewSource(42))
	now := time.Now()
	for i := 0; i < 300; i++ {
		day := now.AddDate(0, 0, -r.Intn(30))
		d := time.Date(day.Year(), day.Month(), day.Day(), 8+r.Intn(13), r.Intn(60), 0, 0, time.Local)
		o := Order{ID: s.nextOrd, Customer: fmt.Sprintf("C%03d", 1+r.Intn(80)), Date: d}
		s.nextOrd++
		used := map[int]bool{}
		for k, n := 0, 1+r.Intn(4); k < n; k++ {
			idx := int(float64(len(s.products)) * r.Float64() * r.Float64())
			if used[idx] {
				continue
			}
			used[idx] = true
			p := s.products[idx]
			o.Items = append(o.Items, Item{p.Name, p.Price, 1 + r.Intn(2)})
		}
		s.orders = append(s.orders, o)
	}
}

func sid(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie("sid"); err == nil && c.Value != "" {
		return c.Value
	}
	b := make([]byte, 12)
	rand.Read(b)
	id := hex.EncodeToString(b)
	http.SetCookie(w, &http.Cookie{Name: "sid", Value: id, Path: "/", HttpOnly: true})
	return id
}

func (s *Store) cartLines(id string) ([]CartLine, float64) {
	var lines []CartLine
	total := 0.0
	for _, p := range s.products {
		if q := s.carts[id][p.ID]; q > 0 {
			l := CartLine{p.ID, p.Name, p.Price, q, p.Price * float64(q)}
			lines = append(lines, l)
			total += l.Sum
		}
	}
	return lines, total
}

type Bar struct {
	Label string
	Value float64
	Pct   int
}

type DayStat struct {
	Date           string
	Orders, Buyers int
	Pct            int
}

type Combo struct {
	Items string
	Count int
	Pct   int
}

type Analytics struct {
	TotalOrders, UniqueBuyers  int
	Avg, Median                float64
	Days                       []DayStat
	MinDay, MaxDay             string
	MinCnt, MaxCnt             int
	TopProduct                 string
	TopProducts                []Bar
	With                       []Bar
	Frequent, Rare             []Combo
	RareMin, RareMinCount      int
}

func toBars(m map[string]int, limit int) []Bar {
	var b []Bar
	for k, v := range m {
		b = append(b, Bar{Label: k, Value: float64(v)})
	}
	sort.Slice(b, func(i, j int) bool {
		if b[i].Value != b[j].Value {
			return b[i].Value > b[j].Value
		}
		return b[i].Label < b[j].Label
	})
	if limit > 0 && len(b) > limit {
		b = b[:limit]
	}
	if len(b) > 0 {
		mx := b[0].Value
		for i := range b {
			b[i].Pct = int(b[i].Value / mx * 100)
		}
	}
	return b
}

func (s *Store) analytics() Analytics {
	var a Analytics
	if len(s.orders) == 0 {
		return a
	}
	a.TotalOrders = len(s.orders)
	buyers := map[string]bool{}
	var totals []float64
	sum := 0.0
	perDay := map[string]int{}
	perDayBuyers := map[string]map[string]bool{}
	prodCnt := map[string]int{}
	combos := map[string]int{}
	minD, maxD := s.orders[0].Date, s.orders[0].Date

	type ordNames struct{ names []string }
	var all []ordNames

	for _, o := range s.orders {
		buyers[o.Customer] = true
		t := o.Total()
		totals = append(totals, t)
		sum += t
		d := o.Date.Format("2006-01-02")
		perDay[d]++
		if perDayBuyers[d] == nil {
			perDayBuyers[d] = map[string]bool{}
		}
		perDayBuyers[d][o.Customer] = true
		if o.Date.Before(minD) {
			minD = o.Date
		}
		if o.Date.After(maxD) {
			maxD = o.Date
		}
		set := map[string]bool{}
		for _, it := range o.Items {
			set[it.Name] = true
		}
		var names []string
		for n := range set {
			names = append(names, n)
			prodCnt[n]++
		}
		sort.Strings(names)
		all = append(all, ordNames{names})
		for i := 0; i < len(names); i++ {
			for j := i + 1; j < len(names); j++ {
				combos[names[i]+" + "+names[j]]++
				for k := j + 1; k < len(names); k++ {
					combos[names[i]+" + "+names[j]+" + "+names[k]]++
				}
			}
		}
	}
	a.UniqueBuyers = len(buyers)
	a.Avg = sum / float64(len(totals))
	sort.Float64s(totals)
	n := len(totals)
	if n%2 == 1 {
		a.Median = totals[n/2]
	} else {
		a.Median = (totals[n/2-1] + totals[n/2]) / 2
	}
	first := time.Date(minD.Year(), minD.Month(), minD.Day(), 0, 0, 0, 0, time.Local)
	last := time.Date(maxD.Year(), maxD.Month(), maxD.Day(), 0, 0, 0, 0, time.Local)
	a.MinCnt, a.MaxCnt = 1<<30, -1
	mx := 0
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		k := d.Format("2006-01-02")
		c := perDay[k]
		a.Days = append(a.Days, DayStat{Date: k, Orders: c, Buyers: len(perDayBuyers[k])})
		if c < a.MinCnt {
			a.MinCnt, a.MinDay = c, k
		}
		if c > a.MaxCnt {
			a.MaxCnt, a.MaxDay = c, k
		}
		if c > mx {
			mx = c
		}
	}
	for i := range a.Days {
		if mx > 0 {
			a.Days[i].Pct = a.Days[i].Orders * 100 / mx
		}
	}

	a.TopProducts = toBars(prodCnt, 12)
	if len(a.TopProducts) > 0 {
		a.TopProduct = a.TopProducts[0].Label
		with := map[string]int{}
		for _, o := range all {
			has := false
			for _, nm := range o.names {
				if nm == a.TopProduct {
					has = true
				}
			}
			if has {
				for _, nm := range o.names {
					if nm != a.TopProduct {
						with[nm]++
					}
				}
			}
		}
		a.With = toBars(with, 5)
	}

	var cs []Combo
	for k, v := range combos {
		cs = append(cs, Combo{Items: k, Count: v})
	}
	sort.Slice(cs, func(i, j int) bool {
		if cs[i].Count != cs[j].Count {
			return cs[i].Count > cs[j].Count
		}
		return cs[i].Items < cs[j].Items
	})
	if len(cs) > 0 {
		top := cs[0].Count
		for i := 0; i < len(cs) && i < 10; i++ {
			c := cs[i]
			c.Pct = c.Count * 100 / top
			a.Frequent = append(a.Frequent, c)
		}
		a.RareMin = cs[len(cs)-1].Count
		for i := len(cs) - 1; i >= 0 && cs[i].Count == a.RareMin; i-- {
			a.RareMinCount++
		}
		for i := len(cs) - 1; i >= 0 && len(a.Rare) < 10; i-- {
			if cs[i].Count == a.RareMin {
				a.Rare = append(a.Rare, Combo{Items: cs[i].Items, Count: cs[i].Count})
			}
		}
	}
	return a
}

func luhn(num string) bool {
	sum, alt := 0, false
	for i := len(num) - 1; i >= 0; i-- {
		d := int(num[i] - '0')
		if alt {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		alt = !alt
	}
	return sum%10 == 0
}

func validateCard(num, exp, cvv, holder string) string {
	num = strings.ReplaceAll(num, " ", "")
	if len(num) < 13 || len(num) > 19 || strings.Trim(num, "0123456789") != "" || !luhn(num) {
		return "Невірний номер картки"
	}
	t, err := time.Parse("01/06", strings.TrimSpace(exp))
	if err != nil || t.AddDate(0, 1, 0).Before(time.Now()) {
		return "Невірний або прострочений термін дії (формат MM/YY)"
	}
	if len(cvv) != 3 || strings.Trim(cvv, "0123456789") != "" {
		return "CVV має містити 3 цифри"
	}
	if strings.TrimSpace(holder) == "" {
		return "Вкажіть власника картки"
	}
	return ""
}

var templatesFS embed.FS

var tpls = map[string]*template.Template{}

func initTemplates() {
    for _, name := range []string{"catalog", "cart", "receipt", "admin", "analytics"} {
        tpls[name] = template.Must(
            template.ParseFS(templatesFS, "templates/layout.html", "templates/"+name+".html"),
        )
    }
}

func render(w http.ResponseWriter, name string, data map[string]any) {
	if data["Error"] == nil {
		data["Error"] = ""
	}
	if data["Msg"] == nil {
		data["Msg"] = ""
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tpls[name].ExecuteTemplate(w, "layout", data); err != nil {
		log.Println(err)
	}
}

func catalog(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	sid(w, r)
	st.mu.Lock()
	defer st.mu.Unlock()
	render(w, "catalog", map[string]any{"Products": st.products, "Msg": r.URL.Query().Get("msg")})
}

func cartAdd(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	qty, _ := strconv.Atoi(r.FormValue("qty"))
	if qty < 1 {
		qty = 1
	}
	s := sid(w, r)
	st.mu.Lock()
	exists := false
	for _, p := range st.products {
		if p.ID == id {
			exists = true
		}
	}
	if exists {
		if st.carts[s] == nil {
			st.carts[s] = map[int]int{}
		}
		st.carts[s][id] += qty
	}
	st.mu.Unlock()
	http.Redirect(w, r, "/?msg=Товар+додано+до+кошика", http.StatusSeeOther)
}

func cartRemove(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	s := sid(w, r)
	st.mu.Lock()
	delete(st.carts[s], id)
	st.mu.Unlock()
	http.Redirect(w, r, "/cart", http.StatusSeeOther)
}

func showCart(w http.ResponseWriter, r *http.Request, errMsg string) {
	s := sid(w, r)
	st.mu.Lock()
	lines, total := st.cartLines(s)
	st.mu.Unlock()
	render(w, "cart", map[string]any{"Lines": lines, "Total": total, "Error": errMsg})
}

func cart(w http.ResponseWriter, r *http.Request) { showCart(w, r, "") }

func pay(w http.ResponseWriter, r *http.Request) {
	s := sid(w, r)
	r.ParseForm()
	sel := map[int]bool{}
	for _, v := range r.Form["sel"] {
		if id, err := strconv.Atoi(v); err == nil {
			sel[id] = true
		}
	}
	if len(sel) == 0 {
		showCart(w, r, "Оберіть хоча б один товар для оплати")
		return
	}
	if e := validateCard(r.FormValue("card"), r.FormValue("exp"), r.FormValue("cvv"), r.FormValue("holder")); e != "" {
		showCart(w, r, e)
		return
	}
	st.mu.Lock()
	var items []Item
	for _, p := range st.products {
		if q := st.carts[s][p.ID]; q > 0 && sel[p.ID] {
			items = append(items, Item{p.Name, p.Price, q})
			delete(st.carts[s], p.ID)
		}
	}
	if len(items) == 0 {
		st.mu.Unlock()
		showCart(w, r, "Вибраних товарів немає в кошику")
		return
	}
	o := Order{ID: st.nextOrd, Customer: "web-" + s[:6], Date: time.Now(), Items: items}
	st.nextOrd++
	st.orders = append(st.orders, o)
	st.mu.Unlock()
	render(w, "receipt", map[string]any{"Order": o})
}


func adminPage(w http.ResponseWriter, r *http.Request) {
    if !isAdmin(r) {
        render(w, "admin", map[string]any{
            "Authenticated": false,
        })
        return
    }

    st.mu.Lock()
    defer st.mu.Unlock()

    render(w, "admin", map[string]any{
        "Authenticated": true,
        "Products": st.products,
        "Msg": r.URL.Query().Get("msg"),
    })
}

func adminLogin(w http.ResponseWriter, r *http.Request) {
    username := r.FormValue("username")
    password := r.FormValue("password")

    if username != "admin" || password != "admin" {
        render(w, "admin", map[string]any{
            "Authenticated": false,
            "Error": "Неправильний логін або пароль",
        })
        return
    }

    b := make([]byte, 32)
    if _, err := rand.Read(b); err != nil {
        http.Error(w, "Помилка створення сесії", http.StatusInternalServerError)
        return
    }

    token := hex.EncodeToString(b)

    adminSessionMu.Lock()
    adminSessions[token] = true
    adminSessionMu.Unlock()

    http.SetCookie(w, &http.Cookie{
        Name:     "admin_session",
        Value:    token,
        Path:     "/",
        HttpOnly: true,
        SameSite: http.SameSiteStrictMode,
    })

    http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func adminLogout(w http.ResponseWriter, r *http.Request) {
    cookie, err := r.Cookie("admin_session")
    if err == nil {
        adminSessionMu.Lock()
        delete(adminSessions, cookie.Value)
        adminSessionMu.Unlock()
    }

    http.SetCookie(w, &http.Cookie{
        Name:     "admin_session",
        Value:    "",
        Path:     "/",
        HttpOnly: true,
        MaxAge:   -1,
    })

    http.Redirect(w, r, "/admin", http.StatusSeeOther)
}


func adminAdd(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name"))
	cat := strings.TrimSpace(r.FormValue("category"))
	price, err := strconv.ParseFloat(r.FormValue("price"), 64)
	if name == "" || err != nil || price <= 0 {
		http.Error(w, "Некоректні дані", http.StatusBadRequest)
		return
	}
	st.mu.Lock()
	st.products = append(st.products, Product{st.nextID, name, price, cat})
	st.nextID++
	st.mu.Unlock()
	http.Redirect(w, r, "/admin?msg=Товар+додано", http.StatusSeeOther)
}

func adminDelete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	st.mu.Lock()
	for i, p := range st.products {
		if p.ID == id {
			st.products = append(st.products[:i], st.products[i+1:]...)
			break
		}
	}
	for _, c := range st.carts {
		delete(c, id)
	}
	st.mu.Unlock()
	http.Redirect(w, r, "/admin?msg=Товар+видалено", http.StatusSeeOther)
}

func analyticsPage(w http.ResponseWriter, r *http.Request) {
	st.mu.Lock()
	a := st.analytics()
	st.mu.Unlock()
	render(w, "analytics", map[string]any{"A": a})
}


var adminSessions = make(map[string]bool)
var adminSessionMu sync.Mutex

func isAdmin(r *http.Request) bool {
    cookie, err := r.Cookie("admin_session")
    if err != nil {
        return false
    }

    adminSessionMu.Lock()
    defer adminSessionMu.Unlock()

    return adminSessions[cookie.Value]
}

func adminAuth(h http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if !isAdmin(r) {
            http.Error(w, "Потрібна авторизація", http.StatusUnauthorized)
            return
        }
        h(w, r)
    }
}

func post(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не дозволено", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	}
}

func main() {
	port := flag.String("port", "8090", "порт HTTP-сервера")
	flag.Parse()
	st.seed()
	initTemplates()
	http.HandleFunc("/", catalog)
	http.HandleFunc("/cart", cart)
	http.HandleFunc("/cart/add", post(cartAdd))
	http.HandleFunc("/cart/remove", post(cartRemove))
	http.HandleFunc("/pay", post(pay))
	http.HandleFunc("/analytics", analyticsPage)
	http.HandleFunc("/admin", adminPage)
	http.HandleFunc("/admin/login", post(adminLogin))
	http.HandleFunc("/admin/logout", post(adminAuth(adminLogout)))
	http.HandleFunc("/admin/add", adminAuth(post(adminAdd)))
	http.HandleFunc("/admin/delete", adminAuth(post(adminDelete)))
	ln, err := net.Listen("tcp", "127.0.0.1:"+*port)
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			log.Fatal(err)
		}
	}
	log.Println("Магазин: http://" + ln.Addr().String())
	log.Fatal(http.Serve(ln, nil))
}
