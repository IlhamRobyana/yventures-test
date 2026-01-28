package entity

import (
	"encoding/xml"
	"strconv"

	"github.com/ilhamrobyana/yventures-test/internal/dto"
)

// ONIX XML structures
type ONIXMessage struct {
	XMLName  xml.Name  `xml:"ONIXMessage"`
	Products []Product `xml:"Product"`
}

type Product struct {
	RecordReference    string                 `xml:"RecordReference"`
	ProductIdentifiers ProductIndentifierList `xml:"ProductIdentifier"`
	DescriptiveDetail  DescriptiveDetail      `xml:"DescriptiveDetail"`
	PublishingDetail   PublishingDetail       `xml:"PublishingDetail"`
	ProductSupply      ProductSupply          `xml:"ProductSupply"`
}

type ProductIdentifier struct {
	ProductIDType string `xml:"ProductIDType"`
	IDValue       string `xml:"IDValue"`
}

type ProductIndentifierList []ProductIdentifier

func (u ProductIndentifierList) ExtractISBN13() string {
	for _, id := range u {
		if id.ProductIDType == "15" { // ISBN-13
			return id.IDValue
		}
	}
	for _, id := range u {
		if id.ProductIDType == "03" && len(id.IDValue) == 13 { // GTIN-13
			return id.IDValue
		}
	}
	return ""
}

type DescriptiveDetail struct {
	TitleDetail  TitleDetail   `xml:"TitleDetail"`
	Contributors []Contributor `xml:"Contributor"`
	Languages    Languages     `xml:"Language"`
	Extents      Extents       `xml:"Extent"`
	Subjects     Subjects      `xml:"Subject"`
}

type TitleDetail struct {
	TitleType    string       `xml:"TitleType"`
	TitleElement TitleElement `xml:"TitleElement"`
}

type TitleElement struct {
	TitleText string `xml:"TitleText"`
	Subtitle  string `xml:"Subtitle"`
}

type Contributor struct {
	SequenceNumber     string `xml:"SequenceNumber"`
	ContributorRole    string `xml:"ContributorRole"`
	PersonName         string `xml:"PersonName"`
	PersonNameInverted string `xml:"PersonNameInverted"`
	NamesBeforeKey     string `xml:"NamesBeforeKey"`
	KeyNames           string `xml:"KeyNames"`
}

func (c *Contributor) ExtractContributorName() string {
	if c.PersonName != "" {
		return c.PersonName
	}
	if c.PersonNameInverted != "" {
		return c.PersonNameInverted
	}
	if c.KeyNames != "" && c.NamesBeforeKey != "" {
		return c.NamesBeforeKey + " " + c.KeyNames
	}
	if c.KeyNames != "" {
		return c.KeyNames
	}
	return ""
}

type Language struct {
	LanguageRole string `xml:"LanguageRole"`
	LanguageCode string `xml:"LanguageCode"`
}

type Languages []Language

func (l Languages) ExtractLanguage() string {
	for _, lang := range l {
		if lang.LanguageRole == "01" { // Language of text
			return lang.LanguageCode
		}
	}
	if len(l) > 0 {
		return l[0].LanguageCode
	}
	return ""
}

type Extent struct {
	ExtentType  string `xml:"ExtentType"`
	ExtentValue string `xml:"ExtentValue"`
	ExtentUnit  string `xml:"ExtentUnit"`
}

type Extents []Extent

func (e Extents) ExtractPageCount() int {
	for _, ext := range e {
		if ext.ExtentType == "00" && ext.ExtentUnit == "03" { // Main content page count
			if count, err := strconv.Atoi(ext.ExtentValue); err == nil {
				return count
			}
		}
	}
	for _, ext := range e {
		if ext.ExtentUnit == "03" { // Pages
			if count, err := strconv.Atoi(ext.ExtentValue); err == nil {
				return count
			}
		}
	}
	return 0
}

type Subject struct {
	SubjectSchemeIdentifier string `xml:"SubjectSchemeIdentifier"`
	SubjectCode             string `xml:"SubjectCode"`
	SubjectHeadingText      string `xml:"SubjectHeadingText"`
}

type Subjects []Subject

func (s *Subjects) ExtractSubjects() []string {
	result := make([]string, 0, len(*s))
	for _, subj := range *s {
		if subj.SubjectHeadingText != "" {
			result = append(result, subj.SubjectHeadingText)
		} else if subj.SubjectCode != "" {
			result = append(result, subj.SubjectCode)
		}
	}
	return result
}

type PublishingDetail struct {
	Imprint         Imprint          `xml:"Imprint"`
	Publishers      []Publisher      `xml:"Publisher"`
	PublishingDates []PublishingDate `xml:"PublishingDate"`
}

func (p *PublishingDetail) ExtractPublisher() string {
	for _, pub := range p.Publishers {
		if pub.PublishingRole == "01" { // Publisher
			return pub.PublisherName
		}
	}
	if len(p.Publishers) > 0 {
		return p.Publishers[0].PublisherName
	}
	if p.Imprint.ImprintName != "" {
		return p.Imprint.ImprintName
	}
	return ""
}

func (p *PublishingDetail) ExtractPublishedDate() string {
	for _, pd := range p.PublishingDates {
		if pd.PublishingDateRole == "01" { // Publication date
			return FormatDate(pd.Date)
		}
	}
	if len(p.PublishingDates) > 0 {
		return FormatDate(p.PublishingDates[0].Date)
	}
	return ""
}

type Imprint struct {
	ImprintName string `xml:"ImprintName"`
}

type Publisher struct {
	PublishingRole string `xml:"PublishingRole"`
	PublisherName  string `xml:"PublisherName"`
}

type PublishingDate struct {
	PublishingDateRole string `xml:"PublishingDateRole"`
	Date               string `xml:"Date"`
}

type ProductSupply struct {
	SupplyDetails []SupplyDetail `xml:"SupplyDetail"`
}

func (u *ProductSupply) ExtractPrices() []dto.PriceResponse {
	var prices []dto.PriceResponse
	for _, sd := range u.SupplyDetails {
		for _, p := range sd.Prices {
			amount, err := strconv.ParseFloat(p.PriceAmount, 64)
			if err != nil {
				continue
			}
			prices = append(prices, dto.PriceResponse{
				Amount:   amount,
				Currency: p.CurrencyCode,
				Type:     GetPriceType(p.PriceType),
			})
		}
	}
	return prices
}

type SupplyDetail struct {
	Prices []Price `xml:"Price"`
}

type Price struct {
	PriceType    string `xml:"PriceType"`
	PriceAmount  string `xml:"PriceAmount"`
	CurrencyCode string `xml:"CurrencyCode"`
}
