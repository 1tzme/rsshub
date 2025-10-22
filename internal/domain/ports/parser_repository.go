package ports

import (
	"rsshub/internal/domain/models"
	"encoding/xml"
)

type XMLParser struct {
}

type FeedParser interface {
	ParseFeed(data []byte) (*models.RSSFeed, error)
	ParseArticles(feed *models.RSSFeed) ([]models.Article, error)
}

func NewXMLParser() *XMLParser {
	return &XMLParser{}
}

func (*XMLParser) ParseFeed(data []byte) (*models.RSSFeed, error) {
	
}

func (*XMLParser) ParseArticles(feed *models.RSSFeed) ([]models.Article, error) {

}
