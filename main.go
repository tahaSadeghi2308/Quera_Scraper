package main

import (
	"context"
	"fmt"
	"log"
	"time"

	cdp "github.com/chromedp/chromedp"
	"github.com/joho/godotenv"
)

func main() {
	envVars, e := godotenv.Read(".env")
	if e != nil {
		log.Fatal("Couldn't load env file")
	}

	ctx, cancel := cdp.NewContext(context.Background())
	defer cancel()

	opts := cdp.DefaultExecAllocatorOptions[:]
	opts = append(
		opts,
		cdp.Flag("headless", false),
		cdp.Flag("disable-gpu", false),
		cdp.ExecPath("/usr/bin/brave"),
		cdp.Flag("headless", false),
	)
	ctx, cancel = cdp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel = cdp.NewContext(ctx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 40*time.Second)
	defer cancel()

	loginURL := "https://quera.org/accounts/login"
	tableURL := envVars["RESULT_TABLE"]

	username := envVars["USERNAME"]
	password := envVars["PASSWORD"]

	var htmlContent string

	// extraction process
	err := cdp.Run(ctx,
		cdp.Navigate(loginURL),
		cdp.WaitVisible(`input[name="identifier"]`),
		cdp.SendKeys(`input[name="identifier"]`, username),
		cdp.Click(`button[type="submit"]`),
		cdp.Sleep(3*time.Second),
		cdp.SendKeys(`input[name="password"]`, password),
		cdp.Click(`button[type="submit"]`),
		cdp.Sleep(3*time.Second),
		cdp.Navigate(tableURL),
		cdp.WaitVisible(`table`),
		cdp.OuterHTML(`table`, &htmlContent, cdp.ByQuery),
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Extracted table HTML:")
	fmt.Println(htmlContent)
}
