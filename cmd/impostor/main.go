package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"industrialimpostor"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	outDir := flag.String("out", "out", "artifact output directory")
	width := flag.Int("width", 480, "render width")
	height := flag.Int("height", 360, "render height")
	yawCount := flag.Int("yaw-count", 24, "number of captured yaw angles")
	generateOnly := flag.Bool("generate-only", false, "generate artifacts and exit")
	flag.Parse()

	start := time.Now()
	mesh := impostor.BuildIndustrialPump()
	distance := 13.0
	atlas := impostor.CaptureAtlas(mesh, impostor.AtlasSpec{
		Width:       *width,
		Height:      *height,
		YawCount:    *yawCount,
		Pitches:     []float64{-18, -9, 0, 9, 18},
		Distance:    distance,
		Supersample: 2,
		Workers:     4,
	})
	demo := impostor.NewDemo(mesh, atlas, *width, *height, distance)
	manifest, err := impostor.GenerateArtifacts(demo, *outDir)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("captured %d angles in %s", len(atlas.Frames), time.Since(start).Round(time.Millisecond))
	log.Printf("proxy: PSNR %.2f dB, coverage mismatch %.2f%%, edge alpha %d/%d",
		manifest.Stats.PSNR,
		manifest.Stats.CoverageMismatch*100,
		manifest.Stats.NearEdgePixels,
		manifest.Stats.FarEdgePixels,
	)
	if *generateOnly {
		return
	}

	server := &http.Server{
		Addr:              *addr,
		Handler:           impostor.NewAppServer(demo, *outDir).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()
	fmt.Printf("industrial impostor running at http://%s\n", *addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
