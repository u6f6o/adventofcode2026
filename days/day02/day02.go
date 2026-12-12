package day02

type registerPos struct {
	char rune
	next *registerPos
	prev *registerPos
}

func Part1(input string) any {
	var r = registerPos{'r', nil, nil}
	var o = registerPos{'o', nil, nil}
	var y = registerPos{'y', nil, nil}
	var g = registerPos{'g', nil, nil}
	var b = registerPos{'b', nil, nil}
	var v = registerPos{'v', nil, nil}

	r.next = &o
	o.next = &y
	y.next = &g
	g.next = &b
	b.next = &v
	v.next = &r

	var cnt = 0
	var curr registerPos = r

	for _, char := range input {
		for {
			if char == curr.char {
				cnt = cnt + 6
				break
			}
			curr = *curr.next
			cnt++

			if char == curr.char {
				break
			}
		}
	}
	return cnt
}

func Part2(input string) any {
	var r = registerPos{'r', nil, nil}
	var o = registerPos{'o', nil, nil}
	var y = registerPos{'y', nil, nil}
	var g = registerPos{'g', nil, nil}
	var b = registerPos{'b', nil, nil}
	var v = registerPos{'v', nil, nil}

	r.prev = &v
	o.prev = &r
	y.prev = &o
	g.prev = &y
	b.prev = &g
	v.prev = &b

	var freq = make(map[rune]int)

	for _, char := range input {
		freq[char]++
	}

	var curr = r
	cnt := freq[curr.char] * 6
	delete(freq, curr.char)

	for len(freq) > 0 {
		for i := 5; i > 0; i-- {
			curr = *curr.prev
			if freq[curr.char] > 0 {
				cnt = cnt + i
				cnt = cnt + (freq[curr.char]-1)*6
				delete(freq, curr.char)
				break
			}
		}
	}
	return cnt
}
