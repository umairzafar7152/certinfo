package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/umairzafar7152/certinfo/internal/certificate"
	"github.com/umairzafar7152/certinfo/internal/client"
	"github.com/umairzafar7152/certinfo/internal/output"
	"github.com/umairzafar7152/certinfo/internal/util"
)

func main() {
	daid := flag.String("daid", "", "DAID identifier")
	cid := flag.String("cid", "", "Certificate ID")
	jsonOutput := flag.Bool("json", false, "Output in JSON format")
	timeout := flag.Duration("timeout", 5*time.Second, "HTTP timeout")

	flag.Parse()

	if *daid == "" || *cid == "" {
		fmt.Println("Usage: certinfo -daid <DAID> -cid <CID>")
		os.Exit(1)
	}
	cleanDAID := util.RemoveDash(*daid)

	fetcher := client.NewFetcher(*timeout)
	bytes, err := fetcher.FetchCertificate(cleanDAID, *cid)
	if err != nil {
		exitErr(err)
	}

	info, err := certificate.Parse(bytes, cleanDAID, *cid)
	if err != nil {
		exitErr(err)
	}

	if *jsonOutput {
		if err := output.PrintJSON(info); err != nil {
			exitErr(err)
		}
	} else {
		output.PrintText(info)
	}
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
