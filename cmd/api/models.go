package main

import "time"

type Holiday struct {
	ID       int64     `json:"id"`
	Day      string    `json:"day"`
	Date     time.Time `json:"date"`
	Year     int       `json:"year"`
	Occasion string    `json:"occasion"`
}
