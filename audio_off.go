//go:build !sound || !cgo

package main

func newOutput() *output { return nil }
