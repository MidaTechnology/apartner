package models

import "encoding/json"

type ApPartyInineraryItem struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Remark      string `json:"remark"`
	StartTime   int64  `json:"start_time"`
	EndTime     int64  `json:"end_time"`
}

func (m *ApParty) GetImages() []string {
	var images []string
	if m.Images != nil {
		json.Unmarshal([]byte(*m.Images), &images)
	}
	return images
}

func (m *ApParty) SetImages(images []string) {
	b, _ := json.Marshal(images)
	is := string(b)
	m.Images = &is
}

func (m *ApParty) GetItinerary() []*ApPartyInineraryItem {
	var itinerary []*ApPartyInineraryItem
	if m.Itinerary != nil {
		json.Unmarshal([]byte(*m.Itinerary), &itinerary)
	}
	return itinerary
}
func (m *ApParty) SetItinerary(itinerary []*ApPartyInineraryItem) {
	b, _ := json.Marshal(itinerary)
	is := string(b)
	m.Itinerary = &is
}
