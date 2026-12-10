package ship24

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

type trackRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}

type Event struct {
	Status          string    `json:"status"`
	Location        *string   `json:"Location"`
	Datetime        time.Time `json:"Datetime"`
	StatusMilestone string    `json:"statusMilestone"`
	CourierCode     string    `json:"courierCode"`
}

type Delivery struct {
	EstimatedDeliveryDate *string `json:"estimatedDeliveryDate"`
	Service               *string `json:"service"`
	SignedBy              *string `json:"signedBy"`
}

type Shipment struct {
	StatusMilestone string   `json:"statusMilestone"`
	Delivery        Delivery `json:"delivery"`
}

type Tracker struct {
	TrackerID      string `json:"trackerID"`
	TrackingNumber string `json:"trackingNumber"`
}

type Tracking struct {
	Tracker  Tracker  `json:"tracker"`
	Shipment Shipment `json:"shipment"`
	Events   []Event  `json:"events"`
}

type trackResponse struct {
	Data struct {
		Trackings []Tracking `json:"trackings"`
	} `json:"data"`
}

func (c *Client) Track(ctx context.Context, number string) (*Tracking, error) {
	number = Normalize(number)
	if err := Validate(number); err != nil {
		return nil, err
	}

	data, err := c.do(ctx, "POST", "/trackers/track", trackRequest{TrackingNumber: number})
	if err != nil {
		return nil, err
	}

	var resp trackResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("ship24: decoding response: %w", err)
	}
	if len(resp.Data.Trackings) == 0 {
		return nil, fmt.Errorf("ship24: no tracking data for %s", number)
	}
	return &resp.Data.Trackings[0], nil
}
