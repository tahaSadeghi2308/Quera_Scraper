package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	cdp "github.com/chromedp/chromedp"
	"github.com/joho/godotenv"
)

func extract(resTable, username, password string) (string, error) {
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
		cdp.Navigate(resTable),
		cdp.WaitVisible(`table`),
		cdp.OuterHTML(`table`, &htmlContent, cdp.ByQuery),
	)

	if err != nil {
		return "", err
	}

	return htmlContent, nil
}

func parser(content string) (map[string]int, error) {
	data, err := goquery.NewDocumentFromReader(strings.NewReader(content))
	if err != nil {
		return map[string]int{}, nil
	}
	extractedData := make(map[string]int)
	questionsSign := make(map[int]string)
	table := data.Find("table")

	// collect questions' name
	table.Find("thead tr:last-child").Each(func(_ int, tr *goquery.Selection) {
		tr.Find("th").Each(func(i int, th *goquery.Selection) {
			th.Find("a").Each(func(_ int, a *goquery.Selection) {
				questionName := strings.TrimSpace(a.Text())
				questionsSign[i] = questionName
				extractedData[questionName] = 0
			})
		})
	})

	// collect count of submisions for each quesiton
	table.Find("tbody tr").Each(func(_ int, tr *goquery.Selection) {
		idx := 0
		tr.Find("td div:not([style])").Each(func(_ int, div *goquery.Selection) {
			text := strings.TrimSpace(div.Text())
			if text == "بدون نمره" {
				extractedData[questionsSign[idx]]++
			}
			idx++
		})
	})

	return extractedData, nil
}

func main() {
	envVars, e := godotenv.Read(".env")
	if e != nil {
		log.Fatal("Couldn't load env file")
	}

	content, err := extract(envVars["RESULT_TABLE"], envVars["USERNAME"], envVars["PASSWORD"])
	if err != nil {
		log.Fatal(err)
	}

	tableData, err := parser(content)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(tableData)
}
