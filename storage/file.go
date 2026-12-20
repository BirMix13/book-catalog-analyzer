package storage

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// LoadDatasetFile відкриває файл за вказаним шляхом, перевіряє, що це не каталог,
// і передає потік у DecodeDataset (із лімітом 1 МіБ і суворою валідацією).
func LoadDatasetFile(path string) (Dataset, error) {
	if strings.TrimSpace(path) == "" {
		return Dataset{}, errors.New("шлях до вхідного файла не може бути порожнім")
	}

	f, err := os.Open(path)
	if err != nil {
		return Dataset{}, fmt.Errorf("відкриття файла %q: %w", path, err)
	}

	info, statErr := f.Stat()
	if statErr != nil {
		closeErr := f.Close()
		return Dataset{}, fmt.Errorf("читання властивостей файла %q: %w", path, errors.Join(statErr, closeErr))
	}
	if info.IsDir() {
		closeErr := f.Close()
		baseErr := fmt.Errorf("шлях %q є каталогом, а не файлом", path)
		return Dataset{}, errors.Join(baseErr, closeErr)
	}

	ds, readErr := DecodeDataset(f)
	if err := errors.Join(readErr, f.Close()); err != nil {
		return Dataset{}, fmt.Errorf("завантаження даних із %q: %w", path, err)
	}
	return ds, nil
}

// WriteNew створює новий файл і записує в нього вже підготовлені в пам'яті байти.
// Прапорець os.O_EXCL забороняє перезапис наявного файла; батьківські каталоги не створюються.
// Якщо запис або закриття завершилися помилкою, неповний щойно створений файл прибирається.
func WriteNew(path string, content []byte) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("шлях до вихідного файла не може бути порожнім")
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("створення файла %q: %w", path, err)
	}

	n, writeErr := f.Write(content)
	if writeErr == nil && n != len(content) {
		writeErr = io.ErrShortWrite
	}

	if err := errors.Join(writeErr, f.Close()); err != nil {
		cleanupErr := os.Remove(path)
		if cleanupErr != nil {
			return fmt.Errorf("запис файла %q (не вдалося прибрати неповний файл): %w", path, errors.Join(err, cleanupErr))
		}
		return fmt.Errorf("запис файла %q (неповний файл прибрано): %w", path, err)
	}
	return nil
}

// SamePath перевіряє, чи вказують два непорожні шляхи на один і той самий файл.
// На Windows порівняння рядкових шляхів не враховує регістр літер.
func SamePath(a, b string) (bool, error) {
	if strings.TrimSpace(a) == "" || strings.TrimSpace(b) == "" {
		return false, errors.New("шлях для порівняння не може бути порожнім")
	}

	absA, err := filepath.Abs(a)
	if err != nil {
		return false, fmt.Errorf("нормалізація шляху %q: %w", a, err)
	}
	absB, err := filepath.Abs(b)
	if err != nil {
		return false, fmt.Errorf("нормалізація шляху %q: %w", b, err)
	}

	if runtime.GOOS == "windows" {
		if strings.EqualFold(absA, absB) {
			return true, nil
		}
	} else if absA == absB {
		return true, nil
	}

	// Якщо обидва файли вже існують, додатково перевіряємо тотожність (наприклад, через посилання).
	infoA, errA := os.Stat(absA)
	infoB, errB := os.Stat(absB)
	if errA == nil && errB == nil {
		return os.SameFile(infoA, infoB), nil
	}
	return false, nil
}