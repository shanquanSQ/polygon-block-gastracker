package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/playwright-community/playwright-go"
)

type BlockData struct {
	BlockHeight   string `json:"block_height"`
	Timestamp     string `json:"timestamp"`
	UnixTime      int64  `json:"unix_time"`
	BaseFeePerGas string `json:"base_fee_per_gas"`
}

const (
	interval  = 15
	blockRange = 300
	batchSize = 5
)

func scrapeBlock(browser playwright.Browser, blockNum int) (*BlockData, error) {
	url := fmt.Sprintf("https://polygonscan.com/block/%d", blockNum)

	page, err := browser.NewPage()
	if err != nil {
		return nil, fmt.Errorf("could not create page: %v", err)
	}
	defer page.Close()

	if _, err = page.Goto(url); err != nil {
		return nil, fmt.Errorf("could not goto %s: %v", url, err)
	}
	if err = page.WaitForLoadState(); err != nil {
		return nil, fmt.Errorf("could not wait for load state: %v", err)
	}
	time.Sleep(2 * time.Second)

	blockHeightRaw, err := page.Evaluate(`() => document.getElementById('data-blk').innerText.trim()`, nil)
	if err != nil {
		return nil, fmt.Errorf("block height error: %v", err)
	}
	timestampRaw, err := page.Evaluate(`() => document.getElementById('showUtcLocalDate').innerText.trim()`, nil)
	if err != nil {
		return nil, fmt.Errorf("timestamp error: %v", err)
	}
	unixTimeRaw, err := page.Evaluate(`() => parseInt(document.getElementById('showUtcLocalDate').getAttribute('data-timestamp'))`, nil)
	if err != nil {
		return nil, fmt.Errorf("unix time error: %v", err)
	}
	baseFeeRaw, err := page.Evaluate(`() => Array.from(document.querySelectorAll('[id="data-bfee"]'))[0].innerText.trim()`, nil)
	if err != nil {
		return nil, fmt.Errorf("base fee error: %v", err)
	}

	return &BlockData{
		BlockHeight:   fmt.Sprintf("%v", blockHeightRaw),
		Timestamp:     fmt.Sprintf("%v", timestampRaw),
		UnixTime:      int64(unixTimeRaw.(int)),
		BaseFeePerGas: fmt.Sprintf("%v", baseFeeRaw),
	}, nil
}

func main() {
	flag.Parse()
	args := flag.Args()

	if len(args) == 0 {
		log.Fatal("Usage: go run main.go <block_number>")
	}

	centerBlock, err := strconv.Atoi(args[0])
	if err != nil {
		log.Fatalf("invalid block number: %v", err)
	}

	queryTime := time.Now().UTC().Format("20060102_150405")

	// Build list of block numbers in order (lowest to highest)
	var blocks []int
	for b := centerBlock - blockRange; b <= centerBlock+blockRange; b += interval {
		blocks = append(blocks, b)
	}

	fmt.Printf("Scraping %d blocks around block %d (interval: %d, range: ±%d)\n",
		len(blocks), centerBlock, interval, blockRange)

	pw, err := playwright.Run()
	if err != nil {
		log.Fatalf("could not start playwright: %v", err)
	}
	defer pw.Stop()

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(false),
	})
	if err != nil {
		log.Fatalf("could not launch browser: %v", err)
	}
	defer browser.Close()

	if err = os.MkdirAll("output", 0755); err != nil {
		log.Fatalf("could not create output dir: %v", err)
	}

	// results map to preserve order
	results := make(map[int]*BlockData)
	var mu sync.Mutex

	// Process in batches of batchSize
	for i := 0; i < len(blocks); i += batchSize {
		end := i + batchSize
		if end > len(blocks) {
			end = len(blocks)
		}
		batch := blocks[i:end]

		fmt.Printf("Processing batch %d-%d of %d...\n", i+1, end, len(blocks))

		var wg sync.WaitGroup
		for _, blockNum := range batch {
			wg.Add(1)
			go func(b int) {
				defer wg.Done()
				data, err := scrapeBlock(browser, b)
				if err != nil {
					log.Printf("Error scraping block %d: %v", b, err)
					return
				}
				mu.Lock()
				results[b] = data
				mu.Unlock()
				fmt.Printf("  Scraped block %d\n", b)
			}(blockNum)
		}
		wg.Wait()
	}

	// Write results in block order
	var ordered []*BlockData
	for _, b := range blocks {
		if data, ok := results[b]; ok {
			ordered = append(ordered, data)
		}
	}

	outputPath := fmt.Sprintf("output/%d_polygon_%s.json", centerBlock, queryTime)
	jsonBytes, err := json.MarshalIndent(ordered, "", "  ")
	if err != nil {
		log.Fatalf("could not marshal json: %v", err)
	}
	if err = os.WriteFile(outputPath, jsonBytes, 0644); err != nil {
		log.Fatalf("could not write file: %v", err)
	}

	fmt.Printf("Saved %d blocks to %s\n", len(ordered), outputPath)
}