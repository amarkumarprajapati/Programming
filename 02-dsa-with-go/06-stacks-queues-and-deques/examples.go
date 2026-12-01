package queues

// NextWarmerDays reports how many positions each temperature waits for a warmer one.
func NextWarmerDays(temperatures []int) []int {
	waits := make([]int, len(temperatures))
	pending := make([]int, 0, len(temperatures))
	for day, temperature := range temperatures {
		for len(pending) > 0 && temperatures[pending[len(pending)-1]] < temperature {
			previous := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			waits[previous] = day - previous
		}
		pending = append(pending, day)
	}
	return waits
}
