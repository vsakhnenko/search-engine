package extractor

import (
	"bytes"
	"github.com/PuerkitoBio/goquery"
)

func ExtractTitleWithGoquery(htmlBytes []byte) (string, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(htmlBytes))
	if err != nil {
		return "", err
	}
	return doc.Find("title").Text(), nil
}
