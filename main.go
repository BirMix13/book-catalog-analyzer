package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/BirMix13/book-catalog-analyzer/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/books"
)

const (
	appName    = "book-catalog-analyzer"
	appVersion = "0.3.0"

	exitOK       = 0
	exitUsageErr = 2
	exitRunErr   = 1
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Помилка: не вказано підкоманду.")
		printUsage(stderr)
		return exitUsageErr
	}

	subcmd := args[0]
	subArgs := args[1:]

	switch subcmd {
	case "analyze":
		return runAnalyze(subArgs, stdout, stderr)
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
	fmt.Fprintln(w, "  analyze   Згенерувати та проаналізувати каталог книг (--count, --subject, [--seed], [--order])")
	fmt.Fprintln(w, "  help      Показати цю довідку")
	fmt.Fprintln(w, "  version   Показати версію програми")
	fmt.Fprintln(w, "\nПриклади:")
	fmt.Fprintf(w, "  %s analyze --count 20 --subject \"science fiction\"\n", appName)
	fmt.Fprintf(w, "  %s analyze --count 20 --subject \"science fiction\" --seed 42\n", appName)
	fmt.Fprintf(w, "  %s analyze --count 20 --subject \"science fiction\" --seed 42 --order pages-desc\n", appName)
	fmt.Fprintf(w, "  %s analyze -h\n", appName)
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)
	// Вимикаємо автоматичний друк довідки у stderr, щоб самостійно розділити -h (stdout) і помилки (stderr).
	fs.Usage = func() {}

	count := fs.Int("count", 0, "кількість книг для генерації (від 5 до 100, обов'язковий)")
	subject := fs.String("subject", "", "книжкова категорія (непорожній рядок до 100 символів, обов'язковий)")
	seed := fs.Int64("seed", 0, "фіксований seed для відтворюваної генерації (необов'язковий)")

	orderRaw := fs.String("order", string(analyzer.OrderOriginal), "порядок виводу книг: original, pages-asc або pages-desc")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printAnalyzeUsage(stdout, fs)
			return exitOK
		}
		printAnalyzeUsage(stderr, fs)
		return exitUsageErr
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "Помилка: зайві позиційні аргументи: %v\n", fs.Args())
		printAnalyzeUsage(stderr, fs)
		return exitUsageErr
	}

	// Фіксуємо саме факт передачі прапорця (навіть якщо передано --seed 0 або --count 0).
	visited := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		visited[f.Name] = true
	})

	if !visited["count"] {
		fmt.Fprintln(stderr, "Помилка: не вказано обов'язковий прапорець --count.")
		printAnalyzeUsage(stderr, fs)
		return exitUsageErr
	}
	if !visited["subject"] {
		fmt.Fprintln(stderr, "Помилка: не вказано обов'язковий прапорець --subject.")
		printAnalyzeUsage(stderr, fs)
		return exitUsageErr
	}

	if err := analyzer.ValidateCount(*count); err != nil {
		fmt.Fprintf(stderr, "Помилка аргументів: %v\n", err)
		return exitUsageErr
	}
	cleanSubject, err := analyzer.ValidateSubject(*subject)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аргументів: %v\n", err)
		return exitUsageErr
	}

	order, err := analyzer.ValidateOrder(*orderRaw)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аргументів: %v\n", err)
		return exitUsageErr
	}

	var rawPages []int
	hasSeed := visited["seed"]
	if hasSeed {
		rawPages, err = books.GenerateWithSeed(*count, cleanSubject, *seed)
	} else {
		rawPages, err = books.Generate(*count, cleanSubject)
	}
	if err != nil {
		fmt.Fprintf(stderr, "Помилка генератора: %v\n", err)
		return exitRunErr
	}

	if len(rawPages) != *count {
		fmt.Fprintf(stderr, "Помилка даних: очікувалося %d значень, отримано %d.\n", *count, len(rawPages))
		return exitRunErr
	}

	catalog, err := analyzer.NewBookCatalog(cleanSubject, rawPages)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка перевірки даних: %v\n", err)
		return exitRunErr
	}

	report, err := catalog.Analyze()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу: %v\n", err)
		return exitRunErr
	}

	rows, err := catalog.BookRows(order)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка формування списку книг: %v\n", err)
		return exitRunErr
	}

	printReport(stdout, report, hasSeed, *seed, order, rows)
	return exitOK

}

func printAnalyzeUsage(w io.Writer, fs *flag.FlagSet) {
	fmt.Fprintf(w, "Використання: %s analyze --count N --subject \"категорія\" [--seed S] [--order original|pages-asc|pages-desc]\n\n", appName)
	fmt.Fprintln(w, "Прапорці:")
	prevOutput := fs.Output()
	fs.SetOutput(w)
	fs.PrintDefaults()
	fs.SetOutput(prevOutput)
}

func printReport(w io.Writer, report analyzer.CatalogReport, hasSeed bool, seed int64, order analyzer.SortOrder, rows []analyzer.BookRow) {
	fmt.Fprintf(w, "=== %s | Варіант 27: Книжковий каталог ===\n", appName)
	fmt.Fprintf(w, "Категорія (subject): %q\n", report.Subject)
	if hasSeed {
		fmt.Fprintf(w, "Режим генерації: фіксований seed (%d)\n", seed)
	} else {
		fmt.Fprintln(w, "Режим генерації: стандартний (без seed)")
	}

	fmt.Fprintln(w, "\n--- Базова статистика ---")
	fmt.Fprintf(w, "Кількість книг: %d\n", report.TotalBooks)
	fmt.Fprintf(w, "Сумарна кількість сторінок: %d стор.\n", report.SumPages)
	fmt.Fprintf(w, "Мінімальна кількість сторінок: %d стор.\n", report.MinPages)
	fmt.Fprintf(w, "Максимальна кількість сторінок: %d стор.\n", report.MaxPages)
	fmt.Fprintf(w, "Середня кількість сторінок: %.2f стор.\n", report.AveragePages)

	fmt.Fprintln(w, "\n--- Розподіл книг за обсягом (категорії) ---")
	for _, cat := range report.Categories {
		fmt.Fprintf(w, "%-30s : %d книг\n", cat.Category, cat.Count)
	}

	fmt.Fprintln(w, "\n--- Значення на межах категорій (150, 151, 400, 401, 800, 801) ---")
	if len(report.BoundaryHits) == 0 {
		fmt.Fprintln(w, "Значень безпосередньо на межах категорій у цьому наборі немає.")
	} else {
		for _, hit := range report.BoundaryHits {
			fmt.Fprintf(w, "Граничне значення: книга #%d має %d стор.\n", hit.BookNumber, hit.Pages)
		}
	}

	fmt.Fprintln(w, "\n--- Повторювані значення (O(n), порядок першої появи) ---")
	if len(report.Duplicates) == 0 {
		fmt.Fprintln(w, "Повторів не знайдено.")
	} else {
		for _, dup := range report.Duplicates {
			fmt.Fprintf(w, "Значення %d стор. повторюється %d раз(и)\n", dup.Pages, dup.Count)
		}
	}

	fmt.Fprintf(w, "\n--- Список книг (порядок: %s) ---\n", order)
	for _, row := range rows {
		fmt.Fprintf(w, "#%-3d : %4d стор. | %s\n", row.BookNumber, row.Pages, row.Category)
	}
}
