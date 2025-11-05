package main

import (
	"crypto/x509"
	"encoding/pem"
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	var inputFormat = flag.String("format", "pem", "Input format to read (pem or der)")
	var outputFormat = flag.String("output", "pem", "Output format to write (pem or der)")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		log.Fatal("Usage: unsign [--format=pem|der] [--output=pem|der] <certificate-file> [certificate-file ...]")
	}

	for _, filename := range args {
		data, err := os.ReadFile(filename)
		if err != nil {
			log.Fatalf("Failed to read file %s: %v", filename, err)
		}

		var certDER []byte

		if *inputFormat == "pem" {
			block, _ := pem.Decode(data)
			if block == nil {
				log.Fatalf("Failed to decode PEM block in file %s", filename)
			}
			certDER = block.Bytes
		} else if *inputFormat == "der" {
			certDER = data
		} else {
			log.Fatal("Invalid input format. Must be 'pem' or 'der'")
		}

		cert, err := x509.ParseCertificate(certDER)
		if err != nil {
			log.Fatalf("Failed to parse certificate in file %s: %v", filename, err)
		}

		if *outputFormat == "pem" {
			block := &pem.Block{
				Type:  "UNSIGNED CERTIFICATE",
				Bytes: cert.RawTBSCertificate,
			}
			fmt.Print(string(pem.EncodeToMemory(block)))
		} else if *outputFormat == "der" {
			_, _ = os.Stdout.Write(cert.RawTBSCertificate)
		} else {
			log.Fatal("Invalid output format. Must be 'pem' or 'der'")
		}
	}
}
