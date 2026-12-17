package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/catalog"
	"github.com/VeryComplexAndLongName/AgentGate/web"
)

func main() {
	port := flag.Uint("port", 8787, "loopback port")
	data := flag.String("data", "", "private directory for the workspace database")
	flag.Parse()
	if *port < 1 || *port > 65535 {
		log.Fatal("invalid port")
	}
	if *data == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		*data = filepath.Join(base, "AgentGate")
	}
	if err := os.MkdirAll(*data, 0700); err != nil {
		log.Fatal(err)
	}
	db, err := catalog.Open(filepath.Join(*data, "catalog.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	root, err := fs.Sub(web.Assets, "dist")
	if err != nil {
		log.Fatal(err)
	}
	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	server := &http.Server{Addr: addr, Handler: catalog.Handler(db, root, addr), ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("AgentGate Workbench at http://%s", addr)
	log.Fatal(server.ListenAndServe())
}
