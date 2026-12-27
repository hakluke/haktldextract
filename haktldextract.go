package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"sync"

	"github.com/hakluke/tldextract"
)

func main() {
	concurrencyPtr := flag.Int("t", 8, "Number of threads to utilise. Default is 8.")
	subdomainsPtr := flag.Bool("s", false, "dump subdomains instead of base domains")
	uniquePtr := flag.Bool("u", false, "deduplicate output")
	flag.Parse()

	cache := "/tmp/tld.cache"
	extract, err := tldextract.New(cache, false)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load suffix list: %v\n", err)
		os.Exit(1)
	}

	numWorkers := *concurrencyPtr
	work := make(chan string)
	go func() {
		s := bufio.NewScanner(os.Stdin)
		for s.Scan() {
			work <- s.Text()
		}
		close(work)
	}()

	wg := &sync.WaitGroup{}
	var seen sync.Map

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go doWork(work, wg, *subdomainsPtr, *uniquePtr, extract, &seen)
	}
	wg.Wait()
}

func doWork(work chan string, wg *sync.WaitGroup, subdomainsPtr bool, uniquePtr bool, extract *tldextract.TLDExtract, seen *sync.Map) {
	for url := range work {
		out, ok := formatDomain(extract.Extract(url), subdomainsPtr)
		if !ok {
			continue
		}
		if uniquePtr {
			if _, loaded := seen.LoadOrStore(out, struct{}{}); loaded {
				continue
			}
		}
		fmt.Println(out)
	}
	wg.Done()
}

func formatDomain(result *tldextract.Result, subdomainsPtr bool) (string, bool) {
	if result == nil || result.Flag != tldextract.Domain || result.Root == "" || result.Tld == "" {
		return "", false
	}
	if subdomainsPtr && len(result.Sub) > 0 {
		return result.Sub + "." + result.Root + "." + result.Tld, true
	}
	return result.Root + "." + result.Tld, true
}
