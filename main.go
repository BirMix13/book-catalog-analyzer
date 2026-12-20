package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/BirMix13/book-catalog-analyzer/analyzer"
	"github.com/BirMix13/book-catalog-analyzer/report"
	"github.com/BirMix13/book-catalog-analyzer/storage"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/books"
)

const (
	appName            = "book-catalog-analyzer"
	appVersion         = "0.4.0"
	defaultDatasetPath = "dataset.json"

	exitOK       = 0
	exitUsageErr = 2
	exitRunErr   = 1
)

// deps дозволяє підміняти генератор і годинник у тестах (зокрема довести 0 викликів генератора в offline).
type deps struct {
	generate         func(count int, subject string) ([]int, error)
	generateWithSeed func(count int, subject string, seed int64) ([]int, error)
	now              func() time.Time
}

func defaultDeps() deps {
	return deps{
		generate:         books.Generate,
		generateWithSeed: books.GenerateWithSeed,
		now:              time.Now,
	}
}

type analyzeConfig struct {
	mode       string
	count      int
	subject    string
	hasSeed    bool
	seed       int64
	hasSave    bool
	savePath   string
	inputPath  string
	hasReport  bool
	reportPath string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	return runWithDeps(args, stdout, stderr, defaultDeps())
}

func runWithDeps(args []string, stdout, stderr io.Writer, d deps) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Помилка: не вказано підкоманду.")
		printUsage(stderr)
		return exitUsageErr
	}

	subcmd := args[0]
	subArgs := args[1:]

	switch subcmd {
	case "analyze":
		return runAnalyze(subArgs, stdout, stderr, d)
	case "export-boundaries":
		return runExportBoundaries(subArgs, stdout, stderr)
	case "help", "-h", "--help":
		if len(subArgs) > 0 {
			fmt.Fprintf(stderr, "Помилка: підкоманда help не приймає додаткових аргументів (%v).\n", subArgs)
			printUsage(stderr)
			return exitUsageErr
		}
		printUsage(stdout)
		return exitOK
	case "version":
		if len(subArgs) > 0 {
			fmt.Fprintf(stderr, "Помилка: підкоманда version не приймає додаткових аргументів (%v).\n", subArgs)
			printUsage(stderr)
			return exitUsageErr
		}
		fmt.Fprintf(stdout, "%s v%s (Варіант 27: Книжковий каталог)\n", appName, appVersion)
		return exitOK
	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q.\n", subcmd)
		printUsage(stderr)
		return exitUsageErr
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, "%s — CLI-аналізатор книжкового каталогу (Варіант 27: Книжковий каталог)\n", appName)
	fmt.Fprintln(w, "\nВикористання:")
	fmt.Fprintf(w, "  %s <підкоманда> [прапорці]\n", appName)
	fmt.Fprintln(w, "\nПідкоманди:")
	fmt.Fprintln(w, "  analyze   Проаналізувати каталог книг у режимі online (типовий) або offline")
	fmt.Fprintln(w, "  help      Показати цю довідку")
	fmt.Fprintln(w, "  version   Показати версію програми")
	fmt.Fprintln(w, "\nРежими analyze:")
	fmt.Fprintln(w, "  online    Генерує новий набір (--count, --subject, [--seed], [--save], [--report])")
	fmt.Fprintf(w, "  offline   Читає JSON-файл без генератора ([--input], типово %s; [--report])\n", defaultDatasetPath)
	fmt.Fprintln(w, "\nПримітки:")
	fmt.Fprintln(w, "  - Типові шляхи обчислюються від поточного робочого каталогу.")
	fmt.Fprintln(w, "  - Наявні файли для --save і --report не перезаписуються.")
	fmt.Fprintln(w, "\nПриклади:")
	fmt.Fprintf(w, "  %s analyze --count 20 --subject \"history\" --seed 42\n", appName)
	fmt.Fprintf(w, "  %s analyze --mode online --count 20 --subject \"history\" --seed 42 --save %s\n", appName, defaultDatasetPath)
	fmt.Fprintf(w, "  %s analyze --mode offline\n", appName)
	fmt.Fprintf(w, "  %s analyze --mode offline --input %s --report report-offline.html\n", appName, defaultDatasetPath)
	fmt.Fprintf(w, "  %s analyze -h\n", appName)
	fmt.Fprintln(w, "  export-boundaries  Експортувати книги на межах категорій у JSON")
	fmt.Fprintf(w, "  %s export-boundaries --input %s --output boundaries.json\n", appName, defaultDatasetPath)
}

func parseAnalyzeArgs(args []string, stdout, stderr io.Writer) (analyzeConfig, int, bool) {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)
	// Вимикаємо автоматичний друк довідки у stderr, щоб розділити -h (stdout) і помилки (stderr).
	fs.Usage = func() {}

	mode := fs.String("mode", report.ModeOnline, "режим роботи: online (типовий) або offline")
	count := fs.Int("count", 0, "кількість книг для генерації (5..100, обов'язковий у online)")
	subject := fs.String("subject", "", "книжкова категорія (до 100 символів, обов'язковий у online)")
	seed := fs.Int64("seed", 0, "фіксований seed для відтворюваної генерації (необов'язковий у online)")
	savePath := fs.String("save", "", "шлях нового JSON-файла (необов'язковий у online, без перезапису)")
	inputPath := fs.String("input", defaultDatasetPath, "шлях JSON-файла для читання (необов'язковий у offline; типово dataset.json)")
	reportPath := fs.String("report", "", "шлях нового HTML-файла (необов'язковий, без перезапису)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printAnalyzeUsage(stdout, fs)
			return analyzeConfig{}, exitOK, false
		}
		printAnalyzeUsage(stderr, fs)
		return analyzeConfig{}, exitUsageErr, false
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "Помилка: зайві позиційні аргументи: %v\n", fs.Args())
		printAnalyzeUsage(stderr, fs)
		return analyzeConfig{}, exitUsageErr, false
	}

	// Фіксуємо факт передачі прапорця, щоб ловити заборонені прапорці та --seed 0 / --save "".
	visited := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		visited[f.Name] = true
	})

	switch *mode {
	case report.ModeOnline:
		if visited["input"] {
			fmt.Fprintln(stderr, "Помилка аргументів: прапорець --input заборонений у режимі online.")
			printAnalyzeUsage(stderr, fs)
			return analyzeConfig{}, exitUsageErr, false
		}
		if !visited["count"] {
			fmt.Fprintln(stderr, "Помилка: у режимі online обов'язковий прапорець --count.")
			printAnalyzeUsage(stderr, fs)
			return analyzeConfig{}, exitUsageErr, false
		}
		if !visited["subject"] {
			fmt.Fprintln(stderr, "Помилка: у режимі online обов'язковий прапорець --subject.")
			printAnalyzeUsage(stderr, fs)
			return analyzeConfig{}, exitUsageErr, false
		}
		if err := analyzer.ValidateCount(*count); err != nil {
			fmt.Fprintf(stderr, "Помилка аргументів: %v\n", err)
			return analyzeConfig{}, exitUsageErr, false
		}
		cleanSubject, err := analyzer.ValidateSubject(*subject)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка аргументів: %v\n", err)
			return analyzeConfig{}, exitUsageErr, false
		}
		if visited["save"] && strings.TrimSpace(*savePath) == "" {
			fmt.Fprintln(stderr, "Помилка аргументів: прапорець --save не може бути порожнім.")
			return analyzeConfig{}, exitUsageErr, false
		}
		if visited["report"] && strings.TrimSpace(*reportPath) == "" {
			fmt.Fprintln(stderr, "Помилка аргументів: прапорець --report не може бути порожнім.")
			return analyzeConfig{}, exitUsageErr, false
		}
		if visited["save"] && visited["report"] {
			same, err := storage.SamePath(*savePath, *reportPath)
			if err != nil {
				fmt.Fprintf(stderr, "Помилка перевірки шляхів: %v\n", err)
				return analyzeConfig{}, exitRunErr, false
			}
			if same {
				fmt.Fprintln(stderr, "Помилка аргументів: шляхи --save і --report не можуть вказувати на один файл.")
				return analyzeConfig{}, exitUsageErr, false
			}
		}

		return analyzeConfig{
			mode:       report.ModeOnline,
			count:      *count,
			subject:    cleanSubject,
			hasSeed:    visited["seed"],
			seed:       *seed,
			hasSave:    visited["save"],
			savePath:   *savePath,
			hasReport:  visited["report"],
			reportPath: *reportPath,
		}, exitOK, true

	case report.ModeOffline:
		// Перевіряємо у фіксованому порядку, бо ітерація по map у Go випадкова.
		for _, name := range []string{"count", "subject", "seed", "save"} {
			if visited[name] {
				fmt.Fprintf(stderr, "Помилка аргументів: прапорець --%s заборонений у режимі offline.\n", name)
				printAnalyzeUsage(stderr, fs)
				return analyzeConfig{}, exitUsageErr, false
			}
		}
		if visited["input"] && strings.TrimSpace(*inputPath) == "" {
			fmt.Fprintln(stderr, "Помилка аргументів: прапорець --input не може бути порожнім.")
			return analyzeConfig{}, exitUsageErr, false
		}
		if visited["report"] && strings.TrimSpace(*reportPath) == "" {
			fmt.Fprintln(stderr, "Помилка аргументів: прапорець --report не може бути порожнім.")
			return analyzeConfig{}, exitUsageErr, false
		}
		if visited["report"] {
			same, err := storage.SamePath(*inputPath, *reportPath)
			if err != nil {
				fmt.Fprintf(stderr, "Помилка перевірки шляхів: %v\n", err)
				return analyzeConfig{}, exitRunErr, false
			}
			if same {
				fmt.Fprintln(stderr, "Помилка аргументів: шляхи --input і --report не можуть вказувати на один файл.")
				return analyzeConfig{}, exitUsageErr, false
			}
		}

		return analyzeConfig{
			mode:       report.ModeOffline,
			inputPath:  *inputPath,
			hasReport:  visited["report"],
			reportPath: *reportPath,
		}, exitOK, true

	default:
		fmt.Fprintf(stderr, "Помилка аргументів: невідомий режим %q (допустимі значення: online, offline).\n", *mode)
		printAnalyzeUsage(stderr, fs)
		return analyzeConfig{}, exitUsageErr, false
	}
}

func acquireOnlineDataset(cfg analyzeConfig, d deps) (storage.Dataset, error) {
	var (
		rawPages []int
		err      error
		seedPtr  *int64
	)
	if cfg.hasSeed {
		seedVal := cfg.seed
		seedPtr = &seedVal
		rawPages, err = d.generateWithSeed(cfg.count, cfg.subject, seedVal)
	} else {
		rawPages, err = d.generate(cfg.count, cfg.subject)
	}
	if err != nil {
		return storage.Dataset{}, fmt.Errorf("помилка генератора: %w", err)
	}
	if len(rawPages) != cfg.count {
		return storage.Dataset{}, fmt.Errorf("очікувалося %d значень, отримано %d", cfg.count, len(rawPages))
	}
	return storage.NewDataset(cfg.subject, rawPages, d.now(), seedPtr)
}

func runAnalyze(args []string, stdout, stderr io.Writer, d deps) int {
	cfg, code, ok := parseAnalyzeArgs(args, stdout, stderr)
	if !ok {
		return code
	}

	var (
		ds  storage.Dataset
		err error
	)
	if cfg.mode == report.ModeOnline {
		ds, err = acquireOnlineDataset(cfg, d)
	} else {
		ds, err = storage.LoadDatasetFile(cfg.inputPath)
	}
	if err != nil {
		fmt.Fprintf(stderr, "Помилка отримання даних: %v\n", err)
		return exitRunErr
	}

	catalog, err := analyzer.NewBookCatalog(ds.Subject, ds.Pages)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка перевірки даних: %v\n", err)
		return exitRunErr
	}

	analysis, err := catalog.Analyze()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу: %v\n", err)
		return exitRunErr
	}

	// Формуємо обидва вихідні буфери в пам'яті до створення будь-якого файла.
	var jsonBytes []byte
	if cfg.hasSave {
		jsonBytes, err = storage.EncodeDataset(ds)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка підготовки JSON: %v\n", err)
			return exitRunErr
		}
	}

	var htmlBytes []byte
	if cfg.hasReport {
		vm, err := report.BuildViewModel(ds, catalog, cfg.mode, d.now())
		if err != nil {
			fmt.Fprintf(stderr, "Помилка підготовки моделі звіту: %v\n", err)
			return exitRunErr
		}
		htmlBytes, err = report.Render(vm)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка формування HTML-звіту: %v\n", err)
			return exitRunErr
		}
	}

	// Записуємо JSON першим, потім HTML. Якщо HTML не запишеться — явно повідомляємо про вже створений JSON.
	jsonSaved := false
	if cfg.hasSave {
		if err := storage.WriteNew(cfg.savePath, jsonBytes); err != nil {
			fmt.Fprintf(stderr, "Помилка збереження JSON-набору: %v\n", err)
			return exitRunErr
		}
		jsonSaved = true
	}

	if cfg.hasReport {
		if err := storage.WriteNew(cfg.reportPath, htmlBytes); err != nil {
			fmt.Fprintf(stderr, "Помилка збереження HTML-звіту: %v\n", err)
			if jsonSaved {
				fmt.Fprintf(stderr, "Увага: JSON-набір уже збережено у %q; HTML-звіт не створено.\n", cfg.savePath)
			}
			return exitRunErr
		}
	}

	printReport(stdout, analysis, cfg.mode, ds, cfg.hasSave, cfg.savePath, cfg.hasReport, cfg.reportPath)
	return exitOK
}

func printAnalyzeUsage(w io.Writer, fs *flag.FlagSet) {
	fmt.Fprintf(w, "Використання:\n")
	fmt.Fprintf(w, "  %s analyze [--mode online] --count N --subject \"категорія\" [--seed S] [--save PATH] [--report PATH]\n", appName)
	fmt.Fprintf(w, "  %s analyze --mode offline [--input PATH] [--report PATH]\n\n", appName)
	fmt.Fprintln(w, "Прапорці:")
	prevOutput := fs.Output()
	fs.SetOutput(w)
	fs.PrintDefaults()
	fs.SetOutput(prevOutput)
	fmt.Fprintf(w, "\nТиповий шлях --input: %s (від поточного робочого каталогу). Наявні файли не перезаписуються.\n", defaultDatasetPath)
}

func printReport(w io.Writer, analysis analyzer.CatalogReport, mode string, ds storage.Dataset, hasSave bool, savePath string, hasReport bool, reportPath string) {
	fmt.Fprintf(w, "=== %s | Варіант 27: Книжковий каталог ===\n", appName)
	fmt.Fprintf(w, "Режим запуску: %s\n", mode)
	fmt.Fprintf(w, "Походження набору (origin): %s\n", ds.Origin)
	fmt.Fprintf(w, "Час отримання даних: %s\n", ds.CollectedAt)
	fmt.Fprintf(w, "Категорія (subject): %q\n", analysis.Subject)
	if ds.Seed != nil {
		fmt.Fprintf(w, "Seed генерації: %d\n", *ds.Seed)
	} else {
		fmt.Fprintln(w, "Seed генерації: не задано")
	}

	fmt.Fprintln(w, "\n--- Базова статистика ---")
	fmt.Fprintf(w, "Кількість книг: %d\n", analysis.TotalBooks)
	fmt.Fprintf(w, "Сумарна кількість сторінок: %d стор.\n", analysis.SumPages)
	fmt.Fprintf(w, "Мінімальна кількість сторінок: %d стор.\n", analysis.MinPages)
	fmt.Fprintf(w, "Максимальна кількість сторінок: %d стор.\n", analysis.MaxPages)
	fmt.Fprintf(w, "Середня кількість сторінок (середнє арифметичне): %.2f стор.\n", analysis.AveragePages)

	fmt.Fprintln(w, "\n--- Розподіл книг за обсягом (категорії) ---")
	for _, cat := range analysis.Categories {
		fmt.Fprintf(w, "%-30s : %d книг\n", cat.Category, cat.Count)
	}

	fmt.Fprintln(w, "\n--- Значення на межах категорій (150, 151, 400, 401, 800, 801) ---")
	if len(analysis.BoundaryHits) == 0 {
		fmt.Fprintln(w, "Значень безпосередньо на межах категорій у цьому наборі немає.")
	} else {
		for _, hit := range analysis.BoundaryHits {
			fmt.Fprintf(w, "Граничне значення: книга #%d має %d стор.\n", hit.BookNumber, hit.Pages)
		}
	}

	fmt.Fprintln(w, "\n--- Повторювані значення (O(n), порядок першої появи) ---")
	if len(analysis.Duplicates) == 0 {
		fmt.Fprintln(w, "Повторів не знайдено.")
	} else {
		for _, dup := range analysis.Duplicates {
			fmt.Fprintf(w, "Значення %d стор. повторюється %d раз(и)\n", dup.Pages, dup.Count)
		}
	}

	if hasSave || hasReport {
		fmt.Fprintln(w, "\n--- Збережені файли ---")
		if hasSave {
			fmt.Fprintf(w, "JSON-набір збережено: %s\n", savePath)
		}
		if hasReport {
			fmt.Fprintf(w, "HTML-звіт створено: %s\n", reportPath)
		}
	}
}



type exportBoundariesConfig struct {
	inputPath  string
	outputPath string
}

func parseExportBoundariesArgs(args []string, stdout, stderr io.Writer) (exportBoundariesConfig, int, bool) {
	fs := flag.NewFlagSet("export-boundaries", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}

	inputPath := fs.String("input", defaultDatasetPath, "шлях вхідного JSON-файла (необов'язковий; типово dataset.json)")
	outputPath := fs.String("output", "", "шлях нового JSON-файла з межами (обов'язковий, без перезапису)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printExportBoundariesUsage(stdout, fs)
			return exportBoundariesConfig{}, exitOK, false
		}
		printExportBoundariesUsage(stderr, fs)
		return exportBoundariesConfig{}, exitUsageErr, false
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "Помилка: зайві позиційні аргументи: %v\n", fs.Args())
		printExportBoundariesUsage(stderr, fs)
		return exportBoundariesConfig{}, exitUsageErr, false
	}

	visited := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		visited[f.Name] = true
	})

	if visited["input"] && strings.TrimSpace(*inputPath) == "" {
		fmt.Fprintln(stderr, "Помилка аргументів: прапорець --input не може бути порожнім.")
		return exportBoundariesConfig{}, exitUsageErr, false
	}
	if !visited["output"] {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --output.")
		printExportBoundariesUsage(stderr, fs)
		return exportBoundariesConfig{}, exitUsageErr, false
	}
	if strings.TrimSpace(*outputPath) == "" {
		fmt.Fprintln(stderr, "Помилка аргументів: прапорець --output не може бути порожнім.")
		return exportBoundariesConfig{}, exitUsageErr, false
	}

	same, err := storage.SamePath(*inputPath, *outputPath)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка перевірки шляхів: %v\n", err)
		return exportBoundariesConfig{}, exitRunErr, false
	}
	if same {
		fmt.Fprintln(stderr, "Помилка аргументів: шляхи --input і --output не можуть вказувати на один файл.")
		return exportBoundariesConfig{}, exitUsageErr, false
	}

	return exportBoundariesConfig{
		inputPath:  *inputPath,
		outputPath: *outputPath,
	}, exitOK, true
}

func printExportBoundariesUsage(w io.Writer, fs *flag.FlagSet) {
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintf(w, "  %s export-boundaries [--input PATH] --output PATH\n\n", appName)
	fmt.Fprintln(w, "Прапорці:")
	prevOutput := fs.Output()
	fs.SetOutput(w)
	fs.PrintDefaults()
	fs.SetOutput(prevOutput)
	fmt.Fprintf(w, "\nТиповий шлях --input: %s (від поточного робочого каталогу). Наявний файл --output не перезаписується.\n", defaultDatasetPath)
}

func runExportBoundaries(args []string, stdout, stderr io.Writer) int {
	cfg, code, ok := parseExportBoundariesArgs(args, stdout, stderr)
	if !ok {
		return code
	}

	ds, err := storage.LoadDatasetFile(cfg.inputPath)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка отримання даних: %v\n", err)
		return exitRunErr
	}

	catalog, err := analyzer.NewBookCatalog(ds.Subject, ds.Pages)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка перевірки даних: %v\n", err)
		return exitRunErr
	}

	analysis, err := catalog.Analyze()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу: %v\n", err)
		return exitRunErr
	}

	// Початкові 1-базові номери книжок (BookNumber) і порядок записів беруться прямо з аналізатора.
	books := make([]storage.BoundaryBook, 0, len(analysis.BoundaryHits))
	for _, hit := range analysis.BoundaryHits {
		books = append(books, storage.BoundaryBook{
			Index: hit.BookNumber,
			Pages: int(hit.Pages),
		})
	}

	payload := storage.BoundaryExport{
		Subject: analysis.Subject,
		Unit:    ds.Unit,
		Books:   books,
	}

	jsonBytes, err := storage.EncodeBoundaryExport(payload)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка підготовки JSON: %v\n", err)
		return exitRunErr
	}

	if err := storage.WriteNew(cfg.outputPath, jsonBytes); err != nil {
		fmt.Fprintf(stderr, "Помилка збереження JSON-файла меж: %v\n", err)
		return exitRunErr
	}

	fmt.Fprintf(stdout, "Експортовано граничних книг: %d\n", len(books))
	fmt.Fprintf(stdout, "JSON-файл меж збережено: %s\n", cfg.outputPath)
	return exitOK
}