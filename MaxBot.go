package MaxBot

import (
	"log"
)

func myf() {
	log.Println("Hello-бот на Go запущен! 🚀")
}

/* package main

import (
	"log"
	"os"

	maxbot "github.com/max-messenger/max-bot-api-client-go"
)

func main() {
	// Получаем токен бота из переменных окружения (рекомендуемый способ)
	token := os.Getenv("MAX_BOT_TOKEN")
	if token == "" {
		log.Fatal("MAX_BOT_TOKEN environment variable is not set")
	}

	// Создаём бота
	bot := maxbot.NewBot(token)

	// Обработчик команды /start
	bot.OnCommand("start", func(ctx *maxbot.Context) {
		ctx.Reply("Я простой Hello-бот на Go. Напиши мне что-нибудь!")
	})

	// Обработчик текстовых сообщений
	bot.OnMessage(func(ctx *maxbot.Context) {
		name := ctx.From.FirstName
		if name == "" {
			name = "друг"
		}
		ctx.Reply("Привет, " + name + "! Рад тебя видеть в MAX 👋")
	})

	// Запускаем бота
	log.Println("Hello-бот на Go запущен! 🚀")
	log.Fatal(bot.Start())
} */
