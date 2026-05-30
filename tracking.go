package logistics

type TrackingService struct {
	client *Client
}

type Shipment struct {
	ID                string `json:"id"`
	Carrier           string `json:"carrier"`
	TrackingNumber    string `json:"tracking_number"`
	Status            string `json:"status"`
	EstimatedDelivery string `json:"estimated_delivery"`
}

func (s *TrackingService) Track(carrier, trackingNumber string) (*Shipment, error) {
	return nil, nil
}
