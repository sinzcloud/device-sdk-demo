package service

import sdk "github.com/sinzcloud/device-sdk/go"

type DeviceService struct {
	client *sdk.Client
}

func NewDeviceService(c *sdk.Client) *DeviceService {
	return &DeviceService{client: c}
}

func (s *DeviceService) Reboot(sn string) (string, error) {
	return s.client.Command(sn, "reboot")
}

