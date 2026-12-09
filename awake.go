package main

// awakeKeep holds the power assertions that keep the screen and the system
// from sleeping, until stop releases them.
type awakeKeep struct {
	ids []uint32
}