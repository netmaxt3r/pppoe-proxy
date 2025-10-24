package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	inIf := flag.String("in", "", "interface to listen for PPPoE ")
	outIf := flag.String("out", "", "interface to forward PPPoE")
	sessionId := flag.Int("sid", 0, "session id")
	flag.Parse()

	if *inIf == "" || *outIf == "" {
		flag.Usage()
		os.Exit(2)
	}

	log.Printf("starting PPPoE proxy: %s <-> %s", *inIf, *outIf)

	done := make(chan struct{})
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		close(done)
	}()
	go func() {
		pppoed, err := pppoedProxy(*inIf, *outIf)
		if err != nil {
			log.Fatal("could not start PPPoED proxy:", err)
		}
		if err := pppoed.Run(done); err != nil {
			log.Printf("pppoed proxy stopped: %v", err)
		} else {
			log.Printf("pppoed proxy stopped")
		}
		close(done)
	}()
	go func() {
		ppp, err := pppProxy(*inIf, *outIf, *sessionId)
		if err != nil {
			log.Fatal("could not start PPP proxy:", err)
		}
		if err := ppp.Run(done); err != nil {
			log.Printf("ppp proxy stopped: %v", err)
		} else {
			log.Printf("ppp proxy stopped")
		}
		close(done)
	}()
	select {
	case <-done:
		return
	}
}
