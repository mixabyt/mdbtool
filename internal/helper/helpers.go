package helper

import (
	"bufio"
	"fmt"
	"strings"
)

func Ask(r *bufio.Scanner, prompt, def string) string {
	if def != "" {
		fmt.Printf("%s [%s]: ", prompt, def)
	} else {
		fmt.Printf("%s: ", prompt)
	}
	r.Scan()
	val := strings.TrimSpace(r.Text())
	if val == "" {
		return def
	}
	return val
}
