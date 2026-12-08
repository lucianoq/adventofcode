package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type key func(string) string

func parseKey(t string) key {
	switch {
	case t == "bksp":
		return func(s string) string {
			if len(s) > 1 {
				return s[:len(s)-1]
			}
			return "0"
		}

	case t == "oct":
		return func(s string) string {
			num, _ := strconv.ParseInt(s, 10, 64)
			return strconv.FormatInt(num, 8)
		}

	case strings.HasPrefix(t, "*"):
		a, _ := strconv.Atoi(t[1:])
		return func(s string) string {
			num, _ := strconv.Atoi(s)
			return strconv.Itoa(num * a)
		}

	case strings.HasPrefix(t, "/"):
		a, _ := strconv.Atoi(t[1:])
		return func(s string) string {
			num, _ := strconv.Atoi(s)
			return strconv.Itoa(num / a)
		}

	case strings.Contains(t, "->"):
		from, to, _ := strings.Cut(t, "->")
		return func(s string) string {
			return strings.ReplaceAll(s, from, to)
		}

	default:
		return func(s string) string {
			if s == "0" {
				return t
			}
			return s + t
		}
	}
}

func keys() []key {
	var list []key
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	line := scanner.Text()
	tokens := strings.Split(line, " ")
	for _, t := range tokens {
		list = append(list, parseKey(strings.Trim(t, "[]")))
	}
	return list
}
