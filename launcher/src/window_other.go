//go:build !windows

package main

func gameWindowVisible(pid uint32) bool { return false }
