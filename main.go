package main

import (
    "log"
    "os"
    "os/signal"
    "syscall"

    "outplayed-archiver/bot"
    "outplayed-archiver/config"
    "outplayed-archiver/downloader"
    "outplayed-archiver/storage"
)

func main() {
    // Load configuration
    cfg := config.Load()
    
    if cfg.DiscordToken == "" {
        log.Fatal("DISCORD_TOKEN environment variable is required")
    }

    // Initialize storage
    store := storage.New(cfg.StoragePath)
    if err := store.Initialize(); err != nil {
        log.Fatalf("Failed to initialize storage: %v", err)
    }

    // Initialize downloader
    dl := downloader.New(cfg.MaxFileSize)

    // Create bot
    b, err := bot.New(cfg.DiscordToken, store, dl)
    if err != nil {
        log.Fatalf("Error creating bot: %v", err)
    }

    // Start bot
    if err := b.Start(); err != nil {
        log.Fatalf("Error starting bot: %v", err)
    }
    defer b.Stop()

    // Wait for interrupt
    c := make(chan os.Signal, 1)
    signal.Notify(c, os.Interrupt, syscall.SIGTERM)
    <-c
    log.Println("Shutting down...")
}

