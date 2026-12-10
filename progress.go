package progress

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	clearLine   = "\033[2K\r" // Стирает текущую строку и возвращает курсор в ее начало
	minInterval = 5 * time.Millisecond
)

type bar struct {
	Interval    time.Duration // Частота обновления
	Description string        // Описание
	Length      uint8         // Длина окна (0 - не отображать)
	Total       uint64        // Общее количество единиц работы (0 – неизвестно)
	done        atomic.Uint64 // Количетсво готовых задач
	errs        atomic.Uint64 // Количество ошибок
	ShowETA     bool          // Показывать оценочное время до завершения
	ShowSpeed   bool          // Показывать скорость обработки (шт/сек)
	Leave       bool          // Оставить прогресс после завершения
}

func New(
	interval time.Duration,
	description string,
	length uint8,
	total uint64,
	showETA, showSpeed, leave bool,
) *bar {
	return &bar{
		Interval:    max(interval, minInterval),
		Description: description,
		Length:      length,
		Total:       total,
		ShowETA:     showETA,
		ShowSpeed:   showSpeed,
		Leave:       leave,
	}
}

// Add увеличивает счётчик обработанных элементов на delta.
func (b *bar) Add(delta uint64) {
	b.done.Add(delta)
}

// AddError увеличивает счётчик ошибок на delta.
func (b *bar) AddError(delta uint64) {
	b.errs.Add(delta)
}

// Start запускает прогресс-бар в фоне.
// Возвращает функцию stop, которую нужно вызвать по окончании работы.
func (b *bar) Start(ctx context.Context) (stop func()) {
	ctx, cancel := context.WithCancel(ctx) // контекст отмены

	var wg sync.WaitGroup // ждун

	wg.Go(func() {
		b.Show(ctx)
	})

	return func() {
		cancel()
		wg.Wait()
	}
}

// Show запускает периодический вывод прогресса выполнения.
func (b *bar) Show(ctx context.Context) {
	ticker := time.NewTicker(b.Interval)
	defer ticker.Stop()

	prevDone := b.done.Load()
	prevTime := time.Now()

	defer func() {
		if !b.Leave {
			fmt.Fprint(os.Stdout, clearLine) // стираем строку
			return
		}

		done := b.done.Load()
		fmt.Fprint(os.Stdout, b.format(done, b.errs.Load(), done, 0)) // выводим заполненный прогресс
		fmt.Fprint(os.Stdout, "\n")                                   // переходим на новую строку
	}()

	// Выводим прогресс
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fmt.Fprint(os.Stdout, b.format(b.done.Load(), b.errs.Load(), prevDone, time.Since(prevTime)))
			// обновляем предыдущие значения после вывода
			prevDone = b.done.Load()
			prevTime = time.Now()
		}
	}
}

// format форматирует строку прогресса по единому снимку счетчиков.
func (b *bar) format(done, err, prevDone uint64, elapsed time.Duration) string {
	// Очищаем текущую строку перед выводом, чтобы избежать артефактов.
	var line string = fmt.Sprintf(clearLine+"%s ", b.Description)

	if b.Total > 0 {
		line += fmt.Sprintf("%3d%% %s %d/%d ", min(done*100/b.Total, 100), b.getLoad(done), done, b.Total)
	} else {
		line += fmt.Sprintf("%d ", done)
	}

	// Счётчик ошибок
	if err != 0 {
		line += fmt.Sprintf("❌ %d ", err)
	}

	rate := float64(done-prevDone) / elapsed.Seconds()
	if elapsed < 0 || done <= prevDone || rate <= 0 { // время вспять, отсутсвие прогресса, деление на 0 дает неверное ETA
		return line
	}

	// ETA (оценочное время до завершения)
	if b.ShowETA && b.Total > 0 && done < b.Total {
		line += fmt.Sprintf("⏰ %s ", formatDuration(time.Duration(float64(b.Total-done)/rate)))
	}

	// Скорость (it/sec)
	if b.ShowSpeed {
		line += fmt.Sprintf("⚡️ %.1f it/s ", rate)
	}

	return line
}

// getLoad - получение линии загрузки.
func (b *bar) getLoad(done uint64) string {
	if b.Length == 0 || b.Total == 0 {
		return ""
	}
	length := uint64(b.Length)
	filled := length
	if done < b.Total {
		filled = done * uint64(b.Length) / b.Total
	}
	return "|" + strings.Repeat("-", int(filled)) + strings.Repeat(" ", int(length-filled)) + "|"
}

// formatDuration форматирует длительность в удобочитаемый вид.
func formatDuration(dur time.Duration) string {
	totalSec := int64(dur.Round(time.Second) / time.Second)
	neg := totalSec < 0
	if neg {
		totalSec = -totalSec
	}

	var (
		h = totalSec / 3600        // часы
		m = (totalSec % 3600) / 60 // минуты
		s = totalSec % 60          // секунды
	)

	// Буфер достаточного размера: знак + до 10 цифр часов + 'h' + 2 цифры минут + 'm' + 2 цифры секунд + 's' = 18
	buf := make([]byte, 0, 20)
	if neg {
		buf = append(buf, '-')
	}
	buf = strconv.AppendInt(buf, h, 10)
	buf = append(buf, 'h')
	buf = strconv.AppendInt(buf, m, 10)
	buf = append(buf, 'm')
	buf = strconv.AppendInt(buf, s, 10)
	buf = append(buf, 's')
	return string(buf)
}
