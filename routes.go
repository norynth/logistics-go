package logistics

type RoutesService struct {
	client *Client
}

type Route struct {
	ID       string  `json:"id"`
	Stops    []Stop  `json:"stops"`
	Distance float64 `json:"distance"`
	Duration int     `json:"duration"`
	Status   string  `json:"status"`
}

type Stop struct {
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
	Address string  `json:"address"`
	Order   int     `json:"order"`
}

func (s *RoutesService) Optimize(stops []Stop) (*Route, error) {
	return nil, nil
}

func (s *RoutesService) GetRoute(id string) (*Route, error) {
	return nil, nil
}
