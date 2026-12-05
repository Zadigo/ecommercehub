package main

import (
	"cmp"
	"context"
	"os"

	"stripeapi/internal"
	"stripeapi/internal/models"

	"github.com/joho/godotenv"
)

func preStartup() {
	godotenv.Load(".env")
}

func main() {
	ctx := context.Background()
	preStartup()

	host := cmp.Or(os.Getenv("HOST"), "localhost")
	port := cmp.Or(os.Getenv("PORT"), "9001")

	app := internal.NewApp(ctx, nil, &models.ProviderOptions{
		Host: host,
		Port: port,
	})
	app.Start(ctx)
}
