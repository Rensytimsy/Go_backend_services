package main

import (
	"fmt"
	"strings"
    "bufio"
    "os"
)

func main() {

	r := bufio.NewReader(os.Stdin)
	line, _ := r.ReadString('\n')
	words := strings.Fields(strings.TrimSpace(line))
	counts := make(map[string]int)

	// TODO: put every word of words into counts, then set these two numbers.
	different := 0
	once := 0

    for _, word := range words {
        counts[word]++
    }

    for value, _ := range counts {
        if counts[value] < 2 {
            once += counts[value]
        }
    }

    different += len(counts)

	_ = words
	_ = counts

    
	fmt.Println(different)
	fmt.Println(once)
}
