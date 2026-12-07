package health

type HealthService struct{}

func (s *HealthService) CheckHealth() error {
	return nil
}
