package main

import (
	"anon_x_chat_tg_bot/bot"
	"anon_x_chat_tg_bot/common/db"
	cache "anon_x_chat_tg_bot/common/redis"
	"anon_x_chat_tg_bot/config"
)

func main() {
	// load the configuration
	config.LoadConfigFromEnv()

	// connect to the database
	database, err := db.ConnectToDB()
	if err != nil {
		panic("Failed to connect to the database: " + err.Error())
	}

	if config.MIGRATE {
		if err := db.RunAutoMigrations(database); err != nil {
			panic("Failed to run migrations: " + err.Error())
		}
	}

	// initialize services
	db.InitializeServices()

	// connect to Redis cache
	err = cache.ConnectRedis()
	if err != nil {
		panic("Failed to connect to Redis: " + err.Error())
	}

	// connect to the Telegram bot
	if config.TG_BOT == nil {
		config.ConnectToBot()
	}

	// go func() {
	// 	server.StartFiberServer()
	// }()

	// start handling messages
	bot.HandleMessage()
}
