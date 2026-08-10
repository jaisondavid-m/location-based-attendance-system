package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type GeoPoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type VenueCorners struct {
	Corner1 GeoPoint `json:"corner1"`
	Corner2 GeoPoint `json:"corner2"`
	Corner3 GeoPoint `json:"corner3"`
	Corner4 GeoPoint `json:"corner4"`
}

func (c VenueCorners) Value() (driver.Value, error) {
	b, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (c *VenueCorners) Scan(value interface{}) error {
	if value == nil {
		*c = VenueCorners{}
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("cannot scan VenueCorners from %T", value)
	}

	return json.Unmarshal(data, c)
}

type Venue struct {
	ID        uint         `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string       `json:"name"`
	Corners   VenueCorners `gorm:"type:json" json:"corners"`
	CreatedAt time.Time    `json:"createdAt"`
}
