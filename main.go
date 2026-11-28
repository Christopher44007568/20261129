package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"objcheck/internal/server"
)

func main() {
	var (
		addr       = flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
		input      = flag.String("input", "", "OBJ file to load (positional argument also accepted)")
		serve      = flag.Bool("serve", true, "start the web workbench")
		noServe    = flag.Bool("no-serve", false, "analyze and exit without starting HTTP")
		jsonOutput = flag.Bool("json", false, "print the audit report as JSON and exit")
		reportPath = flag.String("report", "", "write the JSON audit report to this path")
		fixPath    = flag.String("corrected", "", "write the repaired OBJ to this path")
	)
	flag.Parse()
	if flag.NArg() > 0 {
		*input = flag.Arg(0)
	}
	if *noServe || *jsonOutput {
		*serve = false
	}
	if !*serve && *input == "" {
		fatalf("no input OBJ: pass -input file.obj or a positional path")
	}

	var objData []byte
	var objName string
	var report *server.AnalyzeResponse
	if *input != "" {
		data, err := os.ReadFile(*input)
		if err != nil {
			fatalf("read %s: %v", *input, err)
		}
		objData = data
		objName = filepath.Base(*input)
		result, err := server.Analyze(data, objName)
		if err != nil {
			fatalf("analyze %s: %v", *input, err)
		}
		report = result
		if !*jsonOutput {
			printSummary(*input, report)
		}
	}

	if *reportPath != "" {
		if report == nil {
			fatalf("-report requires an input OBJ")
		}
		if err := writeJSONFile(*reportPath, report); err != nil {
			fatalf("write report: %v", err)
		}
		fmt.Fprintf(os.Stderr, "report  %s\n", *reportPath)
	}
	if *fixPath != "" {
		if report == nil {
			fatalf("-corrected requires an input OBJ")
		}
		if err := os.WriteFile(*fixPath, []byte(report.CorrectedOBJ), 0o644); err != nil {
			fatalf("write corrected OBJ: %v", err)
		}
		fmt.Fprintf(os.Stderr, "fixed   %s\n", *fixPath)
	}
	if *jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(report); err != nil {
			fatalf("write JSON: %v", err)
		}
	}
	if !*serve {
		return
	}

	handler := server.New(objData, objName)
	if err := serveHTTP(*addr, handler); err != nil {
		fatalf("%v", err)
	}
}

func printSummary(path string, report *server.AnalyzeResponse) {
	s := report.Stats
	fmt.Printf("%s\n", filepath.Base(path))
	fmt.Printf("  %d vertices, %d faces, %d triangles\n", s.Vertices, s.Faces, s.Triangles)
	fmt.Printf("  winding %d  normal %d  uv %d  degenerate %d\n",
		s.WindingIssues, s.NormalIssues, s.UVIssues, s.Degenerate)
	fmt.Printf("  %d repairs; %d UV islands (%d mirrored, %d mixed)\n",
		s.Fixed, s.UVIslands, s.MirroredUVIslands, s.MixedUVIslands)
}

func writeJSONFile(path string, value any) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	return encoder.Encode(value)
}

func serveHTTP(addr string, handler http.Handler) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	httpServer := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	url := "http://" + listener.Addr().String()
	log.Printf("OBJ Winding Lab listening on %s", url)
	log.Printf("drag an OBJ into the browser or upload it from the toolbar")

	done := make(chan error, 1)
	go func() {
		err := httpServer.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		done <- err
	}()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	select {
	case sig := <-signals:
		log.Printf("received %s, shutting down", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return httpServer.Shutdown(ctx)
	case err := <-done:
		return err
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "objcheck: "+format+"\n", args...)
	os.Exit(1)
}
