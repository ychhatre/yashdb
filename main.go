package main

import (
	"fmt"
	"log"

	"yashdb/pager"
)

func main() {
	p, err := pager.NewPager("yash.db")
	if err != nil {
		log.Fatal(err)
	}
	defer p.Close()

	pages, err := p.NumPages()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("opened database: %d pages\n", pages)

	pg, err := p.GetPage(0)
	if err != nil {
		log.Fatal(err)
	}

	msg := fmt.Sprintf("hello from the pager (was %d pages on open)", pages)
	clear(pg.Data())
	copy(pg.Data(), msg)
	if err := p.WritePage(0, pg); err != nil {
		log.Fatal(err)
	}

	pages, _ = p.NumPages()
	fmt.Printf("wrote page 0, now %d pages\n", pages)
}
