package main

import (
	"fmt"
	"strings"
)

func main() {
	stringer := "Progress: 33.0%, dl from 19 of 21 peers (6.14 MB/s), ul to 1 (0 B/s) [0.00]"

	tokens := strings.Split(stringer, " ")

	// percentage := strings.ReplaceAll(tokens[1], ",", "")

	for idx, str := range tokens {
		fmt.Println(idx, " -> ", str)
	}

	// cmd := exec.Command("ping", "google.com")

	// stdout, err := cmd.StdoutPipe()
	// if err != nil {
	// 	panic(err)
	// }

	// if err := cmd.Start(); err != nil {
	// 	panic(err)
	// }

	// scanner := bufio.NewScanner(stdout)

	// go func() {
	// 	bites, url, i, seq, ttl, ms := 0, "", "", 0, 0, 0.0
	// 	for scanner.Scan() {
	// 		line := scanner.Text()

	// 		_, err := fmt.Sscanf(line, "%d bytes from %s (%s icmp_seq=%d ttl=%d time=%f ms", &bites, &url, &i, &seq, &ttl, &ms)
	// 		if err != nil {
	// 			panic(err)
	// 		}

	// 		fmt.Printf("[LOG]: %s\n", line)
	// 		fmt.Printf(">>> %d - %s (%s %d - %d - %fms\n", bites, url, i, seq, ttl, ms)

	// 	}
	// }()

	// err = cmd.Wait()
	// if err != nil {
	// 	fmt.Printf("Command finished with error: %v\n", err)
	// }
}
