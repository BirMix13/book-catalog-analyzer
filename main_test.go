package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BirMix13/book-catalog-analyzer/storage"
)

type fakeGenerator struct {
	genCalls  int
	seedCalls int
	pages     []int
	err       error
}

func (f *fakeGenerator) deps(times ...time.Time) deps {
	idx := 0
	nextTime := func() time.Time {
		if len(times) == 0 {
			return time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
		}
		if idx >= len(times) {
			return times[len(times)-1]
		}
		cur := times[idx]
		idx++
		return cur
	}

	return deps{
		generate: func(count int, subject string) ([]int, error) {
			f.genCalls++
			if f.err != nil {
				return nil, f.err
			}
			return append([]int(nil), f.pages...), nil
		},
		generateWithSeed: func(count int, subject string, seed int64) ([]int, error) {
			f.seedCalls++
			if f.err != nil {
				return nil, f.err
			}
			return append([]int(nil), f.pages...), nil
		},
		now: nextTime,
	}
}

func (f *fakeGenerator) totalCalls() int {
	return f.genCalls + f.seedCalls
}

func TestCLIHelpVersionAndUnknownSubcommand(t *testing.T) {
	fg := &fakeGenerator{}

	for _, cmd := range []string{"help", "-h", "--help"} {
		t.Run("підкоманда_"+cmd, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := runWithDeps([]string{cmd}, &stdout, &stderr, fg.deps())
			if code != exitOK {
				t.Fatalf("очікувався код %d, отримано %d (stderr: %s)", exitOK, code, stderr.String())
			}
			if stderr.Len() != 0 {
				t.Errorf("stderr мав бути порожнім, отримано: %s", stderr.String())
			}
			for _, part := range []string{"online", "offline", defaultDatasetPath} {
				if !strings.Contains(stdout.String(), part) {
					t.Errorf("у довідці відсутній фрагмент %q", part)
				}
			}
		})
	}

	t.Run("analyze_-h", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := runWithDeps([]string{"analyze", "-h"}, &stdout, &stderr, fg.deps())
		if code != exitOK {
			t.Fatalf("очікувався код %d, отримано %d (stderr: %s)", exitOK, code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Errorf("stderr мав бути порожнім, отримано: %s", stderr.String())
		}
		for _, part := range []string{"--mode", "--save", "--input", "--report", defaultDatasetPath} {
			if !strings.Contains(stdout.String(), part) {
				t.Errorf("у довідці analyze -h відсутній фрагмент %q", part)
			}
		}
	})

	t.Run("version", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := runWithDeps([]string{"version"}, &stdout, &stderr, fg.deps())
		if code != exitOK {
			t.Fatalf("очікувався код %d, отримано %d (stderr: %s)", exitOK, code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Errorf("stderr мав бути порожнім, отримано: %s", stderr.String())
		}
		for _, part := range []string{appName, appVersion, "Варіант 27"} {
			if !strings.Contains(stdout.String(), part) {
				t.Errorf("у version відсутній фрагмент %q", part)
			}
		}
	})

	for _, tc := range []struct {
		name string
		args []string
	}{
		{name: "без підкоманди", args: nil},
		{name: "невідома підкоманда", args: []string{"export"}},
		{name: "зайвий аргумент version", args: []string{"version", "extra"}},
		{name: "зайвий аргумент help", args: []string{"help", "analyze"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := runWithDeps(tc.args, &stdout, &stderr, fg.deps())
			if code != exitUsageErr {
				t.Fatalf("очікувався код %d, отримано %d", exitUsageErr, code)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout мав бути порожнім, отримано: %s", stdout.String())
			}
			if stderr.Len() == 0 {
				t.Error("очікувалося повідомлення про помилку в stderr")
			}
		})
	}
}

func TestCLIOnlineDefaultLab3Compat(t *testing.T) {
	pages := []int{300, 150, 300, 400, 801} // сума 1951, середнє 390.20

	cases := []struct {
		name          string
		args          []string
		wantGenCalls  int
		wantSeedCalls int
		wantSeedLine  string
	}{
		{
			name:          "з seed 42 без --mode",
			args:          []string{"analyze", "--count", "5", "--subject", "history", "--seed", "42"},
			wantGenCalls:  0,
			wantSeedCalls: 1,
			wantSeedLine:  "Seed генерації: 42",
		},
		{
			name:          "з явним seed 0 без --mode",
			args:          []string{"analyze", "--count", "5", "--subject", "history", "--seed", "0"},
			wantGenCalls:  0,
			wantSeedCalls: 1,
			wantSeedLine:  "Seed генерації: 0",
		},
		{
			name:          "без seed і без --mode",
			args:          []string{"analyze", "--count", "5", "--subject", "history"},
			wantGenCalls:  1,
			wantSeedCalls: 0,
			wantSeedLine:  "Seed генерації: не задано",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fg := &fakeGenerator{pages: pages}
			var stdout, stderr bytes.Buffer

			code := runWithDeps(tc.args, &stdout, &stderr, fg.deps())
			if code != exitOK {
				t.Fatalf("очікувався код %d, отримано %d (stderr: %s)", exitOK, code, stderr.String())
			}
			if stderr.Len() != 0 {
				t.Errorf("stderr мав бути порожнім, отримано: %s", stderr.String())
			}
			if fg.genCalls != tc.wantGenCalls || fg.seedCalls != tc.wantSeedCalls {
				t.Errorf("виклики генератора: очікувалося (%d, %d), отримано (%d, %d)",
					tc.wantGenCalls, tc.wantSeedCalls, fg.genCalls, fg.seedCalls)
			}

			out := stdout.String()
			for _, part := range []string{
				"Режим запуску: online",
				"Походження набору (origin): generator",
				tc.wantSeedLine,
				"Сумарна кількість сторінок: 1951 стор.",
				"Середня кількість сторінок (середнє арифметичне): 390.20 стор.",
			} {
				if !strings.Contains(out, part) {
					t.Errorf("у stdout відсутній фрагмент %q:\n%s", part, out)
				}
			}
			if strings.Contains(out, "Збережені файли") {
				t.Errorf("без --save/--report секція збережених файлів не повинна виводитися:\n%s", out)
			}
		})
	}
}

func TestCLISaveThenOfflineNoGeneratorAndReanalysis(t *testing.T) {
	dir := t.TempDir()
	pages := []int{300, 150, 300, 400, 801}
	collectedTime := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	onlineReportTime := time.Date(2026, 12, 20, 12, 1, 0, 0, time.UTC)
	offlineReportTime := time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC)

	jsonPath := filepath.Join(dir, defaultDatasetPath)
	onlineHTMLPath := filepath.Join(dir, "report-online.html")
	offlineHTMLPath := filepath.Join(dir, "report-offline.html")

	// Крок 1: online з одночасним збереженням JSON і HTML та --seed 0.
	onlineGen := &fakeGenerator{pages: pages}
	var onlineOut, onlineErr bytes.Buffer
	code := runWithDeps(
		[]string{
			"analyze", "--mode", "online",
			"--count", "5", "--subject", "history", "--seed", "0",
			"--save", jsonPath, "--report", onlineHTMLPath,
		},
		&onlineOut, &onlineErr,
		onlineGen.deps(collectedTime, onlineReportTime),
	)
	if code != exitOK {
		t.Fatalf("online завершився кодом %d (stderr: %s)", code, onlineErr.String())
	}
	if onlineGen.seedCalls != 1 || onlineGen.genCalls != 0 {
		t.Fatalf("очікувався рівно 1 виклик generateWithSeed, отримано (%d, %d)", onlineGen.genCalls, onlineGen.seedCalls)
	}

	onlineHTML, err := os.ReadFile(onlineHTMLPath)
	if err != nil {
		t.Fatalf("не вдалося прочитати online HTML: %v", err)
	}
	for _, part := range []string{
		"online (генератор)",
		"generator",
		"2026-12-20T12:00:00Z",
		"2026-12-20T12:01:00Z",
		"<dd>0</dd>",
		"1951",
		"390.20",
	} {
		if !bytes.Contains(onlineHTML, []byte(part)) {
			t.Errorf("в online HTML відсутній фрагмент %q", part)
		}
	}

	// Крок 2: offline без --input (читає dataset.json із поточного робочого каталогу).
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("os.Chdir(%q): %v", dir, err)
	}
	// Cleanup виконується у порядку LIFO, тому повернення в origDir відбудеться до видалення t.TempDir().
	t.Cleanup(func() {
		if chErr := os.Chdir(origDir); chErr != nil {
			t.Errorf("не вдалося повернутися до каталогу %q: %v", origDir, chErr)
		}
	})

	offlineGenDefault := &fakeGenerator{err: errors.New("генератор не повинен викликатися в offline")}
	var offlineOut, offlineErr bytes.Buffer
	code = runWithDeps(
		[]string{"analyze", "--mode", "offline"},
		&offlineOut, &offlineErr,
		offlineGenDefault.deps(offlineReportTime),
	)
	if code != exitOK {
		t.Fatalf("offline (типовий dataset.json) завершився кодом %d (stderr: %s)", code, offlineErr.String())
	}
	if offlineGenDefault.totalCalls() != 0 {
		t.Fatalf("у режимі offline генератор викликався %d раз(ів)", offlineGenDefault.totalCalls())
	}
	for _, part := range []string{
		"Режим запуску: offline",
		"Походження набору (origin): generator",
		"Час отримання даних: 2026-12-20T12:00:00Z",
		"Seed генерації: 0",
		"Сумарна кількість сторінок: 1951 стор.",
		"Середня кількість сторінок (середнє арифметичне): 390.20 стор.",
	} {
		if !strings.Contains(offlineOut.String(), part) {
			t.Errorf("у stdout offline відсутній фрагмент %q:\n%s", part, offlineOut.String())
		}
	}
	if strings.Contains(offlineOut.String(), "Збережені файли") {
		t.Errorf("offline без --report не повинен виводити секцію збережених файлів")
	}

	// Крок 3: offline з явним --input і новим --report.
	offlineGenExplicit := &fakeGenerator{err: errors.New("генератор не повинен викликатися в offline")}
	var expOut, expErr bytes.Buffer
	code = runWithDeps(
		[]string{"analyze", "--mode", "offline", "--input", jsonPath, "--report", offlineHTMLPath},
		&expOut, &expErr,
		offlineGenExplicit.deps(offlineReportTime),
	)
	if code != exitOK {
		t.Fatalf("offline (явний --input) завершився кодом %d (stderr: %s)", code, expErr.String())
	}
	if offlineGenExplicit.totalCalls() != 0 {
		t.Fatalf("у режимі offline із --input генератор викликався %d раз(ів)", offlineGenExplicit.totalCalls())
	}

	offlineHTML, err := os.ReadFile(offlineHTMLPath)
	if err != nil {
		t.Fatalf("не вдалося прочитати offline HTML: %v", err)
	}
	for _, part := range []string{
		"offline (JSON-файл)",
		"generator",
		"2026-12-20T12:00:00Z",
		"2026-12-20T15:00:00Z",
		"<dd>0</dd>",
		"1951",
		"390.20",
	} {
		if !bytes.Contains(offlineHTML, []byte(part)) {
			t.Errorf("в offline HTML відсутній фрагмент %q", part)
		}
	}
}

func TestCLIInvalidFlagsAndIncompatibleModes(t *testing.T) {
	dir := t.TempDir()
	sameFile := filepath.Join(dir, "same.out")

	cases := []struct {
		name string
		args []string
	}{
		{name: "невідомий режим", args: []string{"analyze", "--mode", "http", "--count", "5", "--subject", "history"}},
		{name: "невідомий прапорець", args: []string{"analyze", "--unknown"}},
		{name: "зайвий позиційний аргумент", args: []string{"analyze", "--count", "5", "--subject", "history", "extra"}},
		{name: "online без --count", args: []string{"analyze", "--subject", "history"}},
		{name: "online без --subject", args: []string{"analyze", "--count", "5"}},
		{name: "online із забороненим --input", args: []string{"analyze", "--count", "5", "--subject", "history", "--input", "dataset.json"}},
		{name: "online з порожнім --save", args: []string{"analyze", "--count", "5", "--subject", "history", "--save", "   "}},
		{name: "online з порожнім --report", args: []string{"analyze", "--count", "5", "--subject", "history", "--report", ""}},
		{name: "online однакові --save і --report", args: []string{"analyze", "--count", "5", "--subject", "history", "--save", sameFile, "--report", sameFile}},
		{name: "online count менше 5", args: []string{"analyze", "--count", "4", "--subject", "history"}},
		{name: "online count більше 100", args: []string{"analyze", "--count", "101", "--subject", "history"}},
		{name: "online порожній subject", args: []string{"analyze", "--count", "5", "--subject", "   "}},
		{name: "offline із забороненим --count", args: []string{"analyze", "--mode", "offline", "--count", "5"}},
		{name: "offline із забороненим --subject", args: []string{"analyze", "--mode", "offline", "--subject", "history"}},
		{name: "offline із забороненим --seed 42", args: []string{"analyze", "--mode", "offline", "--seed", "42"}},
		{name: "offline із забороненим --seed 0", args: []string{"analyze", "--mode", "offline", "--seed", "0"}},
		{name: "offline із забороненим --save", args: []string{"analyze", "--mode", "offline", "--save", filepath.Join(dir, "x.json")}},
		{name: "offline з порожнім --input", args: []string{"analyze", "--mode", "offline", "--input", ""}},
		{name: "offline з порожнім --report", args: []string{"analyze", "--mode", "offline", "--report", "   "}},
		{name: "offline однакові --input і --report", args: []string{"analyze", "--mode", "offline", "--input", sameFile, "--report", sameFile}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fg := &fakeGenerator{pages: []int{100, 200, 300, 400, 500}}
			var stdout, stderr bytes.Buffer

			code := runWithDeps(tc.args, &stdout, &stderr, fg.deps())
			if code != exitUsageErr {
				t.Fatalf("очікувався код %d, отримано %d (stdout: %q, stderr: %q)",
					exitUsageErr, code, stdout.String(), stderr.String())
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout мав бути порожнім, отримано: %s", stdout.String())
			}
			if stderr.Len() == 0 {
				t.Error("очікувалося повідомлення про помилку в stderr")
			}
			if fg.totalCalls() != 0 {
				t.Errorf("генератор не повинен викликатися при помилці CLI (викликів: %d)", fg.totalCalls())
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatalf("os.ReadDir: %v", err)
			}
			if len(entries) != 0 {
				t.Errorf("при помилці CLI не повинні створюватися файли, знайдено: %v", entries)
			}
		})
	}
}

func TestCLIFileAndOverwriteErrors(t *testing.T) {
	dir := t.TempDir()
	pages := []int{300, 150, 300, 400, 801}

	t.Run("offline відсутній файл без виклику генератора", func(t *testing.T) {
		fg := &fakeGenerator{pages: pages}
		var stdout, stderr bytes.Buffer
		code := runWithDeps(
			[]string{"analyze", "--mode", "offline", "--input", filepath.Join(dir, "missing.json")},
			&stdout, &stderr, fg.deps(),
		)
		if code != exitRunErr || stdout.Len() != 0 || stderr.Len() == 0 {
			t.Fatalf("очікувався код 1 і повідомлення в stderr (code=%d, stdout=%q, stderr=%q)",
				code, stdout.String(), stderr.String())
		}
		if fg.totalCalls() != 0 {
			t.Errorf("за відсутності файла генератор не повинен викликатися (викликів: %d)", fg.totalCalls())
		}
	})

	t.Run("offline пошкоджений JSON без виклику генератора", func(t *testing.T) {
		broken := filepath.Join(dir, "broken.json")
		if err := os.WriteFile(broken, []byte("{broken"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		fg := &fakeGenerator{pages: pages}
		var stdout, stderr bytes.Buffer
		code := runWithDeps(
			[]string{"analyze", "--mode", "offline", "--input", broken},
			&stdout, &stderr, fg.deps(),
		)
		if code != exitRunErr || stdout.Len() != 0 || stderr.Len() == 0 {
			t.Fatalf("очікувався код 1 і повідомлення в stderr (code=%d, stdout=%q, stderr=%q)",
				code, stdout.String(), stderr.String())
		}
		if fg.totalCalls() != 0 {
			t.Errorf("для пошкодженого JSON генератор не повинен викликатися (викликів: %d)", fg.totalCalls())
		}
	})

	t.Run("відмова перезаписати наявний JSON", func(t *testing.T) {
		existing := filepath.Join(dir, "existing.json")
		if err := os.WriteFile(existing, []byte("original-json"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		fg := &fakeGenerator{pages: pages}
		var stdout, stderr bytes.Buffer
		code := runWithDeps(
			[]string{"analyze", "--count", "5", "--subject", "history", "--save", existing},
			&stdout, &stderr, fg.deps(),
		)
		if code != exitRunErr || stdout.Len() != 0 {
			t.Fatalf("очікувався код 1 без успішного stdout (code=%d, stdout=%q)", code, stdout.String())
		}
		got, err := os.ReadFile(existing)
		if err != nil || string(got) != "original-json" {
			t.Fatalf("наявний файл пошкоджено: %q, err=%v", got, err)
		}
	})

	t.Run("відмова перезаписати наявний HTML у offline", func(t *testing.T) {
		validJSON := filepath.Join(dir, "valid.json")
		fgInit := &fakeGenerator{pages: pages}
		var tmpOut, tmpErr bytes.Buffer
		if code := runWithDeps(
			[]string{"analyze", "--count", "5", "--subject", "history", "--save", validJSON},
			&tmpOut, &tmpErr, fgInit.deps(),
		); code != exitOK {
			t.Fatalf("підготовка valid.json не вдалася: code=%d, stderr=%s", code, tmpErr.String())
		}

		existingHTML := filepath.Join(dir, "existing.html")
		if err := os.WriteFile(existingHTML, []byte("original-html"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		fg := &fakeGenerator{pages: pages}
		var stdout, stderr bytes.Buffer
		code := runWithDeps(
			[]string{"analyze", "--mode", "offline", "--input", validJSON, "--report", existingHTML},
			&stdout, &stderr, fg.deps(),
		)
		if code != exitRunErr || stdout.Len() != 0 {
			t.Fatalf("очікувався код 1 без успішного stdout (code=%d, stdout=%q)", code, stdout.String())
		}
		got, err := os.ReadFile(existingHTML)
		if err != nil || string(got) != "original-html" {
			t.Fatalf("наявний HTML пошкоджено: %q, err=%v", got, err)
		}
	})

	t.Run("відсутній батьківський каталог для --save", func(t *testing.T) {
		fg := &fakeGenerator{pages: pages}
		var stdout, stderr bytes.Buffer
		code := runWithDeps(
			[]string{"analyze", "--count", "5", "--subject", "history", "--save", filepath.Join(dir, "absent", "out.json")},
			&stdout, &stderr, fg.deps(),
		)
		if code != exitRunErr || stdout.Len() != 0 || stderr.Len() == 0 {
			t.Fatalf("очікувався код 1 і повідомлення в stderr (code=%d, stdout=%q, stderr=%q)",
				code, stdout.String(), stderr.String())
		}
	})

	t.Run("JSON збережено але шлях HTML недоступний", func(t *testing.T) {
		partialJSON := filepath.Join(dir, "partial.json")
		badReport := filepath.Join(dir, "absent-reports", "report.html")
		fg := &fakeGenerator{pages: pages}
		var stdout, stderr bytes.Buffer

		code := runWithDeps(
			[]string{"analyze", "--count", "5", "--subject", "history", "--seed", "7", "--save", partialJSON, "--report", badReport},
			&stdout, &stderr, fg.deps(),
		)
		if code != exitRunErr {
			t.Fatalf("очікувався код %d, отримано %d", exitRunErr, code)
		}
		if stdout.Len() != 0 {
			t.Errorf("при частковій невдачі не повинно бути повідомлення про успіх у stdout: %s", stdout.String())
		}
		if !strings.Contains(stderr.String(), fmt.Sprintf("%q", partialJSON)) {
			t.Errorf("stderr має явно назвати вже створений JSON (%q), отримано:\n%s",
				fmt.Sprintf("%q", partialJSON), stderr.String())
		}
		if _, err := storage.LoadDatasetFile(partialJSON); err != nil {
			t.Errorf("створений JSON має бути валідним: %v", err)
		}
		if _, err := os.Stat(badReport); !os.IsNotExist(err) {
			t.Errorf("неповний HTML не повинен існувати (err=%v)", err)
		}
	})

	t.Run("JSON збережено але файл HTML уже існує", func(t *testing.T) {
		partialJSON := filepath.Join(dir, "partial-existing.json")
		existingHTML := filepath.Join(dir, "keep.html")
		if err := os.WriteFile(existingHTML, []byte("keep-me"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		fg := &fakeGenerator{pages: pages}
		var stdout, stderr bytes.Buffer
		code := runWithDeps(
			[]string{"analyze", "--count", "5", "--subject", "history", "--save", partialJSON, "--report", existingHTML},
			&stdout, &stderr, fg.deps(),
		)
		if code != exitRunErr || stdout.Len() != 0 {
			t.Fatalf("очікувався код 1 без успішного stdout (code=%d, stdout=%q)", code, stdout.String())
		}
		if !strings.Contains(stderr.String(), fmt.Sprintf("%q", partialJSON)) {
			t.Errorf("stderr має повідомити про вже створений JSON %q, отримано:\n%s",
				fmt.Sprintf("%q", partialJSON), stderr.String())
		}
		got, err := os.ReadFile(existingHTML)
		if err != nil || string(got) != "keep-me" {
			t.Fatalf("наявний HTML пошкоджено: %q, err=%v", got, err)
		}
	})
}

func TestCLIGeneratorErrorsAndLengthMismatch(t *testing.T) {
	dir := t.TempDir()

	t.Run("помилка генератора", func(t *testing.T) {
		fg := &fakeGenerator{err: errors.New("збій генератора")}
		var stdout, stderr bytes.Buffer
		code := runWithDeps(
			[]string{"analyze", "--count", "5", "--subject", "history", "--save", filepath.Join(dir, "fail.json")},
			&stdout, &stderr, fg.deps(),
		)
		if code != exitRunErr || stdout.Len() != 0 || stderr.Len() == 0 {
			t.Fatalf("очікувався код 1 і діагностика в stderr (code=%d, stdout=%q, stderr=%q)",
				code, stdout.String(), stderr.String())
		}
	})

	t.Run("невідповідна кількість значень від генератора", func(t *testing.T) {
		fg := &fakeGenerator{pages: []int{100, 200, 300, 400}} // 4 замість 5
		var stdout, stderr bytes.Buffer
		code := runWithDeps(
			[]string{"analyze", "--count", "5", "--subject", "history", "--save", filepath.Join(dir, "mismatch.json")},
			&stdout, &stderr, fg.deps(),
		)
		if code != exitRunErr || stdout.Len() != 0 || stderr.Len() == 0 {
			t.Fatalf("очікувався код 1 і діагностика в stderr (code=%d, stdout=%q, stderr=%q)",
				code, stdout.String(), stderr.String())
		}
	})

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("os.ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("при помилці генератора не повинні створюватися файли, знайдено: %v", entries)
	}
}




func TestCLIExportBoundaries(t *testing.T) {
	createDataset := func(t *testing.T, path, subject string, pages []int) {
		t.Helper()
		fg := &fakeGenerator{pages: pages}
		var out, errBuf bytes.Buffer
		code := runWithDeps(
			[]string{
				"analyze", "--mode", "online",
				"--count", fmt.Sprintf("%d", len(pages)),
				"--subject", subject,
				"--save", path,
			},
			&out, &errBuf, fg.deps(),
		)
		if code != exitOK {
			t.Fatalf("не вдалося підготувати %q: code=%d, stderr=%s", path, code, errBuf.String())
		}
	}

	t.Run("зберігає початкові номери і порядок як у прикладі", func(t *testing.T) {
		dir := t.TempDir()
		inputPath := filepath.Join(dir, "dataset.json")
		outputPath := filepath.Join(dir, "boundaries.json")
		createDataset(t, inputPath, "history", []int{400, 250, 401, 400, 500})

		origJSON, err := os.ReadFile(inputPath)
		if err != nil {
			t.Fatalf("ReadFile(input): %v", err)
		}

		noGen := &fakeGenerator{err: errors.New("генератор не повинен викликатися")}
		var stdout, stderr bytes.Buffer
		code := runWithDeps(
			[]string{"export-boundaries", "--input", inputPath, "--output", outputPath},
			&stdout, &stderr, noGen.deps(),
		)
		if code != exitOK {
			t.Fatalf("очікувався код %d, отримано %d (stderr: %s)", exitOK, code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Errorf("stderr мав бути порожнім, отримано: %s", stderr.String())
		}
		if noGen.totalCalls() != 0 {
			t.Errorf("генератор не повинен викликатися (викликів: %d)", noGen.totalCalls())
		}

		raw, err := os.ReadFile(outputPath)
		if err != nil {
			t.Fatalf("ReadFile(output): %v", err)
		}
		var got storage.BoundaryExport
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("json.Unmarshal: %v", err)
		}

		want := []storage.BoundaryBook{
			{Index: 1, Pages: 400},
			{Index: 3, Pages: 401},
			{Index: 4, Pages: 400},
		}
		if got.Subject != "history" || got.Unit != "pages" {
			t.Fatalf("очікувалися (history, pages), отримано (%q, %q)", got.Subject, got.Unit)
		}
		if len(got.Books) != len(want) {
			t.Fatalf("очікувалося %d книг, отримано %d: %+v", len(want), len(got.Books), got.Books)
		}
		for i := range want {
			if got.Books[i] != want[i] {
				t.Errorf("books[%d]: очікувалося %+v, отримано %+v", i, want[i], got.Books[i])
			}
		}

		afterJSON, err := os.ReadFile(inputPath)
		if err != nil || !bytes.Equal(origJSON, afterJSON) {
			t.Fatalf("вхідний файл dataset.json не повинен змінюватися (err=%v)", err)
		}
	})

	t.Run("усі шість меж у вихідному порядку", func(t *testing.T) {
		dir := t.TempDir()
		inputPath := filepath.Join(dir, "dataset.json")
		outputPath := filepath.Join(dir, "boundaries.json")
		createDataset(t, inputPath, "science", []int{150, 200, 151, 400, 401, 800, 801, 900})

		noGen := &fakeGenerator{err: errors.New("генератор не повинен викликатися")}
		var stdout, stderr bytes.Buffer
		code := runWithDeps(
			[]string{"export-boundaries", "--input", inputPath, "--output", outputPath},
			&stdout, &stderr, noGen.deps(),
		)
		if code != exitOK {
			t.Fatalf("очікувався код 0, отримано %d (stderr: %s)", code, stderr.String())
		}

		raw, err := os.ReadFile(outputPath)
		if err != nil {
			t.Fatalf("ReadFile(output): %v", err)
		}
		var got storage.BoundaryExport
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("json.Unmarshal: %v", err)
		}
		want := []storage.BoundaryBook{
			{Index: 1, Pages: 150},
			{Index: 3, Pages: 151},
			{Index: 4, Pages: 400},
			{Index: 5, Pages: 401},
			{Index: 6, Pages: 800},
			{Index: 7, Pages: 801},
		}
		if len(got.Books) != len(want) {
			t.Fatalf("очікувалося %d книг, отримано %d", len(want), len(got.Books))
		}
		for i := range want {
			if got.Books[i] != want[i] {
				t.Errorf("books[%d]: очікувалося %+v, отримано %+v", i, want[i], got.Books[i])
			}
		}
	})

	t.Run("без граничних значень повертає порожній масив []", func(t *testing.T) {
		dir := t.TempDir()
		inputPath := filepath.Join(dir, "dataset.json")
		outputPath := filepath.Join(dir, "boundaries.json")
		createDataset(t, inputPath, "fiction", []int{100, 200, 300, 500, 900})

		noGen := &fakeGenerator{err: errors.New("генератор не повинен викликатися")}
		var stdout, stderr bytes.Buffer
		code := runWithDeps(
			[]string{"export-boundaries", "--input", inputPath, "--output", outputPath},
			&stdout, &stderr, noGen.deps(),
		)
		if code != exitOK {
			t.Fatalf("очікувався код 0, отримано %d (stderr: %s)", code, stderr.String())
		}

		raw, err := os.ReadFile(outputPath)
		if err != nil {
			t.Fatalf("ReadFile(output): %v", err)
		}
		if strings.Contains(string(raw), "null") {
			t.Fatalf("JSON не повинен містити null:\n%s", string(raw))
		}
		var got storage.BoundaryExport
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("json.Unmarshal: %v", err)
		}
		if got.Books == nil || len(got.Books) != 0 {
			t.Fatalf("очікувався порожній зріз [], отримано %#v", got.Books)
		}
	})

	t.Run("типовий --input dataset.json і довідка -h", func(t *testing.T) {
		dir := t.TempDir()
		createDataset(t, filepath.Join(dir, defaultDatasetPath), "history", []int{150, 250, 300, 401, 500})

		origDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("os.Getwd: %v", err)
		}
		if err := os.Chdir(dir); err != nil {
			t.Fatalf("os.Chdir: %v", err)
		}
		t.Cleanup(func() {
			if chErr := os.Chdir(origDir); chErr != nil {
				t.Errorf("не вдалося повернутися до %q: %v", origDir, chErr)
			}
		})

		noGen := &fakeGenerator{err: errors.New("генератор не повинен викликатися")}
		var helpOut, helpErr bytes.Buffer
		if code := runWithDeps([]string{"export-boundaries", "-h"}, &helpOut, &helpErr, noGen.deps()); code != exitOK {
			t.Fatalf("export-boundaries -h повернув код %d", code)
		}
		if helpErr.Len() != 0 {
			t.Errorf("stderr для -h мав бути порожнім, отримано: %s", helpErr.String())
		}
		for _, part := range []string{"--input", "--output", defaultDatasetPath} {
			if !strings.Contains(helpOut.String(), part) {
				t.Errorf("у довідці відсутній фрагмент %q", part)
			}
		}

		var out, errBuf bytes.Buffer
		if code := runWithDeps([]string{"export-boundaries", "--output", "out.json"}, &out, &errBuf, noGen.deps()); code != exitOK {
			t.Fatalf("типовий --input завершився кодом %d (stderr: %s)", code, errBuf.String())
		}
		if _, err := os.Stat(filepath.Join(dir, "out.json")); err != nil {
			t.Fatalf("очікувався створений файл out.json: %v", err)
		}
	})

	t.Run("помилки аргументів CLI", func(t *testing.T) {
		dir := t.TempDir()
		outPath := filepath.Join(dir, "out.json")
		samePath := filepath.Join(dir, "same.json")

		cases := []struct {
			name string
			args []string
		}{
			{name: "без --output", args: []string{"export-boundaries", "--input", "dataset.json"}},
			{name: "порожній --output", args: []string{"export-boundaries", "--output", "   "}},
			{name: "порожній --input", args: []string{"export-boundaries", "--input", "", "--output", outPath}},
			{name: "однакові --input і --output", args: []string{"export-boundaries", "--input", samePath, "--output", samePath}},
			{name: "зайвий позиційний аргумент", args: []string{"export-boundaries", "--output", outPath, "extra"}},
			{name: "невідомий прапорець", args: []string{"export-boundaries", "--unknown"}},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				noGen := &fakeGenerator{err: errors.New("генератор не повинен викликатися")}
				var stdout, stderr bytes.Buffer
				code := runWithDeps(tc.args, &stdout, &stderr, noGen.deps())
				if code != exitUsageErr || stdout.Len() != 0 || stderr.Len() == 0 {
					t.Fatalf("очікувався код 2 і помилка в stderr (code=%d, stdout=%q, stderr=%q)",
						code, stdout.String(), stderr.String())
				}
				if noGen.totalCalls() != 0 {
					t.Errorf("генератор не повинен викликатися")
				}
				entries, err := os.ReadDir(dir)
				if err != nil || len(entries) != 0 {
					t.Errorf("файли не повинні створюватися (entries=%v, err=%v)", entries, err)
				}
			})
		}
	})

	t.Run("помилки файлів і захист від перезапису", func(t *testing.T) {
		dir := t.TempDir()
		validInput := filepath.Join(dir, "valid.json")
		createDataset(t, validInput, "history", []int{150, 200, 300, 400, 500})

		brokenInput := filepath.Join(dir, "broken.json")
		if err := os.WriteFile(brokenInput, []byte("{broken"), 0o600); err != nil {
			t.Fatalf("WriteFile(broken): %v", err)
		}

		existingOutput := filepath.Join(dir, "existing.json")
		if err := os.WriteFile(existingOutput, []byte("keep-me"), 0o600); err != nil {
			t.Fatalf("WriteFile(existing): %v", err)
		}

		cases := []struct {
			name string
			args []string
		}{
			{name: "відсутній вхідний файл", args: []string{"export-boundaries", "--input", filepath.Join(dir, "missing.json"), "--output", filepath.Join(dir, "a.json")}},
			{name: "пошкоджений JSON", args: []string{"export-boundaries", "--input", brokenInput, "--output", filepath.Join(dir, "b.json")}},
			{name: "наявний вихідний файл", args: []string{"export-boundaries", "--input", validInput, "--output", existingOutput}},
			{name: "відсутній батьківський каталог", args: []string{"export-boundaries", "--input", validInput, "--output", filepath.Join(dir, "absent", "c.json")}},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				noGen := &fakeGenerator{err: errors.New("генератор не повинен викликатися")}
				var stdout, stderr bytes.Buffer
				code := runWithDeps(tc.args, &stdout, &stderr, noGen.deps())
				if code != exitRunErr || stdout.Len() != 0 || stderr.Len() == 0 {
					t.Fatalf("очікувався код 1 і помилка в stderr (code=%d, stdout=%q, stderr=%q)",
						code, stdout.String(), stderr.String())
				}
				if noGen.totalCalls() != 0 {
					t.Errorf("генератор не повинен викликатися")
				}
			})
		}

		got, err := os.ReadFile(existingOutput)
		if err != nil || string(got) != "keep-me" {
			t.Fatalf("наявний файл було змінено: %q, err=%v", got, err)
		}
	})
}