//go:build ignore

// 제어평면 토큰 발급 처리량 벤치마크.
// guest-token 엔드포인트(인증 불필요, JWT 발급 + meeting 존재 확인 1회 쿼리)를
// C개 동시성으로 총 N회 호출해 req/s와 지연 분포를 측정한다.
//
// 사용: go run tokenbench.go <baseURL> <meetingID> <total> <concurrency>
// 예:   go run tokenbench.go http://localhost:8080 5d4-1z22-1gv 5000 50
package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	base, meeting := os.Args[1], os.Args[2]
	total, _ := strconv.Atoi(os.Args[3])
	conc, _ := strconv.Atoi(os.Args[4])
	url := base + "/api/meetings/" + meeting + "/guest-token"
	body := []byte(`{"name":"loadtester"}`)

	client := &http.Client{Timeout: 10 * time.Second}
	lat := make([]time.Duration, total)
	var ok, fail int64
	var wg sync.WaitGroup
	jobs := make(chan int, total)
	for i := 0; i < total; i++ {
		jobs <- i
	}
	close(jobs)

	start := time.Now()
	for w := 0; w < conc; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				t0 := time.Now()
				resp, err := client.Post(url, "application/json", bytes.NewReader(body))
				d := time.Since(t0)
				lat[i] = d
				if err != nil || resp.StatusCode != 200 {
					atomic.AddInt64(&fail, 1)
					if resp != nil {
						resp.Body.Close()
					}
					continue
				}
				resp.Body.Close()
				atomic.AddInt64(&ok, 1)
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)

	sort.Slice(lat, func(a, b int) bool { return lat[a] < lat[b] })
	p := func(q float64) time.Duration { return lat[int(float64(len(lat))*q)] }
	fmt.Printf("총 %d req, 동시성 %d\n", total, conc)
	fmt.Printf("  성공 %d / 실패 %d\n", ok, fail)
	fmt.Printf("  경과 %.2fs → %.0f req/s\n", elapsed.Seconds(), float64(total)/elapsed.Seconds())
	fmt.Printf("  지연 p50 %v | p95 %v | p99 %v | max %v\n", p(0.50), p(0.95), p(0.99), lat[len(lat)-1])
}
