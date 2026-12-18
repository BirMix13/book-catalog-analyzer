package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/books"
)

func main() {
	fmt.Println("=== Лабораторна робота №2 | Варіант 27: Книжковий каталог ===")
	fmt.Println("Показник: Медіанна кількість сторінок книги (int)")
	fmt.Println("Діапазон: 20-2000 сторінок")
	fmt.Println("Категорії: Коротка (<=150), Середня (151-400), Велика (401-800), Дуже велика (>800)")
	fmt.Println("-----------------------------------------------------------------")

	// Створюємо ОДИН спільний зчитувач для всього введення з клавіатури
	reader := bufio.NewReader(os.Stdin)

	// 1. Зчитування та перевірка кількості книжок
	fmt.Print("Введіть кількість книжок (від 5 до 100): ")
	countRaw, _ := reader.ReadString('\n')
	count, err := strconv.Atoi(strings.TrimSpace(countRaw))

	if err != nil {
		fmt.Println("Помилка формату: потрібно ввести ціле число.")
		return
	}
	if count < 5 || count > 100 {
		fmt.Println("Помилка діапазону: кількість повинна бути від 5 до 100.")
		return
	}

	// 2. Зчитування та перевірка книжкової категорії
	fmt.Print("Введіть книжкову категорію (наприклад, science fiction): ")
	categoryRaw, _ := reader.ReadString('\n')
	category := strings.TrimSpace(categoryRaw)

	if category == "" {
		fmt.Println("Помилка: категорія не може бути порожньою.")
		return
	}

	// 3. Виклик генератора з введеними користувачем параметрами
	items, err := books.Generate(count, category)
	if err != nil {
		fmt.Println("Помилка генератора:", err)
		return
	}

	// 4. Виведення результату (i — індекс, pages — кількість сторінок)
	fmt.Printf("\n[ОК] Згенеровано %d книг для категорії \"%s\":\n", len(items), category)
	for i, pages := range items {
		fmt.Printf("Книга #%d: %d стор.\n", i+1, pages)
	}

	// 4. Перевірка отриманого зрізу (довжина та діапазон 20-2000 сторінок)
	if len(items) != count || len(items) == 0 {
		fmt.Printf("Помилка даних: очікувалося %d елементів, отримано %d.\n", count, len(items))
		return
	}

	for i, pages := range items {
		if pages < 20 || pages > 2000 {
			fmt.Printf("Помилка діапазону: книга #%d має %d стор. (допустимо 20-2000).\n", i+1, pages)
			return
		}
	}

	// 5. Виведення зрізу та одиниць вимірювання
	fmt.Printf("\nОтримані дані для категорії \"%s\" (%d книг, од. вим. — сторінок):\n", category, len(items))
	fmt.Println(items)

	// 6. Обчислення суми, мінімуму, максимуму та середнього
	sum := 0
	minPages := items[0]
	maxPages := items[0]

	for _, pages := range items {
		sum += pages
		if pages < minPages {
			minPages = pages
		}
		if pages > maxPages {
			maxPages = pages
		}
	}

	avgPages := float64(sum) / float64(len(items))

	// 7. Виведення базової статистики
	fmt.Println("\n--- Базова статистика ---")
	fmt.Printf("Кількість книг: %d\n", len(items))
	fmt.Printf("Сумарна кількість сторінок: %d стор.\n", sum)
	fmt.Printf("Мінімальна кількість сторінок: %d стор.\n", minPages)
	fmt.Printf("Максимальна кількість сторінок: %d стор.\n", maxPages)
	fmt.Printf("Середня кількість сторінок: %.2f стор.\n", avgPages)

	// 8. Підрахунок кількості книг у кожній категорії за допомогою map
	categoryOrder := []string{
		"Коротка (до 150 стор.)",
		"Середня (151-400 стор.)",
		"Велика (401-800 стор.)",
		"Дуже велика (понад 800 стор.)",
	}

	categoryCounts := make(map[string]int)
	for _, name := range categoryOrder {
		categoryCounts[name] = 0
	}

	for _, pages := range items {
		switch {
		case pages <= 150:
			categoryCounts[categoryOrder[0]]++
		case pages <= 400:
			categoryCounts[categoryOrder[1]]++
		case pages <= 800:
			categoryCounts[categoryOrder[2]]++
		default:
			categoryCounts[categoryOrder[3]]++
		}
	}

	// 9. Виведення категорій у стабільному порядку та перевірка суми частот
	fmt.Println("\n--- Розподіл книг за обсягом (категорії) ---")
	totalCategorized := 0
	for _, name := range categoryOrder {
		countInCat := categoryCounts[name]
		totalCategorized += countInCat
		fmt.Printf("%-30s : %d книг\n", name, countInCat)
	}
	fmt.Printf("Перевірка: розподілено %d з %d книг.\n", totalCategorized, len(items))

	// 10. Спеціальна перевірка варіанта: значення безпосередньо на межах категорій
	fmt.Println("\n--- Спеціальна перевірка меж категорій (150, 151, 400, 401, 800, 801) ---")
	boundaryHits := 0
	for i, pages := range items {
		if pages == 150 || pages == 151 || pages == 400 || pages == 401 || pages == 800 || pages == 801 {
			fmt.Printf("Граничне значення: книга #%d має %d стор.\n", i+1, pages)
			boundaryHits++
		}
	}
	if boundaryHits == 0 {
		fmt.Println("Значень безпосередньо на межах категорій у цьому наборі немає.")
	}

	// 11. Пошук повторів Способом 1: вкладені цикли — складність O(n^2)
	fmt.Println("\n--- Пошук повторів (Спосіб 1: вкладені цикли, O(n^2)) ---")
	var nestedDuplicates []int

	for i := 0; i < len(items); i++ {
		// Перевіряємо, чи не зустрічалося це значення раніше (ліворуч від індексу i)
		alreadyProcessed := false
		for k := 0; k < i; k++ {
			if items[k] == items[i] {
				alreadyProcessed = true
				break // Значення вже оброблене раніше, далі шукати сенсу немає
			}
		}
		if alreadyProcessed {
			continue // Пропускаємо поточну ітерацію, щоб не дублювати вивід
		}

		// Рахуємо, скільки разів items[i] трапляється у зрізі
		freq := 1
		for j := i + 1; j < len(items); j++ {
			if items[j] == items[i] {
				freq++
			}
		}

		if freq > 1 {
			nestedDuplicates = append(nestedDuplicates, items[i])
			fmt.Printf("Значення %d стор. повторюється %d раз(и)\n", items[i], freq)
		}
	}

	if len(nestedDuplicates) == 0 {
		fmt.Println("Повторів не знайдено.")
	}

	// 12. Пошук повторів Способом 2: частотний словник map — складність O(n)
	fmt.Println("\n--- Пошук повторів (Спосіб 2: частотний map, O(n)) ---")
	freqMap := make(map[int]int)
	for _, pages := range items {
		freqMap[pages]++
	}

	var mapDuplicates []int
	printed := make(map[int]bool)

	// Обходимо саме зріз items, щоб зберегти порядок першої появи значень
	for _, pages := range items {
		if freqMap[pages] > 1 && !printed[pages] {
			mapDuplicates = append(mapDuplicates, pages)
			printed[pages] = true
			fmt.Printf("Значення %d стор. повторюється %d раз(и)\n", pages, freqMap[pages])
		}
	}

	if len(mapDuplicates) == 0 {
		fmt.Println("Повторів не знайдено.")
	}

	// 13. Перевірка узгодженості обох способів
	if len(nestedDuplicates) == len(mapDuplicates) {
		fmt.Printf("\n[ОК] Висновки обох алгоритмів збігаються (знайдено унікальних повторів: %d).\n", len(mapDuplicates))
	} else {
		fmt.Println("\n[УВАГА] Розбіжність між результатами алгоритмів пошуку повторів!")
	}
}
