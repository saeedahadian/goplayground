package main

func main() {

}

func dedupadj(strings []string) []string {
	n := len(strings)
	dupCount := 0

	for i := 1; i < n-1; i++ {
		if strings[i] == strings[i-1] {
			strings[i] = strings[i+1]
			dupCount++
			i--
		}
	}

	return strings[:n-dupCount]
}
