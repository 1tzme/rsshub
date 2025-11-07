package ports

import (
	"encoding/xml"
	"fmt"
	"rsshub/internal/domain/models"
	"rsshub/internal/adapters/inbound"
	"time"
)

type XMLParser struct{}

type FeedParser interface {
	ParseFeed(data []byte) (*inbound.RSSFeed, error)
	ParseArticles(feed *inbound.RSSFeed) ([]models.Article, error)
}

func NewXMLParser() *XMLParser {
	return &XMLParser{}
}

func (*XMLParser) ParseFeed(data []byte) (*inbound.RSSFeed, error) {
	var rssFeed inbound.RSSFeed
	err := xml.Unmarshal(data, &rssFeed)
	if err != nil {
		return nil, err
	}
	return &rssFeed, err
}

func (*XMLParser) ParseArticles(feed *inbound.RSSFeed) ([]models.Article, error) {
	articles := []models.Article{}
	for _, item := range feed.Channel.Item {
		article := models.Article{
			Title:       item.Title,
			Link:        item.Link,
			Description: item.Description,
			// PublishedAt: item.PublishedAt,
		}
		t, err := time.Parse("Mon, 02 Jan 2006 15:04:05 MST", item.PubDate)
		if err != nil {
			fmt.Printf("Failed to parse PubDate for article %q: %v\n", item.Title, err)
			t = time.Time{}
		}
		article.PublishedAt = t
		articles = append(articles, article)
	}
	return articles, nil

}
