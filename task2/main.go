package main

import (
	"fmt"
	"slices"
	"strings"
)

type Inventory map[string]map[string]int // branch -> ISBN -> copies

func Add(inv Inventory, branch, isbn string, n int) error {
	if n <= 0 {
		return fmt.Errorf("quantity must be positive, got %d", n)
	}
	if inv[branch] == nil {
		inv[branch] = make(map[string]int)
	}
	inv[branch][isbn] += n
	return nil
}

func Remove(inv Inventory, branch, isbn string, n int) error {
	if n <= 0 {
		return fmt.Errorf("quantity must be positive, got %d", n)
	}
	books, ok := inv[branch]
	if !ok {
		return fmt.Errorf("unknown branch %q", branch)
	}
	have := books[isbn]
	if have < n {
		return fmt.Errorf("branch %s has only %d copies of %s", branch, have, isbn)
	}

	books[isbn] -= n
	if books[isbn] == 0 {
		delete(books, isbn)
	}
	if len(books) == 0 {
		delete(inv, branch)
	}
	return nil
}

func Transfer(inv Inventory, from, to, isbn string, n int) error {
	if n <= 0 {
		return fmt.Errorf("quantity must be positive, got %d", n)
	}
	if from == to {
		return fmt.Errorf("cannot transfer within branch %s", from)
	}
	if err := Remove(inv, from, isbn, n); err != nil {
		return fmt.Errorf("transfer: %w", err)
	}
	return Add(inv, to, isbn, n)
}

func Total(inv Inventory, isbn string) int {
	sum := 0
	for _, books := range inv {
		sum += books[isbn]
	}
	return sum
}

func Report(inv Inventory) string {
	branches := make([]string, 0, len(inv))
	for b := range inv {
		branches = append(branches, b)
	}
	slices.Sort(branches)

	lines := make([]string, 0, len(branches))
	for _, b := range branches {
		books := inv[b]
		isbns := make([]string, 0, len(books))
		for isbn := range books {
			isbns = append(isbns, isbn)
		}
		slices.Sort(isbns)

		entries := make([]string, 0, len(isbns))
		for _, isbn := range isbns {
			entries = append(entries, fmt.Sprintf("%s=%d", isbn, books[isbn]))
		}
		lines = append(lines, fmt.Sprintf("%s: %s", b, strings.Join(entries, ", ")))
	}
	return strings.Join(lines, "\n")
}

func check(err error) {
	if err != nil {
		fmt.Println("error:", err)
	}
}

func main() {
	inv := make(Inventory)

	check(Add(inv, "Astana", "0306406152", 5))
	check(Add(inv, "Astana", "123456789X", 2))
	check(Add(inv, "Almaty", "0306406152", 1))
	check(Add(inv, "Shymkent", "123456789X", 1))

	fmt.Println(Report(inv))
	fmt.Printf("total %s: %d\n", "0306406152", Total(inv, "0306406152"))

	check(Transfer(inv, "Astana", "Almaty", "0306406152", 2))
	check(Remove(inv, "Almaty", "0306406152", 3))
	check(Remove(inv, "Shymkent", "123456789X", 1))
	check(Remove(inv, "Aktobe", "123456789X", 1))
	check(Add(inv, "Astana", "123456789X", -2))
	check(Transfer(inv, "Astana", "Almaty", "123456789X", 5))
	check(Transfer(inv, "Astana", "Astana", "123456789X", 1))

	fmt.Println("--- after changes ---")
	fmt.Println(Report(inv))
	fmt.Printf("branches: %d | total %s: %d\n", len(inv), "0306406152", Total(inv, "0306406152"))
}
