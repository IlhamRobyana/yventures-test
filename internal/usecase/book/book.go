package book

import (
	"encoding/xml"
	"fmt"

	"github.com/ilhamrobyana/yventures-test/internal/dto"
	"github.com/ilhamrobyana/yventures-test/internal/entity"
)

type BookUsecase struct{}

func NewBookUsecase() *BookUsecase {
	return &BookUsecase{}
}

func (u *BookUsecase) ParseBook(data []byte) ([]dto.BookResponse, error) {
	var onix entity.ONIXMessage
	if err := xml.Unmarshal(data, &onix); err != nil {
		return nil, fmt.Errorf("error parsing XML: %w", err)
	}

	books := make([]dto.BookResponse, 0, len(onix.Products))
	for _, product := range onix.Products {
		books = append(books, u.convertProduct(product))
	}

	return books, nil
}

func (u *BookUsecase) convertProduct(p entity.Product) dto.BookResponse {
	var subtitle *string
	if p.DescriptiveDetail.TitleDetail.TitleElement.Subtitle != "" {
		s := p.DescriptiveDetail.TitleDetail.TitleElement.Subtitle
		subtitle = &s
	}

	contributors := make([]dto.ContributorResponse, 0, len(p.DescriptiveDetail.Contributors))
	for _, c := range p.DescriptiveDetail.Contributors {
		name := c.ExtractContributorName()
		if name != "" {
			contributors = append(contributors, dto.ContributorResponse{
				Name: name,
				Role: entity.GetContributorRole(c.ContributorRole),
			})
		}
	}

	return dto.BookResponse{
		ISBN13:        p.ProductIdentifiers.ExtractISBN13(),
		Title:         p.DescriptiveDetail.TitleDetail.TitleElement.TitleText,
		Subtitle:      subtitle,
		Contributors:  contributors,
		Publisher:     p.PublishingDetail.ExtractPublisher(),
		PublishedDate: p.PublishingDetail.ExtractPublishedDate(),
		Language:      p.DescriptiveDetail.Languages.ExtractLanguage(),
		PageCount:     p.DescriptiveDetail.Extents.ExtractPageCount(),
		Subjects:      p.DescriptiveDetail.Subjects.ExtractSubjects(),
		Prices:        p.ProductSupply.ExtractPrices(),
	}
}
