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
	"github.com/VeryComplexAndLongName/AgentGate/internal/deepseek"
	"github.com/VeryComplexAndLongName/AgentGate/internal/editor"
	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
	"github.com/VeryComplexAndLongName/AgentGate/web"
)

func main() {
	switch filepath.Base(os.Args[0]) {
	case "codex-acp", "dsh":
		if len(os.Args) == 2 && os.Args[1] == "--version" {
			fmt.Println("AgentGate planning adapter", catalog.Version)
			return
		}
		if err := repository.PlanAdapter(os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	port := flag.Uint("port", 8787, "loopback port")
	data := flag.String("data", "", "private directory for the workspace database")
	rootDir := flag.String("root", "", "allowed server workspace directory (required for Codex)")
	socket := flag.String("codex-socket", "", "private worker socket (defaults to local Codex CLI)")
	deepSocket := flag.String("deepseek-socket", "", "private DeepSeek ACP worker socket")
	gitKey := flag.String("git-key", "", "private 32-byte encryption key for stored credentials")
	var git repository.Config
	flag.StringVar(&git.Gitea, "gitea", "", "trusted Gitea origin without a trailing slash")
	flag.StringVar(&git.Socket, "git-socket", "", "private Git worker socket")
	flag.StringVar(&git.Relay, "git-relay", "", "optional loopback HTTPS relay for Gitea")
	flag.StringVar(&git.CA, "git-ca", "", "relay CA certificate")
	worker := flag.Bool("git-worker", false, "serve one clone request on stdio")
	version := flag.Bool("version", false, "print server version and build")
	projectWorker := flag.Bool("project-codex-worker", false, "serve the private owner project worker")
	developerWorker := flag.Bool("developer-worker", false, "run the private isolated ACP bridge")
	editorBridge := flag.Bool("editor-bridge", false, "run the private editor provider bridge")
	editorWorker := flag.String("editor-worker", "", "serve a private owner or developer editor socket")
	flag.Parse()
	if *editorBridge {
		if err := editor.Bridge(flag.Args()); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *editorWorker != "" {
		if err := editor.Run(*editorWorker, *rootDir); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *projectWorker {
		if err := deepseek.OwnerProjectWorker(); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *developerWorker {
		if err := deepseek.IsolatedWorker(); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *version {
		fmt.Printf("AgentGate %s build %s\n", catalog.Version, catalog.Build)
		return
	}
	if *worker {
		git.Root = *rootDir
		if dir := os.Getenv("CREDENTIALS_DIRECTORY"); dir != "" && git.Relay != "" {
			git.CA = filepath.Join(dir, "ca.pem")
		}
		if !filepath.IsAbs(git.Root) || git.Check() != nil {
			log.Fatal("invalid Git worker configuration")
		}
		if err := git.Serve(os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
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
	handler, err := catalog.Handler(db, root, addr, catalog.Config{DeepSocket: *deepSocket, GitKey: *gitKey, Git: git, Data: *data, Root: *rootDir, Socket: *socket})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Initial owner setup code file: %s", filepath.Join(*data, "setup-code"))
	server := &http.Server{Addr: addr, Handler: handler, ReadTimeout: 10 * time.Second, WriteTimeout: 120 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("AgentGate Workbench at http://%s", addr)
	log.Fatal(server.ListenAndServe())
}
