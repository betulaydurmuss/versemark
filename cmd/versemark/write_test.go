package main

import (
	"testing"
)

func TestInitAndDemo(t *testing.T) {
	dir := demoDir(t)
	try(t, dir, []use{
		{"init DIR", 0, "wrote"},
		{"init DIR", 1, "there already"},
		{"next -tag DIR", 0, "v2.0.0"},
		{"demo -dir DIR", 1, "not empty"},
		{"demo", 1, "-dir"},
	})
}
