package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type JSONResp struct {
	Status bool     `json:"status"`
	Data   []string `json:"data"`
}

type DedupResp struct {
	Result []string	`json:"result"`
}

func main() {
	http.HandleFunc("POST /dedup", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		b, err := io.ReadAll(r.Body)
		if err != nil {
			log.Fatalln(err)
		}

		var res JSONResp
		if err := json.Unmarshal(b, &res); err != nil {
			log.Fatalln(err)
		}

		if !res.Status {
			fmt.Println("Not successful!")
			return
		}

		lines := make([]string, 0, len(res.Data))
		for _, l := range dedup(res.Data) {
			lines = append(lines, l)
		}

		resp := DedupResp{Result: lines}
		respb, err := json.Marshal(resp)
		if err != nil {
			log.Fatalln(err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write(respb)
	})

	log.Fatalln(http.ListenAndServe(":3030", nil))
}

func newlinesField(r rune) bool {
	return r == '\n'
}

func dedup(lines []string) []string {
	seen := make(map[string]struct{}, len(lines))
	uniqueLines := make([]string, 0, len(lines))

	for _, line := range lines {
		_, ok := seen[line]

		if !ok {
			uniqueLines = append(uniqueLines, line)
			seen[line] = struct{}{}
		}
	}

	return uniqueLines
}
