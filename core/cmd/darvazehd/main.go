// darvazehd is the Darvazeh background service for desktop platforms.
//
// Today it serves the PAC file and the local API (docs/api.md) with a
// placeholder controller. The relay, server pool and health checks are being
// ported from apps/linux; until then the Linux app keeps using its Python service.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"github.com/darvazeh/darvazeh/core/api"
)

func main() {
	port := flag.Int("port", 8899, "port on 127.0.0.1 for the relay, PAC file and API")
	flag.Parse()
	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	log.Printf("darvazehd listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, api.Handler(*port, api.NewIdle())))
}
