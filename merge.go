package main

import (
	"fmt"
)

type Input struct {
	Guest   map[string]int `json:"guest"`
	Account map[string]int `json:"account"`
	Cap     int            `json:"cap"`
}

// Merge merges guest and account baskets while respecting per-product quantity limits.
func Merge(in Input) (map[string]int, error) {
	var zero map[string]int
	if in.Cap <= 0 {
		return zero, fmt.Errorf("cap must be positive")
	}
	cart := map[string]int{}
	for _, items := range []map[string]int{in.Guest, in.Account} {
		for k, n := range items {
			if n < 0 || k == "" {
				return zero, fmt.Errorf("invalid line")
			}
			if n > 0 {
				cart[k] += min(n, in.Cap-cart[k])
			}
		}
	}
	return cart, nil
}
