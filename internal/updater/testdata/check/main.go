package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/netproxy"
	"github.com/ntnyq/rivu/internal/config"
	"github.com/ntnyq/rivu/internal/updater"
)

func main() {
	mygo.App.SetVersion("1.0.0")
	if path := os.Getenv("RIVU_TEST_UPDATE_CA"); path != "" {
		cert, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		roots := x509.NewCertPool()
		if !roots.AppendCertsFromPEM(cert) {
			panic("invalid test update CA")
		}
		transport := netproxy.Transport().Clone()
		transport.TLSClientConfig = &tls.Config{RootCAs: roots}
		mygo.Updater.SetHTTPClient(&http.Client{Transport: transport})
	}
	store, err := config.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	timeout, err := time.ParseDuration(os.Args[2])
	if err != nil {
		panic(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	service := updater.New(store, nil, nil)
	err = service.Check(ctx)
	if err == nil && len(os.Args) > 3 && os.Args[3] == "install" {
		err = service.Install(ctx, false)
	}
	_ = json.NewEncoder(os.Stdout).Encode(service.Snapshot())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
