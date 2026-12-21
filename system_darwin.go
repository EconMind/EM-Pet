package main

import "os/exec"

func openWebsite(raw string) {
	if u := site(raw); u != "" {
		_ = exec.Command("open", u).Run()
	}
}
func clipboard() string { data, _ := exec.Command("pbpaste").Output(); return string(data) }
