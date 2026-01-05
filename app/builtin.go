package main

import "time"

func clock() int {
	return int(time.Now().Unix())
}
