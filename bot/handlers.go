package bot

import (
    "fmt"
    "log"
    "strings"
    "time"

    "github.com/bwmarrin/discordgo"
    "outplayed-archiver/downloader"
    "outplayed-archiver/models"
)

func (b *Bot) handleMessage(s *discordgo.Session, m *discordgo.MessageCreate) {
    // Ignore messages from bots
    if m.Author.Bot {
        return
    }

    // Extract Outplayed links from message
    links := b.downloader.ExtractOutplayedLinks(m.Content)
    if len(links) == 0 {
        return
    }

    log.Printf("Found %d Outplayed link(s) in message from %s", len(links), m.Author.Username)

    for _, link := range links {
        go b.processLink(s, m, link)
    }
}

func (b *Bot) processLink(s *discordgo.Session, m *discordgo.MessageCreate, link downloader.OutplayedLink) {
    // Check if we already have this clip
    exists, err := b.storage.ClipExists(link.URL)
    if err != nil {
        log.Printf("Error checking if clip exists: %v", err)
        return
    }

    if exists {
        log.Printf("Clip already archived: %s", link.URL)
        s.MessageReactionAdd(m.ChannelID, m.ID, "✅")
        return
    }

    // React to show we're processing
    s.MessageReactionAdd(m.ChannelID, m.ID, "⏳")

    // Use the extracted clip ID
    clipID := link.ClipID
    log.Printf("Processing clip: %s (ID: %s, Game: %s)", link.URL, clipID, link.Category)

    // Get video URL
    videoURL, err := b.downloader.GetVideoURL(link.URL)
    if err != nil {
        log.Printf("Error getting video URL: %v", err)
        s.MessageReactionAdd(m.ChannelID, m.ID, "❌")
        s.MessageReactionRemove(m.ChannelID, m.ID, "⏳", s.State.User.ID)
        return
    }

    // Generate filename with game info
    filename := fmt.Sprintf("%s_%s.mp4", link.Category, clipID)
    outputPath := b.storage.GetClipPath(clipID, filename)

    // Download video
    fileSize, err := b.downloader.DownloadVideo(videoURL, outputPath)
    if err != nil {
        log.Printf("Error downloading video: %v", err)
        s.MessageReactionAdd(m.ChannelID, m.ID, "❌")
        s.MessageReactionRemove(m.ChannelID, m.ID, "⏳", s.State.User.ID)
        return
    }

    // Create clip metadata with game info
    clip := &models.Clip{
        ID:          clipID,
        OriginalURL: link.URL,
        LocalPath:   outputPath,
        UserID:      m.Author.ID,
        Username:    m.Author.Username,
        ChannelID:   m.ChannelID,
        MessageID:   m.ID,
        CreatedAt:   time.Now(),
        FileSize:    fileSize,
        GameName:    link.Category, // Store the game name
    }

    // Save metadata
    err = b.storage.SaveClip(clip)
    if err != nil {
        log.Printf("Error saving clip metadata: %v", err)
        s.MessageReactionAdd(m.ChannelID, m.ID, "❌")
        s.MessageReactionRemove(m.ChannelID, m.ID, "⏳", s.State.User.ID)
        return
    }

    log.Printf("Successfully archived clip: %s (%d bytes)", link.URL, fileSize)
    s.MessageReactionAdd(m.ChannelID, m.ID, "✅")
    s.MessageReactionRemove(m.ChannelID, m.ID, "⏳", s.State.User.ID)
}


func (b *Bot) handleCommand(s *discordgo.Session, m *discordgo.MessageCreate) {
    if !strings.HasPrefix(m.Content, "!clip") {
        return
    }

    parts := strings.Fields(m.Content)
    if len(parts) < 2 {
        s.ChannelMessageSend(m.ChannelID, "Usage: `!clip stats` - Show archive statistics")
        return
    }

    switch parts[1] {
    case "stats":
        // TODO: Implement stats command
        s.ChannelMessageSend(m.ChannelID, "Stats command not yet implemented!")
    default:
        s.ChannelMessageSend(m.ChannelID, "Unknown command. Available: `stats`")
    }
}

