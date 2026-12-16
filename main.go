package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/books"
	"github.com/viktoriaplakida-code/laba3/analyzer"
)

const (
	appName = "Книжковий каталог"
	version = "lab-04"
)

var (
	generate         = books.Generate
	generateWithSeed = books.GenerateWithSeed
	now              = time.Now
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		printHelp(stdout)
		return 2
	}
	switch args[0] {
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)
	case "help":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда help не приймає параметри.")
			return 2
		}
		printHelp(stdout)
		return 0
	case "version":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда version не приймає параметри.")
			return 2
		}
		fmt.Fprintln(stdout, appName+" "+version)
		return 0
	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q.\n", args[0])
		return 2
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "%s — Варіант 27: Книжковий каталог (ЛР №4)\n", appName)
	fmt.Fprintln(w, "Підкоманди:")
	fmt.Fprintln(w, "  analyze  проаналізувати кількість сторінок книг")
	fmt.Fprintln(w, "  help     показати довідку")
	fmt.Fprintln(w, "  version  показати версію")
	fmt.Fprintln(w, "\nВикористання:")
	fmt.Fprintln(w, "  go run . -- analyze --count 20 --subject \"Фентезі\"")
	fmt.Fprintln(w, "  go run . -- analyze --count 20 --subject \"Фентезі\" --seed 42")
	fmt.Fprintln(w, "  go run . -- analyze --mode online --count 20 --subject \"Фентезі\" --save dataset.json")
	fmt.Fprintln(w, "  go run . -- analyze --mode offline")
	fmt.Fprintln(w, "  go run . -- analyze --mode offline --input dataset.json --report report.html")
	fmt.Fprintln(w, "\nТиповий режим online потребує --count і --subject та забороняє --input.")
	fmt.Fprintln(w, "У offline заборонені --count, --subject, --seed і --save; типовий вхід: dataset.json.")
	fmt.Fprintln(w, "Наявні --save і --report не перезаписуються.")
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	count := 0
	subject := ""
	seed := int64(0)
	hasSeed := false
	mode := "online"
	savePath := ""
	inputPath := ""
	reportPath := ""

	fs.IntVar(&count, "count", 0, "кількість книг від 5 до 100")
	fs.StringVar(&subject, "subject", "", "жанр книг")
	fs.Func("seed", "seed для відтворюваної генерації", func(value string) error {
		var err error
		seed, err = parseSeed(value)
		if err != nil {
			return err
		}
		hasSeed = true
		return nil
	})
	fs.StringVar(&mode, "mode", "online", "online або offline")
	fs.StringVar(&savePath, "save", "", "новий JSON-файл")
	fs.StringVar(&inputPath, "input", "", "JSON-файл")
	fs.StringVar(&reportPath, "report", "", "новий HTML-файл")
	fs.Usage = func() {
		fmt.Fprintln(stdout, "Використання:")
		fmt.Fprintln(stdout, "  analyze --count <5-100> --subject <жанр> [--seed <число>] [--save <шлях>] [--report <шлях>]")
		fmt.Fprintln(stdout, "  analyze --mode offline [--input <dataset.json>] [--report <шлях>]")
		fmt.Fprintln(stdout, "\nПараметри:")
		fmt.Fprintln(stdout, "  --mode    online (типово) або offline")
		fmt.Fprintln(stdout, "  --count   кількість книг від 5 до 100 для online")
		fmt.Fprintln(stdout, "  --subject жанр книг для online")
		fmt.Fprintln(stdout, "  --seed    необов'язковий seed для online")
		fmt.Fprintln(stdout, "  --save    новий JSON-файл для online")
		fmt.Fprintln(stdout, "  --input   JSON-файл для offline (типово dataset.json)")
		fmt.Fprintln(stdout, "  --report  новий HTML-файл")
		fmt.Fprintln(stdout, "\nНаявні вихідні файли не перезаписуються.")
	}

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		fmt.Fprintln(stderr, "Помилка: неправильні аргументи або прапорець.")
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "Помилка: зайві позиційні аргументи: %q.\n", strings.Join(fs.Args(), " "))
		return 2
	}

	countSet, subjectSet, seedSet, saveSet, inputSet, reportSet, modeSet := false, false, false, false, false, false, false
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "count":
			countSet = true
		case "subject":
			subjectSet = true
		case "seed":
			seedSet = true
		case "save":
			saveSet = true
		case "input":
			inputSet = true
		case "report":
			reportSet = true
		case "mode":
			modeSet = true
		}
	})

	if modeSet && strings.TrimSpace(mode) == "" {
		fmt.Fprintln(stderr, "Помилка: --mode не може бути порожнім.")
		return 2
	}
	if mode != "online" && mode != "offline" {
		fmt.Fprintf(stderr, "Помилка: невідомий режим %q.\n", mode)
		return 2
	}

	if mode == "online" {
		if inputSet {
			fmt.Fprintln(stderr, "Помилка: --input заборонено в режимі online.")
			return 2
		}
		if saveSet && strings.TrimSpace(savePath) == "" {
			fmt.Fprintln(stderr, "Помилка: --save не може бути порожнім.")
			return 2
		}
		if reportSet && strings.TrimSpace(reportPath) == "" {
			fmt.Fprintln(stderr, "Помилка: --report не може бути порожнім.")
			return 2
		}
		if !countSet {
			fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --count не передано.")
			return 2
		}
		if count < 5 || count > 100 {
			fmt.Fprintln(stderr, "Помилка: --count має бути від 5 до 100.")
			return 2
		}
		if !subjectSet {
			fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --subject не передано.")
			return 2
		}
		subject = strings.TrimSpace(subject)
		if subject == "" {
			fmt.Fprintln(stderr, "Помилка: --subject не може бути порожнім.")
			return 2
		}
		if utf8.RuneCountInString(subject) > 100 {
			fmt.Fprintln(stderr, "Помилка: --subject не може бути довшим за 100 символів.")
			return 2
		}
	} else {
		if countSet {
			fmt.Fprintln(stderr, "Помилка: --count заборонено в режимі offline.")
			return 2
		}
		if subjectSet {
			fmt.Fprintln(stderr, "Помилка: --subject заборонено в режимі offline.")
			return 2
		}
		if seedSet || hasSeed {
			fmt.Fprintln(stderr, "Помилка: --seed заборонено в режимі offline.")
			return 2
		}
		if saveSet {
			fmt.Fprintln(stderr, "Помилка: --save заборонено в режимі offline.")
			return 2
		}
		if inputSet && strings.TrimSpace(inputPath) == "" {
			fmt.Fprintln(stderr, "Помилка: --input не може бути порожнім.")
			return 2
		}
		if reportSet && strings.TrimSpace(reportPath) == "" {
			fmt.Fprintln(stderr, "Помилка: --report не може бути порожнім.")
			return 2
		}
		if !inputSet {
			inputPath = "dataset.json"
		}
	}

	if saveSet && reportSet {
		same, err := samePath(savePath, reportPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка перевірки шляхів: %v\n", err)
			return 2
		}
		if same {
			fmt.Fprintln(stderr, "Помилка: --save і --report повинні вказувати різні файли.")
			return 2
		}
	}

	var dataset *analyzer.BookDataset
	var origin string
	var obtainedAt time.Time
	var seedPtr *int64

	if mode == "online" {
		var values []int
		var err error
		if hasSeed {
			values, err = generateWithSeed(count, subject, seed)
		} else {
			values, err = generate(count, subject)
		}
		if err != nil {
			fmt.Fprintf(stderr, "Помилка генерації: %v\n", err)
			return 1
		}
		dataset, err = analyzer.NewBookDataset(subject, values)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка даних: %v\n", err)
			return 1
		}
		origin = "generator"
		obtainedAt = now().UTC()
		if hasSeed {
			value := seed
			seedPtr = &value
		}
	} else {
		if reportSet {
			same, err := samePath(inputPath, reportPath)
			if err != nil {
				fmt.Fprintf(stderr, "Помилка перевірки шляхів: %v\n", err)
				return 2
			}
			if same {
				fmt.Fprintln(stderr, "Помилка: --input і --report повинні вказувати різні файли.")
				return 2
			}
		}
		stored, err := ReadDataset(inputPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка читання даних: %v\n", err)
			return 1
		}
		dataset, err = analyzer.NewBookDataset(stored.Subject, stored.Pages)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка даних: %v\n", err)
			return 1
		}
		origin = stored.Origin
		obtainedAt = stored.ObtainedAt
		seedPtr = stored.Seed
	}

	report, err := dataset.Analyze()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу: %v\n", err)
		return 1
	}
	printReport(stdout, dataset.Subject(), report)

	if saveSet || reportSet {
		var jsonBytes []byte
		if saveSet {
			stored := DatasetJSON{
				SchemaVersion: 1,
				VariantID:     "27",
				Subject:       dataset.Subject(),
				Count:         report.Count,
				Pages:         append([]int(nil), dataset.Pages...),
				Units:         "сторінок",
				Origin:        origin,
				ObtainedAt:    obtainedAt,
				Seed:          seedPtr,
			}
			jsonBytes, err = MarshalDataset(stored)
			if err != nil {
				fmt.Fprintf(stderr, "Помилка підготовки JSON: %v\n", err)
				return 1
			}
		}

		var htmlBytes []byte
		if reportSet {
			seedText := ""
			hasSeedInReport := seedPtr != nil
			if hasSeedInReport {
				seedText = strconv.FormatInt(*seedPtr, 10)
			}
			htmlBytes, err = RenderReport(RenderData{
				Title:       "Звіт книжкового каталогу",
				VariantID:   "27",
				VariantName: "Книжковий каталог",
				Subject:     dataset.Subject(),
				Origin:      origin,
				RunMode:     mode,
				ObtainedAt:  obtainedAt,
				GeneratedAt: now(),
				Pages:       dataset.Pages,
				Units:       "сторінок",
				Report:      report,
				Seed:        seedPtr,
				SeedText:    seedText,
				HasSeed:     hasSeedInReport,
			})
			if err != nil {
				fmt.Fprintf(stderr, "Помилка рендеринга шаблону: %v\n", err)
				return 1
			}
		}

		if saveSet {
			if err := WriteNewFile(savePath, jsonBytes); err != nil {
				fmt.Fprintf(stderr, "Помилка запису JSON %q: %v\n", savePath, err)
				return 1
			}
			fmt.Fprintf(stdout, "JSON-набір збережено: %s\n", savePath)
		}
		if reportSet {
			if err := WriteNewFile(reportPath, htmlBytes); err != nil {
				if saveSet {
					fmt.Fprintf(stderr, "Помилка запису HTML %q: %v. Створений раніше JSON: %s\n", reportPath, err, savePath)
				} else {
					fmt.Fprintf(stderr, "Помилка запису HTML %q: %v\n", reportPath, err)
				}
				return 1
			}
			fmt.Fprintf(stdout, "HTML-звіт створено: %s\n", reportPath)
		}
	}
	return 0
}

func samePath(a, b string) (bool, error) {
	absA, err := filepath.Abs(a)
	if err != nil {
		return false, err
	}
	absB, err := filepath.Abs(b)
	if err != nil {
		return false, err
	}
	return strings.EqualFold(filepath.Clean(absA), filepath.Clean(absB)), nil
}

func parseSeed(value string) (int64, error) {
	seed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("значення seed має бути цілим числом")
	}
	return seed, nil
}

func printReport(w io.Writer, subject string, report analyzer.BookReport) {
	fmt.Fprintf(w, "Жанр книг: %s\n", subject)
	fmt.Fprintf(w, "Кількість книг: %d\n", report.Count)
	fmt.Fprintln(w, "Кількість сторінок кожної книги:")
	for i, pages := range report.Pages {
		fmt.Fprintf(w, "Книга №%d: %d сторінок (%s)\n", i+1, pages, analyzer.CategoryName(pages))
	}
	fmt.Fprintf(w, "\nСума сторінок: %d\n", report.Sum)
	fmt.Fprintf(w, "Мінімум: %d сторінок\n", report.Min)
	fmt.Fprintf(w, "Максимум: %d сторінок\n", report.Max)
	fmt.Fprintf(w, "Середнє: %.2f сторінок\n", report.Average)
	fmt.Fprintln(w, "\nКАТЕГОРІЇ КНИГ")
	for _, category := range report.Categories {
		fmt.Fprintf(w, "%s (%s): %d\n", category.Name, category.Range, category.Count)
	}
	fmt.Fprintln(w, "\nПОВТОРИ")
	if len(report.Repeats) == 0 {
		fmt.Fprintln(w, "Повторів немає.")
	} else {
		for _, repeat := range report.Repeats {
			fmt.Fprintf(w, "%d сторінок — %d раз(и)\n", repeat.Pages, repeat.Count)
		}
	}
	fmt.Fprintln(w, "\nПЕРЕВІРКА МЕЖ КАТЕГОРІЙ")
	for _, pages := range []int{150, 151, 400, 401, 800, 801} {
		fmt.Fprintf(w, "%d сторінок -> %s\n", pages, analyzer.CategoryName(pages))
	}
}
