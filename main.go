package main

import (
	"context"
	"fmt"
	"log"

	/* "signal" */

	maxbot "github.com/max-messenger/max-bot-api-client-go"
)

func main() {
	api, er := maxbot.New("f9LHodD0cOJNg20oPih6VkzDDvz9V_xDs_NaYjycRGRtJSxG4f9QixffFga8HNhYznHfXZbZJXe7_ISUfOAb")
	// Some methods demo:
	info, err := api.Bots.GetBot(context.Background())
	fmt.Printf("Get me: %#v %#v %#v", info, err, er)

	/*  ctx, cancel := context.WithCancel(context.Background()) // создам
	    go func() {
	        exit := make(chan os.Signal)
	        signal.Notify(exit, os.Kill, os.Interrupt)
	        <-exit
	        cancel()
	    }() */
	m := maxbot.NewMessage().SetText("gfjgoj ofgjfgjfogjogjopfjgpofg ofgjofgjodfgj")
	api.Messages.Send(context.Background(), m)
	log.Println("Hello-бот на Go запущен! 🚀")
	/*    for upd := range api.GetUpdates(ctx) { // Чтение из канала с обновлениями
	        switch upd := upd.(type) { // Определение типа пришедшего обновления
	        case *schemes.MessageCreatedUpdate:
	            // Отправка сообщения
	            //ms := api.Messages.Send(maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).SetText("Hello from Bot"), &"asdfasdfasdfsdfsd")
				m:=maxbot.NewMessage().SetText("gfjgoj ofgjfgjfogjogjopfjgpofg ofgjofgjodfgj")
				api.Messages.Send(ctx, m)

	        } */
}

// Получаем токен бота из переменных окружения (рекомендуемый способ)
/* token := os.Getenv("MAX_BOT_TOKEN")
if token == "" {
	log.Fatal("MAX_BOT_TOKEN environment variable is not set")
} */

// Создаём бота
// bot := maxbot.NewBot("f9LHodD0cOJNg20oPih6VkzDDvz9V_xDs_NaYjycRGRtJSxG4f9QixffFga8HNhYznHfXZbZJXe7_ISUfOAb")
/* 	bot, err := maxbot.New("f9LHodD0cOJNg20oPih6VkzDDvz9V_xDs_NaYjycRGRtJSxG4f9QixffFga8HNhYznHfXZbZJXe7_ISUfOAb")

	if err!=nil {}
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
}
*/
