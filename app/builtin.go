package main

import "time"

func clock() float64 {
	return float64(time.Now().Unix())
}
