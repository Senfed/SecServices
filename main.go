package main

import (
	"context"
	"log"

	"myapp/db"
	"myapp/ui"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

func main() {
	ctx := context.Background()

	pool, err := db.NewPool(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	userRepo := db.NewUserRepo(pool)
	orderRepo := db.NewOrderRepo(pool)
	logRepo := db.NewLogRepo(pool)

	a := app.New()
	w := a.NewWindow("Service App")
	w.Resize(fyne.NewSize(900, 600))

	ui.LoginScreen(a, w, userRepo, orderRepo, logRepo)

	w.ShowAndRun()
}
