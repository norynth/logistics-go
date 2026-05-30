package logistics

type FleetService struct {
	client *Client
}

type Vehicle struct {
	ID       string `json:"id"`
	Plate    string `json:"plate"`
	Make     string `json:"make"`
	Model    string `json:"model"`
	Year     int    `json:"year"`
	Status   string `json:"status"`
	DriverID string `json:"driver_id"`
}

type Driver struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

func (s *FleetService) ListVehicles() ([]Vehicle, error) {
	return nil, nil
}

func (s *FleetService) GetVehicle(id string) (*Vehicle, error) {
	return nil, nil
}

func (s *FleetService) ListDrivers() ([]Driver, error) {
	return nil, nil
}
