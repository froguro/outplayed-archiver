package bot

import (
    "log"

    "github.com/bwmarrin/discordgo"
    "outplayed-archiver/downloader"
    "outplayed-archiver/storage"
)

type Bot struct {
    session    *discordgo.Session
    storage    *storage.Storage
    downloader *downloader.Downloader
}

func New(token string, storage *storage.Storage, downloader *downloader.Downloader) (*Bot, error) {
    dg, err := discordgo.New("Bot " + token)
    if err != nil {
        return nil, err
    }

    bot := &Bot{
        session:    dg,
        storage:    storage,
        downloader: downloader,
    }

    // Add handlers
    dg.AddHandler(bot.handleMessage)
    dg.AddHandler(bot.handleCommand)

    return bot, nil
}

func (b *Bot) Start() error {
    // Set intents
    b.session.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsDirectMessages

    err := b.session.Open()
    if err != nil {
        return err
    }

    log.Println("Bot is now running. Press CTRL-C to exit.")
    return nil
}

func (b *Bot) Stop() {
    b.session.Close()
}

