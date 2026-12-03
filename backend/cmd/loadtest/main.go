// Load tester for the SUST CSE Portal API - Authored by Afif Zaman Khan (2023331020) - Day 8
//
// It logs in once, then N goroutines ("virtual users") call the API as fast as
// they can for a fixed time and we report requests/second and latency
// percentiles (p50 / p95 / p99). Only the Go standard library is used.
//
// Examples (server must be running):
//
//	go run ./cmd/loadtest -c 50 -d 20s                       # students' read traffic
//	go run ./cmd/loadtest -c 50 -d 20s -login rahman.dsa@sust.edu -password Teacher@123 \
//	   -paths /classroom/teacher/offerings,/classroom/teacher/offerings/cse2257-2023/report
//
// Note: the API rate limiter allows 60 requests/minute per IP. Every virtual user
// here has the same IP, so to measure raw speed start the server with
// RATE_LIMIT_API_PER_MIN=1000000. With the normal limit you will see 429s:
// that is the limiter protecting the server, not an error.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

type result struct {
	status  int // 0 = network error
	latency time.Duration
}

func main() {
	base := flag.String("url", "http://localhost:8080/api/v1", "API base URL")
	users := flag.Int("c", 20, "concurrent virtual users")
	duration := flag.Duration("d", 10*time.Second, "how long to run")
	login := flag.String("login", "2023331020", "reg no or email to log in with")
	password := flag.String("password", "Password@123", "password")
	paths := flag.String("paths", "/health,/notices,/classroom/me,/routines/current?section=B", "comma-separated GET paths")
	flag.Parse()

	token, err := getToken(*base, *login, *password)
	if err != nil {
		fmt.Fprintln(os.Stderr, "login failed:", err)
		os.Exit(1)
	}
	targets := strings.Split(*paths, ",")

	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: &http.Transport{MaxIdleConnsPerHost: *users, MaxConnsPerHost: *users},
	}

	fmt.Printf("Load test: %d virtual users for %s on %d endpoints\n", *users, *duration, len(targets))
	results := make(chan result, 10000)
	var all []result
	collected := make(chan struct{})
	go func() { // one goroutine collects every result, so no lock is needed
		for r := range results {
			all = append(all, r)
		}
		close(collected)
	}()

	stop := time.Now().Add(*duration)
	var wg sync.WaitGroup
	for u := 0; u < *users; u++ {
		wg.Add(1)
		go func(u int) {
			defer wg.Done()
			for i := u; time.Now().Before(stop); i++ {
				req, _ := http.NewRequest(http.MethodGet, *base+targets[i%len(targets)], nil)
				req.Header.Set("Authorization", "Bearer "+token)
				t0 := time.Now()
				resp, err := client.Do(req)
				r := result{latency: time.Since(t0)}
				if err == nil {
					io.Copy(io.Discard, resp.Body) // read the body so the connection is reused
					resp.Body.Close()
					r.status = resp.StatusCode
				}
				results <- r
			}
		}(u)
	}
	wg.Wait()
	close(results)
	<-collected
	report(all, *duration)
}

func getToken(base, login, password string) (string, error) {
	body, _ := json.Marshal(map[string]string{"login": login, "password": password})
	resp, err := http.Post(base+"/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var out struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if out.Data.AccessToken == "" {
		return "", fmt.Errorf("%d %s", resp.StatusCode, out.Message)
	}
	return out.Data.AccessToken, nil
}

// percentile of an already sorted list, e.g. p=95 -> the value 95% of requests were faster than.
func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1) * p / 100)
	return sorted[idx]
}

func report(all []result, d time.Duration) {
	codes := map[int]int{}
	var lat []time.Duration
	var sum time.Duration
	for _, r := range all {
		codes[r.status]++
		if r.status == http.StatusOK {
			lat = append(lat, r.latency)
			sum += r.latency
		}
	}
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })

	fmt.Printf("\nTotal requests : %d (%.0f req/s)\n", len(all), float64(len(all))/d.Seconds())
	fmt.Println("Status codes   :")
	var keys []int
	for k := range codes {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	for _, k := range keys {
		name := http.StatusText(k)
		if k == 0 {
			name = "network error"
		}
		fmt.Printf("   %3d %-22s %d\n", k, name, codes[k])
	}
	if len(lat) > 0 {
		fmt.Printf("Latency of 200 OK responses:\n   min %v | avg %v | p50 %v | p95 %v | p99 %v | max %v\n",
			lat[0].Round(time.Microsecond), (sum / time.Duration(len(lat))).Round(time.Microsecond),
			percentile(lat, 50).Round(time.Microsecond), percentile(lat, 95).Round(time.Microsecond),
			percentile(lat, 99).Round(time.Microsecond), lat[len(lat)-1].Round(time.Microsecond))
	}
}
