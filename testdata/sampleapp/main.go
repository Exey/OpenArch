package main

import (
	"github.com/acme/sampleapp/api"
	"github.com/acme/sampleapp/store"
)

func main() {
	_ = api.New(nil)
	_ = store.User{}
}
