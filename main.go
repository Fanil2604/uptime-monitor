package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Список сайтов для проверки
var urls = []string{
	"https://google.com",
	"https://github.com",
	"https://yandex.ru",
	"https://non-existent-site-test.com",
}

func checkURL(ctx context.Context, url string) {
	// Создаем запрос с привязкой к контексту для возможности отмены
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	client := http.Client{
		Timeout: 5 * time.Second,
	}

	start := time.Now()
	resp, err := client.Do(req)
	duration := time.Since(start)

	if err != nil {
		fmt.Printf("❌ %-30s | Ошибка: %v\n", url, err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("✅ %-30s | Статус: %d | Время: %v\n", url, resp.StatusCode, duration)
}

func main() {
	// Канал для отслеживания системных сигналов (Ctrl+C)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Контекст для корректного завершения всех горутин
	ctx, cancel := context.WithCancel(context.Background())

	fmt.Println("🚀 Мониторинг запущен. Нажмите Ctrl+C для выхода...")

	// Запуск цикла проверки в отдельной горутине
	go func() {
		ticker := time.NewTicker(10 * time.Second) // Проверка каждые 10 секунд
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				fmt.Printf("\n--- Проверка от %s ---\n", time.Now().Format("15:04:05"))
				for _, url := range urls {
					// Запускаем проверку каждого сайта в своей горутине
					go checkURL(ctx, url)
				}
			}
		}
	}()

	// Ждем сигнала завершения
	<-sigChan
	fmt.Println("\nЗавершение работы... (Graceful Shutdown)")
	cancel()

	// Даем горутинам время закрыться
	time.Sleep(1 * time.Second)
	fmt.Println("Монитор остановлен.")
}
